package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

const inRange = ` AND (x.created_at AT TIME ZONE 'Asia/Karachi')::date BETWEEN $2::date AND $3::date`

// No row limits, so every total matches its detail rows.
const reportSQL = `SELECT json_build_object(
 'pos',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,x.actor,x.discount,x.total,x.refunded,x.total-x.refunded net FROM sales x WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'shifts',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name staff,x.sales,x.expected,x.counted,x.counted-x.expected variance FROM shifts x JOIN parties p ON p.id=x.staff_id WHERE x.unit_id=$1 AND x.reversed_at IS NULL` + inRange + ` ORDER BY x.created_at) t),
 'purchases',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name supplier,x.invoice,x.qty,x.rate,x.total FROM purchases x JOIN parties p ON p.id=x.supplier_id WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'expenses',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,x.category,x.amount FROM expenses x WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'khata',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name,p.type,x.note,x.amount FROM ledger x JOIN parties p ON p.id=x.party_id WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'credit',(SELECT coalesce(json_agg(t ORDER BY t.created_at,(t.amount<0),t.id),'[]') FROM (SELECT x.id,x.created_at,coalesce(s.name,o.actor,x.actor,'Office') salesman,p.name,p.type,x.note,x.amount,x.balance
  FROM (SELECT *,sum(amount) OVER (PARTITION BY party_id ORDER BY created_at,(amount<0),id) balance FROM ledger WHERE unit_id=$1) x JOIN parties p ON p.id=x.party_id
  LEFT JOIN shifts h ON h.id=x.shift_ref LEFT JOIN parties s ON s.id=h.staff_id LEFT JOIN sales o ON o.id=x.shift_ref
  WHERE x.note NOT IN('reversal','opening balance') AND h.reversed_at IS NULL AND (p.type='customer' OR (p.type='supplier' AND x.amount<0))` + inRange + `) t),
 'audit',(SELECT coalesce(json_agg(t ORDER BY t.created_at),'[]') FROM (SELECT x.created_at,x.input->>'date' shift_date,x.input->>'shift_type' shift_type,p.name staff,x.entered_by,q.decided_by approved_by,x.sales,x.counted-x.expected variance,x.reversed_by,a.detail reason
  FROM shifts x JOIN parties p ON p.id=x.staff_id
  LEFT JOIN pending q ON q.id=x.id AND q.status='approved'
  LEFT JOIN audit a ON a.unit_id=x.unit_id AND a.created_at=x.reversed_at AND a.detail LIKE 'Shift reversed:%'
  WHERE x.unit_id=$1` + inRange + `) t),
 'money',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,x.account,x.note,x.amount FROM money x WHERE x.unit_id=$1 AND x.amount<>0` + inRange + ` ORDER BY x.created_at) t),
 'pl',(SELECT to_jsonb(t) FROM (SELECT
  (SELECT coalesce(round(sum(-qty::numeric*(price-cost))/1000),0) FROM movements x WHERE x.unit_id=$1 AND x.kind IN('sale','reversal') AND x.cost>0` + inRange + `) margin,
  (SELECT coalesce(sum(x.amount),0) FROM expenses x WHERE x.unit_id=$1 AND x.category='discount'` + inRange + `) discount,
  (SELECT count(*) FROM movements x WHERE x.unit_id=$1 AND x.kind='sale' AND x.cost=0` + inRange + `) uncosted,
  (SELECT coalesce(sum(x.amount),0) FROM expenses x WHERE x.unit_id=$1 AND x.category<>'discount'` + inRange + `) expenses) t),
 'products',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT i.name,coalesce(sum(-x.qty),0) qty,
  coalesce(round(sum(-x.qty::numeric*x.price)/1000),0) sales,
  coalesce(round(sum(-x.qty::numeric*(x.price-x.cost)) FILTER(WHERE x.cost>0)/1000),0) margin
  FROM movements x JOIN items i ON i.id=x.item_id WHERE x.unit_id=$1 AND x.kind IN('sale','reversal')` + inRange + `
  GROUP BY i.name HAVING coalesce(sum(-x.qty),0)<>0 ORDER BY sales DESC) t))`

// Report serves date-range reports and, with backup=1, the owner's data export.
func Report(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodGet)
	if !ok {
		return
	}
	q := r.URL.Query()
	var out []byte
	var err error
	if q.Get("backup") == "1" {
		if !who.Owner {
			app.Fail(w, 404, "not found")
			return
		}
		parts := []string{`'stations',(SELECT coalesce(json_agg(s),'[]') FROM stations s WHERE org_id=$1)`,
			`'units',(SELECT coalesce(json_agg(u),'[]') FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=$1)`}
		for _, t := range []string{"parties", "items", "nozzles", "shifts", "pending", "ledger", "money", "payroll", "sales", "sale_lines", "purchases", "expenses", "movements", "rate_history", "audit", "attendance", "dips", "meter_resets", "staff_loans"} {
			// Table names come from this fixed list; secrets are stripped from every row.
			parts = append(parts, `'`+t+`',(SELECT coalesce(json_agg(to_jsonb(x)-'pin_hash'-'fails'-'locked_until'),'[]') FROM `+t+` x JOIN units u ON u.id=x.unit_id JOIN stations s ON s.id=u.station_id WHERE s.org_id=$1)`)
		}
		err = db.QueryRowContext(r.Context(), `SELECT json_build_object(`+strings.Join(parts, ",")+`)`, who.Org).Scan(&out)
	} else {
		unit, _ := strconv.ParseInt(q.Get("unit"), 10, 64)
		if !who.Manages(unit) {
			app.Fail(w, 404, "not found")
			return
		}
		from, e1 := time.Parse(time.DateOnly, q.Get("from"))
		to, e2 := time.Parse(time.DateOnly, q.Get("to"))
		if e1 != nil || e2 != nil || to.Before(from) || to.Sub(from) > 366*24*time.Hour {
			app.Fail(w, 422, "choose a date range of up to one year")
			return
		}
		err = db.QueryRowContext(r.Context(), reportSQL, unit, q.Get("from"), q.Get("to")).Scan(&out)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, json.RawMessage(out))
}
