package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"fuelpro/pkg/app"
)

// Approve lists pending shifts (GET) and approves or rejects one (POST).
func Approve(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, r.Method)
	if !ok {
		return
	}
	ctx := r.Context()
	var q struct {
		Unit    int64  `json:"unit"`
		ID      string `json:"id"`
		Approve bool   `json:"approve"`
		Back    bool   `json:"back"`
		Note    string `json:"note"`
	}
	if r.Method == http.MethodGet {
		q.Unit, _ = strconv.ParseInt(r.URL.Query().Get("unit"), 10, 64)
	} else if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	if !who.Manages(q.Unit) {
		app.Fail(w, 404, "not found")
		return
	}
	if r.Method == http.MethodGet {
		var out []byte
		err := db.QueryRowContext(ctx, `SELECT coalesce(json_agg(x),'[]') FROM (SELECT s.id,p.name staff,s.input,s.created_at FROM pending s JOIN parties p ON p.id=s.staff_id WHERE s.unit_id=$1 AND s.status='pending' ORDER BY s.created_at) x`, q.Unit).Scan(&out)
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
	if !q.Approve && len(q.Note) < 3 {
		app.Fail(w, 422, "a rejection reason is required")
		return
	}
	status := "rejected"
	if q.Back {
		status, q.Approve = "returned", false
	}
	if q.Approve {
		status = "approved"
	}
	var raw []byte
	var submitted time.Time
	err = tx.QueryRowContext(ctx, `UPDATE pending SET status=$1,decided_by=$2,note=$3,decided_at=now() WHERE id=$4 AND unit_id=$5 AND status='pending' AND ($6 OR staff_id<>$7) RETURNING input,created_at`, status, who.Name, q.Note, q.ID, q.Unit, who.Owner, who.Staff).Scan(&raw, &submitted)
	if err != nil {
		app.Fail(w, 409, "already decided, or it is your own shift")
		return
	}
	if q.Approve {
		var in app.Input
		if err = json.Unmarshal(raw, &in); err != nil {
			app.Internal(w, err)
			return
		}
		if old, _ := app.Backdated(in.Date, submitted); old && !who.Owner {
			app.Fail(w, 422, "only the owner can approve an old-dated shift")
			return
		}
		if _, _, err = app.Settle(ctx, tx, in, who.Name, submitted); err != nil {
			app.Fail(w, 422, err.Error())
			return
		}
		if _, err = tx.ExecContext(ctx, `UPDATE shifts SET entered_by=(SELECT name FROM parties WHERE id=$2) WHERE id=$1`, in.ID, in.StaffID); err != nil {
			app.Internal(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, map[string]bool{"ok": true})
}
