package app

import (
	"context"
	"database/sql"
	"fmt"
)

// LockMessage reports the minutes left on a lock, or "". table and col are constants.
func LockMessage(ctx context.Context, db *sql.DB, table, col string, id any) string {
	var m int
	q := "SELECT ceil(extract(epoch FROM locked_until-now())/60)::int FROM " + table + " WHERE " + col + "=$1 AND locked_until>now()"
	if db.QueryRowContext(ctx, q, id).Scan(&m) != nil {
		return ""
	}
	return fmt.Sprintf("Account locked, %d minute baaki", m)
}
