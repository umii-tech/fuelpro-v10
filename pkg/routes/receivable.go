package routes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"fuelpro/pkg/app"
)

// What is still owed on the assignment a (a row of staff_receivables with kind 'assign'):
// the amount, less recoveries that stand, or nothing once the assignment itself is reversed.
const owedSQL = `CASE WHEN EXISTS(SELECT 1 FROM staff_receivables v WHERE v.unit_id=a.unit_id AND v.kind='reversal' AND v.ref=a.client_id) THEN 0 ELSE
 a.amount-coalesce((SELECT sum(c.amount) FROM staff_receivables c WHERE c.unit_id=a.unit_id AND c.kind='recovery' AND c.ref=a.client_id
  AND NOT EXISTS(SELECT 1 FROM staff_receivables v WHERE v.unit_id=c.unit_id AND v.kind='reversal' AND v.ref=c.client_id)),0) END`

// Receivable moves an existing cash short to the salesman, after the owner's investigation.
// Assigning moves no cash and is not a loan. Only a recovery brings money in. Nothing here
// touches salary.
func Receivable(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		Unit     int64  `json:"unit"`
		Action   string `json:"action"` // list, explain, reject_explanation, assign, recover, reverse
		ClientID string `json:"client_id"`
		Shift    string `json:"shift_id"`
		Ref      string `json:"ref"`
		Account  string `json:"account"`
		Amount   int64  `json:"amount"`
		Reason   string `json:"reason"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
		app.Fail(w, 422, "check the request")
		return
	}
	self := int64(0)
	if !who.Manages(q.Unit) {
		if who.Role != "salesman" || !who.Can(q.Unit) || (q.Action != "explain" && q.Action != "list") {
			app.Fail(w, 403, "not allowed")
			return
		}
		self = who.Staff
	}
	if !who.Owner && q.Action != "list" && q.Action != "explain" {
		app.Fail(w, 403, "only the owner can decide a cash short")
		return
	}
	ctx := r.Context()
	if q.Action == "list" {
		var out []byte
		err := db.QueryRowContext(ctx, `SELECT coalesce(json_agg(x),'[]') FROM (SELECT a.id,a.client_id,a.shift_id,a.kind,a.amount,a.ref,a.account,a.note,a.actor,a.created_at,p.name salesman,s.created_at shift_at,
			CASE WHEN a.kind='assign' THEN `+owedSQL+` END owed,
			EXISTS(SELECT 1 FROM staff_receivables v WHERE v.unit_id=a.unit_id AND v.kind='reversal' AND v.ref=a.client_id) reversed
			FROM staff_receivables a JOIN parties p ON p.id=a.staff_id JOIN shifts s ON s.id=a.shift_id
			WHERE a.unit_id=$1 AND ($2=0 OR a.staff_id=$2)
			ORDER BY EXISTS(SELECT 1 FROM staff_receivables o WHERE o.unit_id=a.unit_id AND o.shift_id=a.shift_id AND o.kind='assign' AND `+strings.ReplaceAll(owedSQL, "a.", "o.")+`>0) DESC,a.id DESC LIMIT 200) x`, q.Unit, self).Scan(&out)
		if err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	q.Reason = strings.TrimSpace(q.Reason)
	if len(q.ClientID) < 8 || len(q.Reason) < 3 {
		app.Fail(w, 422, "a reason is required")
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT 1 FROM units WHERE id=$1 FOR UPDATE`, q.Unit); err != nil {
		app.Internal(w, err)
		return
	}
	kind := map[string]string{"explain": "explanation", "reject_explanation": "explanation_rejected", "assign": "assign", "recover": "recovery", "reverse": "reversal"}[q.Action]
	if kind == "" {
		app.Fail(w, 422, "unknown action")
		return
	}
	// A repeated request is answered as saved; the same id with other figures is refused.
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT kind=$3 AND ($4=0 OR amount=$4) AND ($5='' OR shift_id=$5) AND ($6='' OR ref=$6) AND ($7=0 OR staff_id=$7) AND note=$8 FROM staff_receivables WHERE unit_id=$1 AND client_id=$2`,
		q.Unit, q.ClientID, kind, q.Amount, q.Shift, q.Ref, self, q.Reason).Scan(&same)
	if err == nil && same {
		app.JSON(w, 200, map[string]bool{"ok": true})
		return
	} else if err == nil {
		app.Fail(w, 409, "this request id was already used")
		return
	} else if err != sql.ErrNoRows {
		app.Internal(w, err)
		return
	}

	shift, ref, account, amount := q.Shift, "", "", int64(0)
	var assigned string // kind of the row a reversal undoes
	var owed int64
	switch q.Action {
	case "recover":
		err = tx.QueryRowContext(ctx, `SELECT a.shift_id,`+owedSQL+` FROM staff_receivables a WHERE a.unit_id=$1 AND a.client_id=$2 AND a.kind='assign'`, q.Unit, q.Ref).Scan(&shift, &owed)
		if err == sql.ErrNoRows || (err == nil && (q.Amount <= 0 || q.Amount > owed)) {
			app.Fail(w, 409, "the recovery is more than what is owed")
			return
		}
		if q.Account != "cash" && q.Account != "safe" {
			app.Fail(w, 422, "choose where the money was received")
			return
		}
		ref, account, amount = q.Ref, q.Account, q.Amount
	case "reverse":
		var undone bool
		err = tx.QueryRowContext(ctx, `SELECT a.shift_id,a.kind,a.amount,coalesce(a.account,''),EXISTS(SELECT 1 FROM staff_receivables v WHERE v.unit_id=a.unit_id AND v.kind='reversal' AND v.ref=a.client_id)
			FROM staff_receivables a WHERE a.unit_id=$1 AND a.client_id=$2 AND a.kind IN('assign','recovery')`, q.Unit, q.Ref).Scan(&shift, &assigned, &amount, &account, &undone)
		if err == sql.ErrNoRows || (err == nil && undone) {
			app.Fail(w, 409, "not found or already reversed")
			return
		}
		if err == nil && assigned == "assign" {
			err = tx.QueryRowContext(ctx, `SELECT `+owedSQL+` FROM staff_receivables a WHERE a.unit_id=$1 AND a.client_id=$2`, q.Unit, q.Ref).Scan(&owed)
			if err == nil && owed != amount {
				app.Fail(w, 409, "reverse the recoveries first")
				return
			}
		}
		ref = q.Ref
	}
	if err != nil && err != sql.ErrNoRows {
		app.Internal(w, err)
		return
	}
	var staff int64
	var reversed bool
	err = tx.QueryRowContext(ctx, `SELECT staff_id,reversed_at IS NOT NULL FROM shifts WHERE id=$1 AND unit_id=$2 AND ($3=0 OR staff_id=$3) FOR UPDATE`, shift, q.Unit, self).Scan(&staff, &reversed)
	if err == sql.ErrNoRows {
		app.Fail(w, 404, "not found")
		return
	} else if err != nil {
		app.Internal(w, err)
		return
	}
	if reversed {
		app.Fail(w, 409, "this shift was reversed")
		return
	}
	left, err := shortLeft(ctx, tx, q.Unit, shift)
	if err != nil {
		app.Internal(w, err)
		return
	}
	leftAfter := left
	switch q.Action {
	case "explain", "reject_explanation":
		if left <= 0 {
			app.Fail(w, 409, "this shift has no open cash short")
			return
		}
	case "assign":
		if q.Amount <= 0 || q.Amount > left {
			app.Fail(w, 409, "the amount is more than the remaining short")
			return
		}
		amount, leftAfter = q.Amount, left-q.Amount
	case "reverse":
		if assigned == "assign" {
			leftAfter = left + amount
		}
	}
	var accountArg any
	if account != "" {
		accountArg = account
	}
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO staff_receivables(unit_id,client_id,shift_id,staff_id,kind,amount,ref,account,note,actor) VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,$9,$10) RETURNING id`,
		q.Unit, q.ClientID, shift, staff, kind, amount, ref, accountArg, q.Reason, who.Name).Scan(&id)
	// The short moves between "lost" (expenses) and "owed by staff"; money moves only when it is paid back.
	if err == nil && leftAfter != left {
		_, err = tx.ExecContext(ctx, `INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,'cash short/excess',$2,$3)`, q.Unit, leftAfter-left, shift)
	}
	if err == nil && (kind == "recovery" || assigned == "recovery") {
		signed, note := amount, "cash short recovery"
		if kind == "reversal" {
			signed, note = -amount, "cash short recovery reversed"
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO money(unit_id,account,amount,note) VALUES($1,$2,$3,$4)`, q.Unit, account, signed, note)
	}
	if err == nil {
		err = decisionAudit(ctx, tx, who, q.Unit, staff, fmt.Sprintf("Cash short %s #%d Rs %.2f: %s", kind, id, float64(amount)/100, q.Reason), map[string]any{
			"receivable_id": id, "shift_id": shift, "kind": kind, "amount": amount, "short_before": left, "short_after": leftAfter, "reason": q.Reason,
		})
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, map[string]bool{"ok": true})
}
