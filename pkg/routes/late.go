package routes

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

// Late records udhaar remembered after a short shift. The shift is not changed.
func Late(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		Unit     int64  `json:"unit"`
		Action   string `json:"action"` // list, request, approve, reject
		ID       int64  `json:"id"`
		ClientID string `json:"client_id"`
		Shift    string `json:"shift_id"`
		Customer int64  `json:"customer_id"`
		Amount   int64  `json:"amount"`
		Reason   string `json:"reason"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
		app.Fail(w, 422, "check the request")
		return
	}
	// A salesman may ask, for his own shift only; nothing moves until the owner approves.
	self := int64(0)
	if !who.Manages(q.Unit) {
		if who.Role != "salesman" || !who.Can(q.Unit) || (q.Action != "request" && q.Action != "list") {
			app.Fail(w, 403, "not allowed")
			return
		}
		self = who.Staff
	}
	if !who.Owner && (q.Action == "approve" || q.Action == "reject") {
		app.Fail(w, 403, "not allowed")
		return
	}
	ctx := r.Context()
	if q.Action == "list" {
		var out []byte
		err := db.QueryRowContext(ctx, `SELECT coalesce(json_agg(x),'[]') FROM (SELECT l.id,l.amount,l.reason,l.status,l.created_at,s.created_at shift_at,p.name customer,st.name salesman,l.created_by,l.decided_by,l.decided_at,l.decision_note
			FROM late_udhaar l JOIN shifts s ON s.id=l.shift_id AND s.unit_id=l.unit_id JOIN parties p ON p.id=l.customer_id JOIN parties st ON st.id=s.staff_id
			WHERE l.unit_id=$1 AND ($2=0 OR s.staff_id=$2) ORDER BY (l.status='pending') DESC,l.id DESC LIMIT 50) x`, q.Unit, self).Scan(&out)
		if err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	q.Reason = strings.TrimSpace(q.Reason)
	switch q.Action {
	case "request":
		if q.Amount <= 0 || len(q.ClientID) < 8 || len(q.Reason) < 3 {
			app.Fail(w, 422, "amount and reason are required")
			return
		}
	case "approve", "reject":
		if len(q.Reason) < 3 {
			app.Fail(w, 422, "a decision reason is required")
			return
		}
	default:
		app.Fail(w, 422, "unknown action")
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	const refused = "not saved: check the remaining short, credit limit and status"
	if q.Action == "request" {
		// A repeated request keeps the first row.
		_, err = tx.ExecContext(ctx, `INSERT INTO late_udhaar(unit_id,client_id,shift_id,customer_id,amount,reason,created_by) SELECT s.unit_id,$2,s.id,p.id,$5,$6,$7 FROM shifts s JOIN parties p ON p.unit_id=s.unit_id AND p.id=$4 AND p.type='customer' WHERE s.unit_id=$1 AND s.id=$3 AND s.reversed_at IS NULL AND ($8=0 OR s.staff_id=$8) ON CONFLICT(unit_id,client_id) DO NOTHING`,
			q.Unit, q.ClientID, q.Shift, q.Customer, q.Amount, q.Reason, who.Name, self)
		var found int
		if err == nil {
			err = tx.QueryRowContext(ctx, `SELECT 1 FROM late_udhaar l JOIN shifts s ON s.id=l.shift_id WHERE l.unit_id=$1 AND l.client_id=$2 AND ($3=0 OR s.staff_id=$3)`, q.Unit, q.ClientID, self).Scan(&found)
		}
		if err == sql.ErrNoRows {
			app.Fail(w, 409, refused)
			return
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, map[string]bool{"ok": true})
		return
	}

	// Same lock order as shift posting, so balances and the credit limit cannot be raced.
	if _, err = tx.ExecContext(ctx, `SELECT 1 FROM units WHERE id=$1 FOR UPDATE`, q.Unit); err != nil {
		app.Internal(w, err)
		return
	}
	var shift, status string
	var customer, amount, staff int64
	var shiftAt, recordedAt time.Time
	var reversed bool
	// Lock the shift too, so that a second decision or a receivable cannot use the same short.
	err = tx.QueryRowContext(ctx, `SELECT l.shift_id,l.status,l.customer_id,l.amount,s.staff_id,s.created_at,l.created_at,s.reversed_at IS NOT NULL
		FROM late_udhaar l JOIN shifts s ON s.id=l.shift_id AND s.unit_id=l.unit_id WHERE l.id=$1 AND l.unit_id=$2 FOR UPDATE OF s,l`, q.ID, q.Unit).
		Scan(&shift, &status, &customer, &amount, &staff, &shiftAt, &recordedAt, &reversed)
	if err == sql.ErrNoRows || (err == nil && (status != "pending" || (q.Action == "approve" && reversed))) {
		app.Fail(w, 409, refused)
		return
	} else if err != nil {
		app.Internal(w, err)
		return
	}
	left, err := shortLeft(ctx, tx, q.Unit, shift)
	var before int64
	if err == nil {
		err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(amount),0) FROM ledger WHERE party_id=$1`, customer).Scan(&before)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	decision, after, leftAfter := "rejected", before, left
	if q.Action == "approve" {
		decision, after, leftAfter = "approved", before+amount, left-amount
		var fits bool
		if err = tx.QueryRowContext(ctx, `SELECT credit_limit=0 OR credit_limit>=$2 FROM parties WHERE id=$1`, customer, after).Scan(&fits); err != nil {
			app.Internal(w, err)
			return
		}
		if amount > left || !fits {
			app.Fail(w, 409, refused)
			return
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO ledger(unit_id,party_id,amount,note,shift_ref) SELECT unit_id,customer_id,amount,'late udhaar: '||reason,shift_id FROM late_udhaar WHERE id=$1`, q.ID)
		if err == nil {
			_, err = tx.ExecContext(ctx, `INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,'cash short/excess',$2,$3)`, q.Unit, -amount, shift)
		}
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE late_udhaar SET status=$2,decided_by=$3,decided_at=now(),decision_note=$4 WHERE id=$1`, q.ID, decision, who.Name, q.Reason)
	}
	if err == nil {
		err = decisionAudit(ctx, tx, who, q.Unit, staff, fmt.Sprintf("Late udhaar #%d %s Rs %.2f: %s", q.ID, decision, float64(amount)/100, q.Reason), map[string]any{
			"late_udhaar_id": q.ID, "customer_id": customer, "shift_id": shift, "transaction_at": shiftAt, "recorded_at": recordedAt,
			"amount": amount, "short_before": left, "short_after": leftAfter, "balance_before": before, "balance_after": after,
			"decision": decision, "reason": q.Reason,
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
