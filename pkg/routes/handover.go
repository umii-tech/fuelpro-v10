package routes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"fuelpro/pkg/app"
)

// Handover records the owner's decision on a short handover. Nothing here is
// automatic and nothing is taken from salary.
func Handover(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		Unit     int64  `json:"unit"`
		Move     int64  `json:"move_id"`
		ClientID string `json:"client_id"`
		Outcome  string `json:"outcome"`
		Amount   int64  `json:"amount"`
		Reason   string `json:"reason"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || len(strings.TrimSpace(q.Reason)) < 3 || q.Amount <= 0 || len(q.ClientID) < 8 ||
		(q.Outcome != "received_later" && q.Outcome != "sender_liable" && q.Outcome != "receiver_liable") {
		app.Fail(w, 422, "check the amount, outcome and reason")
		return
	}
	if !who.Owner || !who.Manages(q.Unit) {
		app.Fail(w, 403, "only the owner can decide a handover difference")
		return
	}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	// Lock the movement first, so that a double tap waits and then finds the saved row.
	var from, to int64
	err = tx.QueryRowContext(ctx, `SELECT from_staff,to_staff FROM cash_moves WHERE id=$1 AND unit_id=$2 AND type='handover' FOR UPDATE`, q.Move, q.Unit).Scan(&from, &to)
	if err == sql.ErrNoRows {
		app.Fail(w, 404, "not found")
		return
	} else if err != nil {
		app.Internal(w, err)
		return
	}
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT move_id=$3 AND outcome=$4 AND amount=$5 FROM handover_resolutions WHERE unit_id=$1 AND client_id=$2`, q.Unit, q.ClientID, q.Move, q.Outcome, q.Amount).Scan(&same)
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
	staff := to
	if q.Outcome == "sender_liable" {
		staff = from
	}
	// The database refuses a movement that is not disputed, or more than the difference.
	if _, err = tx.ExecContext(ctx, `INSERT INTO handover_resolutions(unit_id,move_id,client_id,outcome,amount,responsible_staff,reason,actor) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		q.Unit, q.Move, q.ClientID, q.Outcome, q.Amount, staff, q.Reason, who.Name); err != nil {
		app.Fail(w, 409, "no open difference, or the amount is too large")
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO money(unit_id,account,amount,note,move_id) VALUES($1,'transit',$2,'handover difference',$3)`, q.Unit, -q.Amount, q.Move)
	if err == nil && q.Outcome == "received_later" {
		_, err = tx.ExecContext(ctx, `INSERT INTO money(unit_id,account,amount,note,move_id) VALUES($1,'cash',$2,'handover difference received',$3)`, q.Unit, q.Amount, q.Move)
	} else if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO staff_loans(unit_id,staff_id,kind,amount,note,actor) VALUES($1,$2,'loan',$3,$4,$5)`, q.Unit, staff, q.Amount, "handover difference: "+q.Reason, who.Name)
	}
	// Both salesmen see the owner's decision under the same transfer id.
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,staff_id,actor,detail) SELECT $1,s,$2,$3 FROM unnest(ARRAY[$4::int,$5::int]) s`, q.Unit, who.Name,
			fmt.Sprintf("Cash movement #%d difference Rs %.2f %s: %s", q.Move, float64(q.Amount)/100, strings.ReplaceAll(q.Outcome, "_", " "), q.Reason), from, to)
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
