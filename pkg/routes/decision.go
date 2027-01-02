package routes

import (
	"context"
	"database/sql"
	"encoding/json"

	"fuelpro/pkg/app"
)

// shortLeft is what is still unexplained of a shift's cash short. Approved late udhaar and
// amounts moved to a salesman are both posted against it, so neither can exceed it.
func shortLeft(ctx context.Context, tx *sql.Tx, unit int64, shift string) (left int64, err error) {
	err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(amount),0) FROM expenses WHERE unit_id=$1 AND ref=$2 AND category='cash short/excess'`, unit, shift).Scan(&left)
	return
}

// decisionAudit writes one permanent, structured audit row inside the caller's transaction.
func decisionAudit(ctx context.Context, tx *sql.Tx, who app.Who, unit, staff int64, text string, data map[string]any) error {
	data["unit_id"], data["salesman_id"] = unit, staff
	data["approver_staff_id"] = who.Staff
	if who.Owner {
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM owners WHERE email=$1 AND org_id=$2`, who.Name, who.Org).Scan(&id); err != nil && err != sql.ErrNoRows {
			return err
		}
		data["approver_owner_id"] = id
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,staff_id,actor,detail,data) VALUES($1,$2,$3,$4,$5)`, unit, staff, who.Name, text, string(raw))
	return err
}
