package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"fuelpro/pkg/app"
)

// Login exchanges Station Code + Staff ID + PIN for a 12 hour session.
// The staff ID is a random code issued per person, so it cannot be counted up.
// Five wrong PINs lock the profile for 15 minutes.
func Login(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Station string `json:"station"`
		Staff   int64  `json:"staff_id"`
		Pin     string `json:"pin"`
	}
	db := app.DB()
	if r.Method == http.MethodDelete && db != nil {
		if _, err := db.ExecContext(r.Context(), `WITH o AS (DELETE FROM owner_sessions WHERE token_hash=$1) DELETE FROM sessions WHERE token_hash=$1 OR expires_at<now()`, app.Hash(r.Header.Get("X-App-Key"))); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, map[string]bool{"ok": true})
		return
	}
	if r.Method != http.MethodPost || db == nil || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	// Station code and staff ID must belong to the same station; the answer never says which part was wrong.
	var id int64
	err := db.QueryRowContext(r.Context(), `SELECT p.id FROM parties p JOIN units u ON u.id=p.unit_id JOIN stations s ON s.id=u.station_id
		WHERE p.staff_code=$1 AND p.type='staff' AND upper(s.code)=upper($2)`, q.Staff, strings.ToUpper(strings.TrimSpace(q.Station))).Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		app.Internal(w, err)
		return
	}
	var good bool
	if err == nil {
		err = db.QueryRowContext(r.Context(), `UPDATE parties SET
			fails=CASE WHEN pin_hash=crypt($2,pin_hash) THEN 0 WHEN locked_until IS NOT NULL THEN 1 ELSE fails+1 END,
			locked_until=CASE WHEN pin_hash<>crypt($2,pin_hash) AND locked_until IS NULL AND fails>=4 THEN now()+interval '15 minutes' END
			WHERE id=$1 AND type='staff' AND active AND pin_hash IS NOT NULL AND (locked_until IS NULL OR locked_until<now())
			RETURNING pin_hash=crypt($2,pin_hash)`, id, q.Pin).Scan(&good)
	}
	if err != nil && err != sql.ErrNoRows {
		app.Internal(w, err)
		return
	}
	if !good {
		msg := app.LockMessage(r.Context(), db, "parties", "id", id)
		if msg == "" {
			msg = "wrong station code, staff ID or PIN"
		}
		app.Fail(w, 401, msg)
		return
	}
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		app.Internal(w, err)
		return
	}
	token := hex.EncodeToString(b)
	if _, err = db.ExecContext(r.Context(), `INSERT INTO sessions VALUES($1,$2,now()+interval '12 hours')`, app.Hash(token), id); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, map[string]string{"token": token})
}
