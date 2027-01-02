package app

import (
	"context"
	"database/sql"
)

// HasCashMoves reports whether db/023_cashmove.sql has run. A failed check
// returns true, so that the real query reports the real error.
func HasCashMoves(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) bool {
	var ok bool
	err := q.QueryRowContext(ctx, `SELECT to_regclass('cash_moves') IS NOT NULL`).Scan(&ok)
	return err != nil || ok
}
