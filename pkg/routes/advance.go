package routes

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"fuelpro/pkg/app"
)

// Advance lists, approves and settles advances, and reverses a settlement.
func Advance(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		Unit       int64  `json:"unit"`
		Action     string `json:"action"` // list, approve, settle, reverse
		Move       int64  `json:"move_id"`
		ClientID   string `json:"client_id"`
		Kind       string `json:"kind"` // purchase, cash_return
		PurchaseID string `json:"purchase_id"`
		Amount     int64  `json:"amount"`
		Reason     string `json:"reason"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
		app.Fail(w, 422, "check the request")
		return
	}
	// Approving and reversing are the owner's; a manager may list and settle.
	if !who.Manages(q.Unit) || (!who.Owner && (q.Action == "approve" || q.Action == "reverse")) {
		app.Fail(w, 403, "not allowed")
		return
	}
	ctx := r.Context()
	if q.Action == "list" {
		var out []byte
		err := db.QueryRowContext(ctx, `SELECT coalesce(json_agg(x),'[]') FROM (SELECT m.id,m.type,m.amount,move_outstanding(m) outstanding,m.status,(m.approved_by IS NULL) unapproved,m.purpose,coalesce(p.name,m.recipient_name) recipient,m.created_at FROM cash_moves m LEFT JOIN parties p ON p.id=m.to_staff WHERE m.unit_id=$1 AND m.type IN('owner_advance','purchase_advance') AND m.status IN('pending','confirmed') ORDER BY m.id) x`, q.Unit).Scan(&out)
		if err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	var status string
	err = tx.QueryRowContext(ctx, `SELECT status FROM cash_moves WHERE id=$1 AND unit_id=$2 AND type IN('owner_advance','purchase_advance') FOR UPDATE`, q.Move, q.Unit).Scan(&status)
	if err == sql.ErrNoRows {
		app.Fail(w, 404, "not found")
		return
	} else if err != nil {
		app.Internal(w, err)
		return
	}
	run := func(query string, args ...any) {
		if err == nil {
			_, err = tx.ExecContext(ctx, query, args...)
		}
	}
	// post moves a settled amount out of the advance; a negative amount puts it back.
	post := func(kind, purchase string, amount int64) {
		run(`INSERT INTO money(unit_id,account,amount,note,move_id) VALUES($1,'advance',$2,'advance settlement',$3)`, q.Unit, -amount, q.Move)
		if kind == "cash_return" {
			run(`INSERT INTO money(unit_id,account,amount,note,move_id) VALUES($1,'cash',$2,'advance cash return',$3)`, q.Unit, amount, q.Move)
		} else {
			// The purchase is already recorded on the supplier's account: this only pays it.
			run(`INSERT INTO ledger(unit_id,party_id,amount,note) SELECT unit_id,supplier_id,$3,'paid from advance' FROM purchases WHERE unit_id=$1 AND id=$2`, q.Unit, purchase, -amount)
		}
	}
	switch q.Action {
	case "approve":
		if status == "reversed" {
			app.Fail(w, 409, "this advance was reversed")
			return
		}
		if status == "pending" {
			run(`UPDATE cash_moves SET status='confirmed',approved_by=$2,approved_at=now() WHERE id=$1`, q.Move, who.Name)
		}
	case "settle":
		if q.Amount <= 0 || len(q.ClientID) < 8 || (q.Kind != "purchase" && q.Kind != "cash_return") || (q.Kind == "purchase") != (q.PurchaseID != "") {
			app.Fail(w, 422, "check the settlement")
			return
		}
		var same bool
		e := tx.QueryRowContext(ctx, `SELECT move_id=$3 AND kind=$4 AND amount=$5 AND coalesce(purchase_id,'')=$6 FROM advance_settlements WHERE unit_id=$1 AND client_id=$2`, q.Unit, q.ClientID, q.Move, q.Kind, q.Amount, q.PurchaseID).Scan(&same)
		if e == nil && same {
			app.JSON(w, 200, map[string]bool{"ok": true})
			return
		} else if e == nil {
			app.Fail(w, 409, "this request id was already used")
			return
		} else if e != sql.ErrNoRows {
			app.Internal(w, e)
			return
		}
		run(`INSERT INTO advance_settlements(unit_id,move_id,client_id,kind,purchase_id,amount,actor) VALUES($1,$2,$3,$4,NULLIF($5,''),$6,$7)`, q.Unit, q.Move, q.ClientID, q.Kind, q.PurchaseID, q.Amount, who.Name)
		post(q.Kind, q.PurchaseID, q.Amount)
	case "reverse":
		if len(strings.TrimSpace(q.Reason)) < 3 {
			app.Fail(w, 422, "a reason is required")
			return
		}
		var kind, purchase string
		var amount int64
		e := tx.QueryRowContext(ctx, `UPDATE advance_settlements SET reversed_at=now(),reversed_by=$4,reversal_reason=$5 WHERE unit_id=$1 AND move_id=$2 AND client_id=$3 AND reversed_at IS NULL RETURNING kind,coalesce(purchase_id,''),amount`, q.Unit, q.Move, q.ClientID, who.Name, q.Reason).Scan(&kind, &purchase, &amount)
		if e != nil {
			app.Fail(w, 409, "settlement not found or already reversed")
			return
		}
		post(kind, purchase, -amount)
	default:
		app.Fail(w, 422, "unknown action")
		return
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		app.Fail(w, 409, "not saved: check approval, outstanding amount and bill")
		return
	}
	app.JSON(w, 200, map[string]bool{"ok": true})
}
