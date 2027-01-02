package routes

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

var karachi = time.FixedZone("PKT", 5*3600)

// Purchase posts stock, average cost, supplier bill, carriage and tip in one transaction.
func Purchase(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q struct {
		ID       string `json:"id"`
		Unit     int64  `json:"unit"`
		Supplier int64  `json:"supplier"`
		Item     int64  `json:"item"`
		Invoice  string `json:"invoice"`
		Qty      int64  `json:"qty"`
		Rate     int64  `json:"rate"`
		Sale     int64  `json:"sale_rate"`
		Carriage int64  `json:"carriage"`
		Tip      int64  `json:"tip"`
	}
	const lim = 1_000_000_000
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil || len(q.ID) < 8 ||
		q.Qty <= 0 || q.Qty > lim || q.Rate <= 0 || q.Rate > 10_000_000 || q.Sale < 0 || q.Sale > 10_000_000 ||
		q.Carriage < 0 || q.Carriage > lim || q.Tip < 0 || q.Tip > lim {
		app.Fail(w, 422, "check quantity, rates and charges")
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
	var stock sql.NullInt64
	var cost, last, price int64
	err = tx.QueryRowContext(ctx, `SELECT stock,cost,last_rate,price FROM items WHERE id=$1 AND unit_id=$2 FOR UPDATE`, q.Item, q.Unit).Scan(&stock, &cost, &last, &price)
	if err != nil {
		app.Fail(w, 422, "product not in this business")
		return
	}
	if q.Sale == 0 {
		q.Sale = price
	}
	// One invoice number, one purchase: a bill entered twice would double the stock and what
	// the supplier is owed. The check runs inside the transaction and the unique index
	// purchases_invoice_once (db/020) backs it up if two requests race.
	q.Invoice = strings.TrimSpace(q.Invoice)
	var here int
	if err = tx.QueryRowContext(ctx, `SELECT 1 FROM parties WHERE unit_id=$1 AND id=$2 AND type='supplier'`, q.Unit, q.Supplier).Scan(&here); err != nil {
		app.Fail(w, 422, "supplier not in this business")
		return
	}
	if q.Invoice != "" {
		var saved time.Time
		err = tx.QueryRowContext(ctx, `SELECT created_at FROM purchases WHERE unit_id=$1 AND supplier_id=$2 AND lower(btrim(invoice))=lower($3) LIMIT 1`, q.Unit, q.Supplier, q.Invoice).Scan(&saved)
		if err == nil {
			app.Fail(w, 409, "invoice "+q.Invoice+" is already saved ("+saved.In(karachi).Format("02/01/2006")+"): each invoice number is saved once. Check the purchase history below, or use the next invoice number.")
			return
		}
		if err != sql.ErrNoRows {
			app.Internal(w, err)
			return
		}
	}
	avg := q.Rate // weighted average of old stock and this delivery
	if stock.Valid && stock.Int64 > 0 && cost > 0 {
		s, n := float64(stock.Int64), float64(q.Qty)
		avg = int64((s*float64(cost)+n*float64(q.Rate))/(s+n) + 0.5)
	}
	total := app.Value(q.Qty, q.Rate)
	res, err := tx.ExecContext(ctx, `INSERT INTO purchases(id,unit_id,supplier_id,item_id,invoice,qty,rate,old_rate,sale_rate,total,carriage,tip,cost,old_cost)
		SELECT $1,unit_id,id,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14 FROM parties WHERE unit_id=$2 AND id=$3 AND type='supplier' ON CONFLICT DO NOTHING`,
		q.ID, q.Unit, q.Supplier, q.Item, q.Invoice, q.Qty, q.Rate, last, q.Sale, total, q.Carriage, q.Tip, avg, cost)
	if err != nil {
		if strings.Contains(err.Error(), "purchases_invoice_once") {
			app.Fail(w, 409, "invoice "+q.Invoice+" is already saved: each invoice number is saved once")
			return
		}
		app.Internal(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n != 1 {
		app.Fail(w, 409, "this purchase was already saved: it is in the purchase history below")
		return
	}
	steps := []struct {
		query string
		args  []any
	}{
		{`SELECT set_config('app.ref',$1,true),set_config('app.actor',$2,true)`, []any{q.ID, who.Name}},
		{`UPDATE items SET stock=stock+$1,cost=$2,last_rate=$3,price=$4 WHERE id=$5`, []any{q.Qty, avg, q.Rate, q.Sale, q.Item}},
		{`INSERT INTO ledger(unit_id,party_id,amount,note) VALUES($1,$2,$3,$4)`, []any{q.Unit, q.Supplier, total, "purchase " + q.Invoice}},
		{`INSERT INTO expenses(unit_id,category,amount,ref) SELECT $1,c,a,$4 FROM (VALUES('carriage',$2::bigint),('driver tip',$3::bigint)) v(c,a) WHERE a>0`, []any{q.Unit, q.Carriage, q.Tip, q.ID}},
		{`INSERT INTO money(unit_id,account,amount,note,ref) SELECT $1,'cash',-$2::bigint,'carriage and tip',$3 WHERE $2::bigint>0`, []any{q.Unit, q.Carriage + q.Tip, q.ID}},
		{`INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,NULL,$2,$3)`, []any{q.Unit, who.Name, "Purchase " + q.Invoice}},
	}
	for _, s := range steps {
		if _, err = tx.ExecContext(ctx, s.query, s.args...); err != nil {
			if strings.Contains(err.Error(), "rate change open") {
				app.Fail(w, 422, "a rate change is open for this product: keep the present sale rate")
				return
			}
			if strings.Contains(err.Error(), "tank capacity exceeded") {
				app.Fail(w, 422, "delivery is larger than the tank capacity")
				return
			}
			app.Internal(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, map[string]int64{"total": total})
}
