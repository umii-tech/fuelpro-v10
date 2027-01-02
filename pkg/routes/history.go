package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"fuelpro/pkg/app"
)

const month = `date_trunc('month',created_at AT TIME ZONE 'Asia/Karachi')=date_trunc('month',now() AT TIME ZONE 'Asia/Karachi')`

const historySQL = `SELECT json_build_object('unit_id',$1::bigint,
 'gross',(SELECT coalesce(round(sum(-qty::numeric*(price-cost))/1000),0) FROM movements WHERE unit_id=$1 AND kind IN('sale','reversal') AND cost>0 AND ` + month + `)
 -(SELECT coalesce(sum(amount),0) FROM expenses WHERE unit_id=$1 AND category='discount' AND ` + month + `),
 'uncosted',(SELECT count(*) FROM movements WHERE unit_id=$1 AND kind='sale' AND cost=0 AND ` + month + `),
 'spent',(SELECT coalesce(sum(amount),0) FROM expenses WHERE unit_id=$1 AND ` + month + `),
 'stock',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT i.name item,m.kind,m.qty,m.balance,m.created_at FROM movements m JOIN items i ON i.id=m.item_id WHERE m.unit_id=$1 ORDER BY m.id DESC LIMIT 200) x),
 'rates',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT i.name item,h.old_price,h.new_price,h.stock,h.cost,h.actor,h.created_at FROM rate_history h JOIN items i ON i.id=h.item_id WHERE h.unit_id=$1 ORDER BY h.id DESC LIMIT 100) x),
 'purchases',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.*,i.name item,s.name supplier FROM purchases p JOIN items i ON i.id=p.item_id JOIN parties s ON s.id=p.supplier_id WHERE p.unit_id=$1 ORDER BY p.created_at DESC LIMIT 100) x),
 'expenses',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT category,amount,created_at FROM expenses WHERE unit_id=$1 ORDER BY id DESC LIMIT 200) x),
 'khataTotals',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT party_id,min(created_at) first_at,max(created_at) FILTER (WHERE amount<0 AND note<>'reversal') last_paid,sum(amount) balance,coalesce(sum(-amount) FILTER (WHERE amount<0 AND note<>'reversal'),0)-coalesce(sum(amount) FILTER (WHERE amount>0 AND note='reversal'),0) paid FROM ledger WHERE unit_id=$1 GROUP BY party_id) x),
 'ledger',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT id seq,party_id,amount,note,created_at,sum(amount) OVER (PARTITION BY party_id ORDER BY id) balance FROM ledger WHERE unit_id=$1 ORDER BY id DESC LIMIT 500) x))`

// History is for owners and managers; it exposes costs.
func History(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodGet)
	if !ok {
		return
	}
	unit, _ := strconv.ParseInt(r.URL.Query().Get("unit"), 10, 64)
	if !who.Manages(unit) {
		app.Fail(w, 404, "not found")
		return
	}
	var out []byte
	if err := db.QueryRowContext(r.Context(), historySQL, unit).Scan(&out); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, json.RawMessage(out))
}
