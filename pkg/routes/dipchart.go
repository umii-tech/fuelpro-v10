package routes

import (
	"context"
	"database/sql"
	"errors"
)

type point struct {
	Mm  int64 `json:"mm"`
	Qty int64 `json:"qty"`
}

// saveChart replaces one tank's calibration chart. An empty list removes it.
func saveChart(ctx context.Context, tx *sql.Tx, unit, item int64, p []point) error {
	var capacity sql.NullInt64
	if tx.QueryRowContext(ctx, `SELECT capacity FROM items WHERE unit_id=$1 AND id=$2 AND stock IS NOT NULL FOR UPDATE`, unit, item).Scan(&capacity) != nil {
		return errors.New("choose a tank of this business")
	}
	if len(p) == 1 || len(p) > 2000 {
		return errors.New("a chart needs 2 to 2000 lines")
	}
	for i, x := range p {
		if x.Mm < 0 || x.Mm > 100000 || x.Qty < 0 || (i > 0 && (x.Mm <= p[i-1].Mm || x.Qty <= p[i-1].Qty)) {
			return errors.New("cm and litres must both increase on every line")
		}
		if capacity.Valid && x.Qty > capacity.Int64 {
			return errors.New("the chart has more litres than the tank capacity")
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM dip_charts WHERE unit_id=$1 AND item_id=$2`, unit, item); err != nil {
		return err
	}
	for _, x := range p {
		if _, err := tx.ExecContext(ctx, `INSERT INTO dip_charts VALUES($1,$2,$3,$4)`, unit, item, x.Mm, x.Qty); err != nil {
			return err
		}
	}
	return nil
}

// chartDip records a dip given in millimetres. The server works out the litres from the
// chart, on a straight line between the two nearest rows; a difference needs a reason.
func chartDip(ctx context.Context, tx *sql.Tx, unit, item, mm int64, note, actor string) error {
	var qty sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT round(a.qty+($3-a.mm)::numeric*coalesce((b.qty-a.qty)::numeric/nullif(b.mm-a.mm,0),0))::bigint
		FROM (SELECT mm,qty FROM dip_charts WHERE unit_id=$1 AND item_id=$2 AND mm<=$3 ORDER BY mm DESC LIMIT 1) a,
		     (SELECT mm,qty FROM dip_charts WHERE unit_id=$1 AND item_id=$2 AND mm>=$3 ORDER BY mm LIMIT 1) b`, unit, item, mm).Scan(&qty)
	if err != nil || !qty.Valid {
		return errors.New("this dip is outside the tank's chart")
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO dips(unit_id,item_id,measured,book,actor,mm,note) SELECT unit_id,id,$3,stock,$4,$5,$6 FROM items
		WHERE unit_id=$1 AND id=$2 AND stock IS NOT NULL AND (stock=$3 OR length($6)>=3)`, unit, item, qty.Int64, actor, mm, note)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("give a reason for the difference")
	}
	return nil
}
