package routes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

// Reverse undoes a wrong shift: readings, stock and ledger. The original stays on record.
func Reverse(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		Unit   int64  `json:"unit"`
		ID     string `json:"id"`
		Reason string `json:"reason"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || len(strings.TrimSpace(q.Reason)) < 3 {
		app.Fail(w, 422, "a reason is required")
		return
	}
	if !who.Manages(q.Unit) {
		app.Fail(w, 404, "not found")
		return
	}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	var raw []byte
	var staff int64
	err = tx.QueryRowContext(ctx, `UPDATE shifts SET reversed_at=now(),reversed_by=$3 WHERE id=$1 AND unit_id=$2 AND reversed_at IS NULL RETURNING input,staff_id`, q.ID, q.Unit, who.Name).Scan(&raw, &staff)
	if err != nil {
		app.Fail(w, 409, "shift not found or already reversed")
		return
	}
	if !who.Owner && staff == who.Staff {
		app.Fail(w, 403, "another person must reverse your own shift")
		return
	}
	var in app.Input
	if err = json.Unmarshal(raw, &in); err != nil {
		app.Internal(w, err)
		return
	}
	var assigned bool
	err = tx.QueryRowContext(ctx, `SELECT to_regclass('staff_receivables') IS NOT NULL`).Scan(&assigned)
	if err == nil && assigned {
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM staff_receivables a WHERE a.unit_id=$1 AND a.shift_id=$2 AND a.kind='assign' AND NOT EXISTS(SELECT 1 FROM staff_receivables v WHERE v.unit_id=a.unit_id AND v.kind='reversal' AND v.ref=a.client_id))`, q.Unit, q.ID).Scan(&assigned)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	if assigned {
		app.Fail(w, 409, "reverse the staff receivable on this shift first")
		return
	}
	_, err = tx.ExecContext(ctx, `SELECT set_config('app.ref',$1,true)`, q.ID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO expenses(unit_id,category,amount,ref) SELECT unit_id,'reversed expense',-amount,ref FROM expenses WHERE unit_id=$1 AND ref=$2`, q.Unit, q.ID)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	for i := len(in.Lines) - 1; i >= 0; i-- {
		l := in.Lines[i]
		if _, err = tx.ExecContext(ctx, `SELECT set_config('app.price',$1,true)`, strconv.FormatInt(l.Price, 10)); err != nil {
			app.Internal(w, err)
			return
		}
		var item int64
		// Only the latest shift on a nozzle can be reversed.
		err = tx.QueryRowContext(ctx, `UPDATE nozzles SET reading=$1 WHERE id=$2 AND unit_id=$3 AND reading=$4 RETURNING item_id`, l.Opening, l.NozzleID, q.Unit, l.Closing).Scan(&item)
		if err != nil {
			app.Fail(w, 409, "reverse the newer shift on this nozzle first")
			return
		}
		if _, err = tx.ExecContext(ctx, `UPDATE items SET stock=stock+$1,sold=sold-$1 WHERE id=$2`, l.Closing-l.Opening-l.Test, item); err != nil {
			app.Internal(w, err)
			return
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE rate_readings SET shift_id=NULL WHERE shift_id=$1`, q.ID); err != nil {
		app.Internal(w, err)
		return
	}
	for _, s := range in.Items {
		if _, err = tx.ExecContext(ctx, `UPDATE items SET stock=stock+$1,sold=sold-$1 WHERE id=$2 AND unit_id=$3`, s.Qty, s.ItemID, q.Unit); err != nil {
			app.Internal(w, err)
			return
		}
	}
	// The received amount is recorded once, so a receiving shift cannot be undone yet.
	if len(in.Receipts) > 0 {
		app.Fail(w, 409, "a shift that received a handover cannot be reversed yet")
		return
	}
	if app.HasCashMoves(ctx, tx) {
	// The database refuses this if the handover was received or the advance settled.
	if _, err = tx.ExecContext(ctx, `UPDATE cash_moves SET status='reversed',reversed_by=$3,reversed_at=now(),reversal_reason=$4 WHERE unit_id=$1 AND from_shift=$2 AND status<>'reversed'`, q.Unit, q.ID, who.Name, q.Reason); err != nil {
		app.Fail(w, 409, "reverse the handover receipt or advance settlement first")
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO money(unit_id,account,amount,note,ref,sub_id,move_id) SELECT unit_id,account,-amount,'reversal',ref,sub_id,move_id FROM money WHERE unit_id=$1 AND ref=$2`, q.Unit, q.ID)
	} else {
	_, err = tx.ExecContext(ctx, `INSERT INTO money(unit_id,account,amount,note,ref,sub_id) SELECT unit_id,account,-amount,'reversal',ref,sub_id FROM money WHERE unit_id=$1 AND ref=$2`, q.Unit, q.ID)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO ledger(unit_id,party_id,amount,note) SELECT unit_id,party_id,-amount,'reversal' FROM ledger WHERE shift_ref=$1`, q.ID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,$2,$3,$4)`, q.Unit, staff, who.Name, "Shift reversed: "+q.Reason)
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
