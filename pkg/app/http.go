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
	Fail(w, 500, "server error, please retry")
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
	err := db.QueryRowContext(ctx, `SELECT o.org_id,o.email FROM owner_sessions s JOIN owners o ON o.id=s.owner_id WHERE s.token_hash=$1 AND s.expires_at>now()`, Hash(key)).Scan(&who.Org, &who.Name)
	if err == nil {
		who.Owner, who.Role = true, "owner"
	} else if err == sql.ErrNoRows {
		err = db.QueryRowContext(ctx, `SELECT p.id,p.unit_id,p.name,p.role,st.org_id FROM sessions s JOIN parties p ON p.id=s.staff_id JOIN units u ON u.id=p.unit_id JOIN stations st ON st.id=u.station_id WHERE s.token_hash=$1 AND s.expires_at>now() AND p.active`, Hash(key)).Scan(&who.Staff, &who.Unit, &who.Name, &who.Role, &who.Org)
	}
	if err == sql.ErrNoRows {
		Fail(w, 401, "please sign in again")
		return nil, who, false
	} else if err != nil {
		Internal(w, err)
		return nil, who, false
	}
	var units string
	var expired bool
	err = db.QueryRowContext(ctx, `SELECT o.expires_at<now(),coalesce((SELECT string_agg(u.id::text,',') FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=o.id AND ($2::boolean OR u.id=$3)),'') FROM orgs o WHERE o.id=$1`, who.Org, who.Owner, who.Unit).Scan(&expired, &units)
	if err != nil {
		Internal(w, err)
		return nil, who, false
	}
	who.Units = map[int64]bool{}
	for _, v := range strings.Split(units, ",") {
		if id, e := strconv.ParseInt(v, 10, 64); e == nil {
			who.Units[id] = true
		}
	}
	// Expired subscriptions are read-only; payment requests stay open.
	if expired && r.Method != http.MethodGet && r.URL.Path != "/api/account" {
		Fail(w, 402, "subscription expired: you can view data but not add entries")
		return nil, who, false
	}
	return db, who, true
}
