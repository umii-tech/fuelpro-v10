package routes

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

type acct struct {
	Action   string `json:"action"`
	Business string `json:"business"`
	Email    string `json:"email"`
	Password string `json:"password"`
	SetupKey string `json:"setup_key"`
	Plan     string `json:"plan"`
	Ref      string `json:"ref"`
	ID       int64  `json:"id"`
	Token    string `json:"token"`
	Approve  bool   `json:"approve"`
	Days     int    `json:"days"`
	Reason   string `json:"reason"`
}

var plans = map[string]int{"basic": 1, "growth": 3, "pro": 5}

const accountSQL = `SELECT json_build_object('org',(SELECT row_to_json(x) FROM (SELECT name,plan,station_limit,expires_at,expires_at<now() expired,(o.saved_expiry IS NOT NULL) suspended,(SELECT count(*) FROM stations WHERE org_id=o.id) stations FROM orgs o WHERE id=$1) x),
 'payments',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.id,p.org_id,o.name,p.plan,p.txn_ref,p.status,p.created_at FROM payments p JOIN orgs o ON o.id=p.org_id WHERE p.org_id=$1 OR $2 ORDER BY p.id DESC LIMIT 100) x),
 'orgs',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT id,name,plan,station_limit,expires_at,platform_note,(SELECT string_agg(email,', ' ORDER BY id) FROM owners WHERE org_id=o.id) emails,(SELECT count(*) FROM stations WHERE org_id=o.id) stations,(SELECT max(last_login) FROM owners WHERE org_id=o.id) last_login,(SELECT coalesce(json_agg(l),'[]') FROM (SELECT actor,detail,created_at FROM licence_log WHERE org_id=o.id ORDER BY id DESC LIMIT 20) l) log,(o.saved_expiry IS NOT NULL) suspended FROM orgs o WHERE $2 ORDER BY id) x))`

// Account handles owner sign-up, sign-in, subscription and the platform console.
func Account(w http.ResponseWriter, r *http.Request) {
	db := app.DB()
	if db == nil {
		app.Fail(w, 500, "database not configured")
		return
	}
	ctx := r.Context()
	var q acct
	if r.Method == http.MethodPost && json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	q.Email = strings.ToLower(strings.TrimSpace(q.Email))
	switch q.Action {
	case "register":
		if !strings.Contains(q.Email, "@") || len(q.Password) < 10 || len(q.Password) > 72 || strings.TrimSpace(q.Business) == "" {
			app.Fail(w, 422, "business name, email and a password of 10 or more characters are required")
			return
		}
		key := os.Getenv("APP_KEY")
		if app.Platform(q.Email) && (len(key) < 12 || subtle.ConstantTimeCompare([]byte(q.SetupKey), []byte(key)) != 1) {
			app.Fail(w, 422, "this email needs the setup key")
			return
		}
		_, err := db.ExecContext(ctx, `WITH o AS (INSERT INTO orgs(name) VALUES($1) RETURNING id) INSERT INTO owners(org_id,email,pass_hash,verified) SELECT id,$2,crypt($3,gen_salt('bf',10)),$4 FROM o`, q.Business, q.Email, q.Password, !app.MailReady())
		if err != nil {
			app.Fail(w, 422, "could not register this email")
			return
		}
		if app.MailReady() {
			sendLink(w, r, db, q.Email, "verify")
			return
		}
		signIn(w, r, db, q)
		return
	case "forgot":
		if !app.MailReady() {
			app.Fail(w, 422, "email is not set up, contact 0316-8432329")
			return
		}
		sendLink(w, r, db, q.Email, "reset")
		return
	case "verify", "reset":
		useLink(w, r, db, q)
		return
	case "login":
		signIn(w, r, db, q)
		return
	}
	_, who, ok := app.Guard(w, r, r.Method)
	if !ok {
		return
	}
	if !who.Owner {
		app.Fail(w, 404, "not found")
		return
	}
	platform := app.Platform(who.Name)
	// P0-01: subscription administration is default-deny. Authority comes only from the
	// server's PLATFORM_EMAILS list matched against the session's owner email; nothing in
	// the request body (role, orgId, ownerId) can grant it.
	if !platform && (q.Action == "term" || q.Action == "plan" || q.Action == "note" || q.Action == "unsuspend" || q.Action == "unlock" || q.Action == "decide") {
		log.Printf("authorization: %s refused for org %d: platform owner only", q.Action, who.Org)
		app.Fail(w, 403, "platform owner only")
		return
	}
	if r.Method == http.MethodGet { // the business list is only ever filled for the platform owner
		var out []byte
		if err := db.QueryRowContext(ctx, accountSQL, who.Org, platform).Scan(&out); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	if q.Action == "unlock" && platform {
		var email string
		if err := db.QueryRowContext(ctx, `UPDATE owners SET fails=0,locked_until=NULL WHERE org_id=$1 RETURNING email`, q.ID).Scan(&email); err != nil {
			app.Fail(w, 422, "no owner found")
			return
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO licence_log(org_id,actor,detail) VALUES($1,$2,'Unlocked')`, q.ID, who.Name); err != nil {
			log.Println(err)
		}
		msg := "Unlocked. Email is not set up, so no link was sent."
		if app.MailReady() {
			if sent, err := mailLink(ctx, db, email, "reset"); err != nil {
				log.Println(err)
				msg = "Unlocked, but the reset email failed."
			} else if sent {
				msg = "Unlocked and reset link sent."
			} else {
				msg = "Unlocked. A link was already sent in the last 2 minutes."
			}
		}
		app.JSON(w, 200, map[string]string{"message": msg})
		return
	}
	var res sql.Result
	var err error
	if q.Action == "password" {
		if len(q.Password) < 10 || len(q.Password) > 72 {
			app.Fail(w, 422, "password must be 10 or more characters")
			return
		}
		// Changing the password signs out every device, including this one.
		if _, err = db.ExecContext(ctx, `WITH o AS (UPDATE owners SET pass_hash=crypt($2,gen_salt('bf',10)) WHERE email=$1 RETURNING id) DELETE FROM owner_sessions WHERE owner_id IN (SELECT id FROM o)`, who.Name, q.Password); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 201, map[string]bool{"ok": true})
		return
	}
	switch {
	case q.Action == "pay" && plans[q.Plan] > 0 && len(q.Ref) >= 6:
		res, err = db.ExecContext(ctx, `INSERT INTO payments(org_id,plan,txn_ref) VALUES($1,$2,$3)`, who.Org, q.Plan, q.Ref)
	case q.Action == "term" && platform && len(q.Reason) >= 3 && q.Days >= 0 && q.Days <= 366:
		// Days 0 suspends (read-only, the real expiry date is kept); any extension also lifts a
		// suspension, because a business that has just been given time is open for work again.
		var wasSuspended bool
		if err = db.QueryRowContext(ctx, `SELECT saved_expiry IS NOT NULL FROM orgs WHERE id=$1`, q.ID).Scan(&wasSuspended); err != nil {
			app.Fail(w, 422, "business not found")
			return
		}
		detail := "Extended " + strconv.Itoa(q.Days) + " days"
		if q.Days == 0 {
			detail = "Suspended"
		} else if wasSuspended {
			detail += ", suspension lifted"
		}
		res, err = db.ExecContext(ctx, `WITH u AS (UPDATE orgs SET saved_expiry=CASE WHEN $2=0 THEN coalesce(saved_expiry,expires_at) ELSE NULL END,
			expires_at=CASE WHEN $2=0 THEN least(now(),expires_at) ELSE greatest(coalesce(saved_expiry,expires_at),now())+make_interval(days=>$2) END,
			platform_note=$3 WHERE id=$1 RETURNING id)
			INSERT INTO licence_log(org_id,actor,detail) SELECT id,$4,$5::text||' ('||$3||')' FROM u`, q.ID, q.Days, who.Name+": "+q.Reason, who.Name, detail)
	case q.Action == "plan" && platform && len(q.Reason) >= 3 && (plans[q.Plan] > 0 || q.Plan == "enterprise" || q.Plan == "trial"):
		res, err = db.ExecContext(ctx, `WITH u AS (UPDATE orgs SET plan=$2::text,station_limit=CASE $2::text WHEN 'trial' THEN 1 WHEN 'basic' THEN 1 WHEN 'growth' THEN 3 WHEN 'pro' THEN 5 ELSE 100 END WHERE id=$1 RETURNING id)
			INSERT INTO licence_log(org_id,actor,detail) SELECT id,$3,'Plan changed to '||$2::text||' ('||$4::text||')' FROM u`, q.ID, q.Plan, who.Name, q.Reason)
	case q.Action == "unsuspend" && platform && len(q.Reason) >= 3:
		res, err = db.ExecContext(ctx, `WITH u AS (UPDATE orgs SET expires_at=saved_expiry,saved_expiry=NULL WHERE id=$1 AND saved_expiry IS NOT NULL RETURNING id)
			INSERT INTO licence_log(org_id,actor,detail) SELECT id,$2,'Unsuspended ('||$3::text||')' FROM u`, q.ID, who.Name, q.Reason)
	case q.Action == "note" && platform && len(q.Reason) >= 3:
		res, err = db.ExecContext(ctx, `INSERT INTO licence_log(org_id,actor,detail) SELECT id,$2,'Note: '||$3::text FROM orgs WHERE id=$1`, q.ID, who.Name, q.Reason)
	case q.Action == "decide" && platform:
		// Status change and plan activation happen in one statement, once only.
		res, err = db.ExecContext(ctx, `WITH p AS (UPDATE payments SET status=CASE WHEN $2 THEN 'approved' ELSE 'rejected' END,decided_at=now(),decided_by=$3 WHERE id=$1 AND status='pending' RETURNING org_id,plan),
			u AS (UPDATE orgs o SET plan=CASE WHEN $2 THEN p.plan ELSE o.plan END,
			station_limit=CASE WHEN NOT $2 THEN o.station_limit WHEN p.plan='pro' THEN 5 WHEN p.plan='growth' THEN 3 ELSE 1 END,
			expires_at=CASE WHEN $2 THEN greatest(coalesce(o.saved_expiry,o.expires_at),now())+interval '30 days' ELSE o.expires_at END,
			saved_expiry=CASE WHEN $2 THEN NULL ELSE o.saved_expiry END FROM p WHERE o.id=p.org_id RETURNING o.id)
			INSERT INTO licence_log(org_id,actor,detail) SELECT id,$3,CASE WHEN $2 THEN 'Payment approved' ELSE 'Payment rejected' END FROM u`, q.ID, q.Approve, who.Name)
	default:
		app.Fail(w, 422, "invalid request")
		return
	}
	if err != nil {
		app.Fail(w, 422, "could not save, this reference may already be used")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		app.Fail(w, 409, "already decided")
		return
	}
	app.JSON(w, 201, map[string]bool{"ok": true})
}

// signIn locks an account for 15 minutes after five wrong passwords.
func signIn(w http.ResponseWriter, r *http.Request, db *sql.DB, q acct) {
	var id int64
	var ok, verified bool
	// An expired lock starts a fresh count of five.
	err := db.QueryRowContext(r.Context(), `UPDATE owners SET fails=CASE WHEN pass_hash=crypt($2,pass_hash) THEN 0 WHEN locked_until IS NOT NULL THEN 1 ELSE fails+1 END,
		locked_until=CASE WHEN pass_hash<>crypt($2,pass_hash) AND locked_until IS NULL AND fails>=4 THEN now()+interval '15 minutes' END
		WHERE email=$1 AND (locked_until IS NULL OR locked_until<now()) RETURNING id,pass_hash=crypt($2,pass_hash),verified`, q.Email, q.Password).Scan(&id, &ok, &verified)
	if err != nil && err != sql.ErrNoRows {
		app.Internal(w, err)
		return
	}
	b := make([]byte, 32)
	if !ok || !verified {
		msg := app.LockMessage(r.Context(), db, "owners", "email", q.Email)
		if msg == "" && ok {
			msg = "email not verified: use Forgot password to get a link"
		} else if msg == "" {
			msg = "wrong email or password"
		}
		app.Fail(w, 401, msg)
		return
	}
	if _, err = rand.Read(b); err != nil {
		app.Internal(w, err)
		return
	}
	token := hex.EncodeToString(b)
	if _, err = db.ExecContext(r.Context(), `INSERT INTO owner_sessions VALUES($1,$2,now()+interval '12 hours')`, app.Hash(token), id); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, map[string]string{"token": token})
}

// sendLink always answers the same way, so it does not reveal which emails exist.
// One link per account and kind every two minutes.
func sendLink(w http.ResponseWriter, r *http.Request, db *sql.DB, email, kind string) {
	if _, err := mailLink(r.Context(), db, email, kind); err != nil {
		log.Println(err)
	}
	app.JSON(w, 200, map[string]string{"message": "If the email is registered, a link has been sent. Check spam too."})
}

func mailLink(ctx context.Context, db *sql.DB, email, kind string) (bool, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return false, err
	}
	token := hex.EncodeToString(b)
	res, err := db.ExecContext(ctx, `INSERT INTO email_tokens(token_hash,owner_id,kind) SELECT $1,id,$3 FROM owners o WHERE email=$2
		AND NOT EXISTS(SELECT 1 FROM email_tokens WHERE owner_id=o.id AND kind=$3 AND created_at>now()-interval '2 minutes')`, app.Hash(token), email, kind)
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return false, nil
	}
	if err = app.SendMail(ctx, email, "Pump-Nigran: "+kind+" your account", "Open this link:\n"+os.Getenv("APP_URL")+"/#"+kind+"="+token); err != nil {
		// Drop the unsent token so the next try is not throttled.
		db.ExecContext(ctx, `DELETE FROM email_tokens WHERE token_hash=$1`, app.Hash(token))
		return false, err
	}
	return true, nil
}

// useLink consumes a single-use token: verify within a day, reset within 30 minutes.
func useLink(w http.ResponseWriter, r *http.Request, db *sql.DB, q acct) {
	if q.Action == "reset" && (len(q.Password) < 10 || len(q.Password) > 72) {
		app.Fail(w, 422, "password must be 10 or more characters")
		return
	}
	query := `WITH t AS (DELETE FROM email_tokens WHERE token_hash=$1 AND kind='verify' AND created_at>now()-interval '1 day' RETURNING owner_id)
		UPDATE owners SET verified=true FROM t WHERE id=t.owner_id`
	args := []any{app.Hash(q.Token)}
	if q.Action == "reset" { // also signs out every session
		query = `WITH t AS (DELETE FROM email_tokens WHERE token_hash=$1 AND kind='reset' AND created_at>now()-interval '30 minutes' RETURNING owner_id),
			s AS (DELETE FROM owner_sessions WHERE owner_id IN (SELECT owner_id FROM t))
			UPDATE owners SET pass_hash=crypt($2,gen_salt('bf',10)),verified=true,fails=0,locked_until=NULL FROM t WHERE id=t.owner_id`
		args = append(args, q.Password)
	}
	res, err := db.ExecContext(r.Context(), query, args...)
	if err != nil {
		app.Internal(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		app.Fail(w, 422, "link is invalid or expired")
		return
	}
	app.JSON(w, 200, map[string]string{"message": "Done. You can sign in now."})
}
