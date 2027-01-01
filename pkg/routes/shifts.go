package routes

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

// Shifts settles a manager's shift at once; a salesman's shift waits for approval.
func Shifts(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var in app.Input
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	if who.Role == "salesman" {
		in.StaffID = who.Staff
	}
	if err := in.Validate(); err != nil {
		app.Fail(w, 422, err.Error())
		return
	}
	if !who.Can(in.Unit) {
		app.Fail(w, 404, "not found")
		return
	}
	if in.Expense > 0 && len(strings.TrimSpace(in.Note)) < 3 {
		app.Fail(w, 422, "describe the expense")
		return
	}
	if in.Bank > 0 && in.BankID <= 0 {
		app.Fail(w, 422, "choose which bank account received the bank amount")
		return
	}
	if in.Digital > 0 && in.DigitalID <= 0 {
		app.Fail(w, 422, "choose which digital account received the digital amount")
		return
	}
	old, err := app.Backdated(in.Date, time.Now())
	if err != nil {
		app.Fail(w, 422, err.Error())
		return
	}
	if old && len(in.Reason) < 3 {
		app.Fail(w, 422, "give a reason for the old date")
		return
	}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	if err = app.Snapshot(ctx, tx, &in); err != nil {
		app.Fail(w, 422, err.Error())
		return
	}
	out := map[string]any{}
	if !who.Manages(in.Unit) || (old && !who.Owner) {
		raw, _ := json.Marshal(in)
		res, err := tx.ExecContext(ctx, `INSERT INTO pending(id,unit_id,staff_id,input) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, in.ID, in.Unit, in.StaffID, string(raw))
		if err != nil {
			app.Internal(w, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			app.Fail(w, 409, "already submitted")
			return
		}
		out["pending"] = true
	} else {
		sales, expected, err := app.Settle(ctx, tx, in, who.Name, time.Now())
		if err != nil {
			app.Fail(w, 422, err.Error())
			return
		}
		out["sales"], out["variance"] = sales, in.Counted-expected
	}
	if err = tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, out)
}
