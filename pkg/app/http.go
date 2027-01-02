package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	_ "github.com/lib/pq"
)

var (
	once sync.Once
	db   *sql.DB
)

func JSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func Fail(w http.ResponseWriter, code int, msg string) {
	JSON(w, code, map[string]string{"error": msg})
}

func Internal(w http.ResponseWriter, err error) {
	log.Println(err)
	msg := "server error, please retry"
	if e := err.Error(); strings.Contains(e, "does not exist") && (strings.Contains(e, "cash_moves") || strings.Contains(e, "move_id") || strings.Contains(e, "advance_settlements") || strings.Contains(e, "handover_resolutions")) {
		msg = "database update pending: run db/023_cashmove.sql"
	}
	Fail(w, 500, msg)
}

// Who is the caller. Units is the only set of businesses this caller may touch.
type Who struct {
	Owner            bool
	Org, Unit, Staff int64
	Name, Role       string
	Units            map[int64]bool
}

func (u Who) Can(unit int64) bool     { return u.Units[unit] }
func (u Who) Manages(unit int64) bool { return u.Can(unit) && (u.Owner || u.Role == "manager") }

// Platform reports whether an email is on the server's platform owner list.
func Platform(email string) bool {
	// Fixed in code on purpose: no environment value or request can add a licence manager.
	for _, e := range []string{"umartechstudio@gmail.com", "umiiitstudio@gmail.com", "umiitechstudio@gmail.com", "janigulsada@gmail.com"} {
		if strings.EqualFold(e, email) {
			return true
		}
	}
	return false
}

func Hash(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}

// DB returns the pooled connection.
func DB() *sql.DB {
	once.Do(func() {
		var err error
		if db, err = sql.Open("postgres", os.Getenv("DATABASE_URL")); err != nil {
			log.Println(err)
			return
		}
		db.SetMaxOpenConns(3)
	})
	return db
}

// Route names the API function asked for: Vercel rewrites /api/<name> to /api/index?route=<name>.
func Route(r *http.Request) string {
	if n := r.URL.Query().Get("route"); n != "" {
		return n
	}
	return strings.TrimPrefix(r.URL.Path, "/api/")
}

// guardSQL identifies the caller in one round trip: the owner session first, else the staff
// session, with the organisation's read-only state and the businesses this caller may touch.
// staff = 0 marks an owner session, whose business list is every unit of the organisation.
const guardSQL = `SELECT x.org,x.name,x.staff=0,x.staff,x.unit,x.role,o.expires_at<now(),o.saved_expiry IS NOT NULL,
 (SELECT coalesce(string_agg(u.id::text,','),'') FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=x.org AND (x.staff=0 OR u.id=x.unit))
 FROM (
  SELECT o.org_id org,o.email name,0::bigint staff,0::bigint unit,'owner'::text role FROM owner_sessions s JOIN owners o ON o.id=s.owner_id WHERE s.token_hash=$1 AND s.expires_at>now()
  UNION ALL
  SELECT st.org_id,p.name,p.id::bigint,p.unit_id::bigint,p.role FROM sessions s JOIN parties p ON p.id=s.staff_id JOIN units u ON u.id=p.unit_id JOIN stations st ON st.id=u.station_id
  WHERE s.token_hash=$1 AND s.expires_at>now() AND p.active
 ) x JOIN orgs o ON o.id=x.org ORDER BY x.staff LIMIT 1`

// Guard checks method and owner key or staff session.
func Guard(w http.ResponseWriter, r *http.Request, method string) (*sql.DB, Who, bool) {
	var who Who
	if r.Method != method {
		Fail(w, 405, "method not allowed")
		return nil, who, false
	}
	if DB() == nil {
		Fail(w, 500, "database not configured")
		return nil, who, false
	}
	ctx, key := r.Context(), r.Header.Get("X-App-Key")
	var units string
	var expired, suspended bool
	err := db.QueryRowContext(ctx, guardSQL, Hash(key)).Scan(&who.Org, &who.Name, &who.Owner, &who.Staff, &who.Unit, &who.Role, &expired, &suspended, &units)
	if err == sql.ErrNoRows {
		Fail(w, 401, "please sign in again")
		return nil, who, false
	} else if err != nil {
		Internal(w, err)
		return nil, who, false
	}
	who.Units = map[int64]bool{}
	for _, v := range strings.Split(units, ",") {
		if id, e := strconv.ParseInt(v, 10, 64); e == nil {
			who.Units[id] = true
		}
	}
	// An expired or suspended organisation is read-only. Two things stay open, decided by the
	// route name so it also holds on Vercel (where every path is /api/index): the subscription
	// page, so the business can still send a payment request, and sign-out.
	if (expired || suspended) && r.Method != http.MethodGet && Route(r) != "account" && Route(r) != "login" {
		msg := "subscription expired: you can view data but not add entries"
		if suspended {
			msg = "this business is suspended: you can view data but not add entries"
		}
		JSON(w, 402, map[string]any{"error": msg, "expired": expired && !suspended, "suspended": suspended})
		return nil, who, false
	}
	return db, who, true
}
