package app

import (
	"context"
	"database/sql"
	"errors"
	"sort"
)

type POS struct {
	ID       string `json:"id"`
	Customer int64  `json:"customer"`
	Sub      int64  `json:"sub"` // 0 = paid now
	Account  string `json:"account"`
	Discount int64  `json:"discount"`
	Items    []Sale `json:"items"`
}

func exec(ctx context.Context, tx *sql.Tx, msg, q string, args ...any) error {
	res, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return errors.New(msg)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New(msg)
	}
	return nil
}

// Sell posts a Lube counter sale. Discounts above the limit need a manager.
func Sell(ctx context.Context, tx *sql.Tx, unit int64, p POS, actor string, manager bool) (int64, error) {
	if len(p.ID) < 8 || len(p.Items) == 0 || p.Discount < 0 {
		return 0, errors.New("add at least one item")
	}
	var limit int64
	if tx.QueryRowContext(ctx, `SELECT discount_pct FROM units WHERE id=$1 AND kind='lube' FOR UPDATE`, unit).Scan(&limit) != nil {
		return 0, errors.New("counter sales are for the Lube business only")
	}
	err := exec(ctx, tx, "already saved, or wrong customer or account", `INSERT INTO sales(id,unit_id,actor,customer_id,account,discount)
		SELECT $1,$2,$3,NULLIF($4,0),$5,$6 WHERE $5 IN('cash','bank','digital') AND ($4=0 OR EXISTS(SELECT 1 FROM parties WHERE id=$4 AND unit_id=$2 AND type='customer')) ON CONFLICT DO NOTHING`, p.ID, unit, actor, p.Customer, p.Account, p.Discount)
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `SELECT set_config('app.ref',$1,true)`, p.ID); err != nil {
		return 0, err
	}
	sort.Slice(p.Items, func(i, j int) bool { return p.Items[i].ItemID < p.Items[j].ItemID })
	var gross int64
	for _, it := range p.Items {
		if it.Qty <= 0 || it.Qty > 1_000_000_000 {
			return 0, errors.New("check the quantity")
		}
		var price int64
		if tx.QueryRowContext(ctx, `UPDATE items SET stock=stock-$1,sold=sold+$1 WHERE id=$2 AND unit_id=$3 RETURNING price`, it.Qty, it.ItemID, unit).Scan(&price) != nil {
			return 0, errors.New("not enough stock")
		}
		if err = exec(ctx, tx, "add each product only once", `INSERT INTO sale_lines(sale_id,unit_id,item_id,qty,price) VALUES($1,$2,$3,$4,$5)`, p.ID, unit, it.ItemID, it.Qty, price); err != nil {
			return 0, err
		}
		gross += Value(it.Qty, price)
	}
	if p.Discount > gross || (!manager && p.Discount*100 > gross*limit) {
		return 0, errors.New("discount is above your limit")
	}
	total := gross - p.Discount
	if err = exec(ctx, tx, "save failed", `UPDATE sales SET gross=$2,total=$3 WHERE id=$1`, p.ID, gross, total); err != nil {
		return 0, err
	}
	if p.Discount > 0 {
		if err = exec(ctx, tx, "save failed", `INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,'discount',$2,$3)`, unit, p.Discount, p.ID); err != nil {
			return 0, err
		}
	}
	if p.Customer == 0 {
		return total, exec(ctx, tx, "save failed", `INSERT INTO money(unit_id,account,amount,note,ref) VALUES($1,$2,$3,'counter sale',$4)`, unit, p.Account, total, p.ID)
	}
	if err = exec(ctx, tx, "save failed", `INSERT INTO ledger(unit_id,party_id,amount,note,shift_ref) VALUES($1,$2,$3,'counter udhaar',$4)`, unit, p.Customer, total, p.ID); err != nil {
		return 0, err
	}
	return total, exec(ctx, tx, "credit limit exceeded", `SELECT 1 FROM parties p WHERE id=$1 AND (credit_limit=0 OR credit_limit>=(SELECT sum(amount) FROM ledger WHERE party_id=p.id))`, p.Customer)
}

// Return takes back part of one line and refunds its share of the discounted price.
func Return(ctx context.Context, tx *sql.Tx, unit int64, sale string, item, qty int64) (int64, error) {
	var gross, discount, total, refunded, price, customer int64
	var account string
	if qty <= 0 || tx.QueryRowContext(ctx, `SELECT gross,discount,total,refunded,coalesce(customer_id,0),account FROM sales WHERE id=$1 AND unit_id=$2 FOR UPDATE`, sale, unit).Scan(&gross, &discount, &total, &refunded, &customer, &account) != nil {
		return 0, errors.New("sale not found")
	}
	if tx.QueryRowContext(ctx, `UPDATE sale_lines SET returned=returned+$1 WHERE sale_id=$2 AND item_id=$3 AND returned+$1<=qty RETURNING price`, qty, sale, item).Scan(&price) != nil {
		return 0, errors.New("return is more than was sold")
	}
	value := Value(qty, price)
	share := int64(0)
	if gross > 0 {
		share = int64(float64(discount)*float64(value)/float64(gross) + 0.5)
	}
	refund := min(value-share, total-refunded)
	var left int64
	if err := tx.QueryRowContext(ctx, `SELECT sum(qty-returned) FROM sale_lines WHERE sale_id=$1`, sale).Scan(&left); err != nil {
		return 0, err
	}
	if left == 0 {
		refund = total - refunded // no paisa left behind
	}
	steps := []struct {
		q    string
		args []any
	}{
		{`SELECT set_config('app.ref',$1,true)`, []any{sale}},
		{`UPDATE items SET stock=stock+$1,sold=sold-$1 WHERE id=$2 AND unit_id=$3`, []any{qty, item, unit}},
		{`UPDATE sales SET refunded=refunded+$2 WHERE id=$1`, []any{sale, refund}},
		{`INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,'discount',$2,$3)`, []any{unit, refund - value, sale}},
	}
	if customer == 0 {
		steps = append(steps, struct {
			q    string
			args []any
		}{`INSERT INTO money(unit_id,account,amount,note,ref) VALUES($1,$2,$3,'sale return',$4)`, []any{unit, account, -refund, sale}})
	} else {
		steps = append(steps, struct {
			q    string
			args []any
		}{`INSERT INTO ledger(unit_id,party_id,amount,note,shift_ref) VALUES($1,$2,$3,'sale return',$4)`, []any{unit, customer, -refund, sale}})
	}
	for _, s := range steps {
		if err := exec(ctx, tx, "return failed", s.q, s.args...); err != nil {
			return 0, err
		}
	}
	return refund, nil
}
