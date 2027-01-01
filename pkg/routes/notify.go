package routes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

// Notices are worked out from live records, so they can never disagree with the books.
// $1 = businesses the caller manages, $2 = caller's staff id, $3 = owner, $4 = organisation.
const notifySQL = `WITH mine AS (SELECT u.id,u.variance_limit,s.name||' '||initcap(u.kind) label FROM units u JOIN stations s ON s.id=u.station_id
   WHERE s.org_id=$4 AND u.id=ANY(string_to_array($1,',')::int[])),
rs AS (SELECT 'FM999,999,999,990' f),
n AS (
 SELECT 'pend:'||q.id k,'Shift waiting for approval' title,p.name detail,q.created_at at,m.id unit,m.label,'Approvals' page
   FROM pending q JOIN mine m ON m.id=q.unit_id JOIN parties p ON p.id=q.staff_id WHERE q.status='pending'
 UNION ALL SELECT 'var:'||s.id,'Cash variance above limit',p.name||': '||CASE WHEN s.counted<s.expected THEN 'short' ELSE 'excess' END||' Rs. '||to_char(abs(s.counted-s.expected)/100.0,rs.f),s.created_at,m.id,m.label,'History'
   FROM rs,shifts s JOIN mine m ON m.id=s.unit_id JOIN parties p ON p.id=s.staff_id WHERE s.reversed_at IS NULL AND abs(s.counted-s.expected)>m.variance_limit AND s.created_at>now()-interval '7 days'
 UNION ALL SELECT 'stock:'||i.id||':'||(now() AT TIME ZONE 'Asia/Karachi')::date,'Low stock',i.name,now(),m.id,m.label,'Stock'
   FROM items i JOIN mine m ON m.id=i.unit_id WHERE i.reorder>0 AND i.stock<=i.reorder
 UNION ALL SELECT 'due:'||p.id||':'||b.total,'Udhaar above limit',p.name||' owes Rs. '||to_char(b.total/100.0,rs.f),now(),m.id,m.label,'Customers'
   FROM rs,parties p JOIN mine m ON m.id=p.unit_id, LATERAL (SELECT coalesce(sum(amount),0) total FROM ledger WHERE party_id=p.id) b WHERE p.type='customer' AND p.credit_limit>0 AND b.total>p.credit_limit
 UNION ALL SELECT 'dec:'||q.id||':'||q.status,'Your shift was '||q.status,q.note,q.decided_at,q.unit_id,'','My record'
   FROM pending q WHERE q.staff_id=$2 AND q.status<>'pending' AND q.decided_at>now()-interval '14 days'
 UNION ALL SELECT 'pay:'||x.id,initcap(x.kind)||' recorded for you','Rs. '||to_char(x.amount/100.0,rs.f),x.created_at,x.unit_id,'','My record'
   FROM rs,payroll x WHERE x.staff_id=$2 AND x.reversed_at IS NULL AND x.created_at>now()-interval '14 days'
 UNION ALL SELECT 'loan:'||l.id,'Loan entry on your account',initcap(l.kind)||' Rs. '||to_char(abs(l.amount)/100.0,rs.f),l.created_at,l.unit_id,'','My record'
   FROM rs,staff_loans l WHERE l.staff_id=$2 AND l.created_at>now()-interval '14 days'
 UNION ALL SELECT 'sub:'||o.expires_at::date,CASE WHEN o.expires_at<now() THEN 'Subscription expired' ELSE 'Subscription ends soon' END,to_char(o.expires_at AT TIME ZONE 'Asia/Karachi','DD/MM/YYYY'),now(),0,'','Subscription'
   FROM orgs o WHERE $3::boolean AND o.id=$4 AND o.expires_at<now()+interval '7 days'
 UNION ALL SELECT 'rate:'||h.id,i.name||' rate '||CASE WHEN h.new_price>h.old_price THEN 'up' ELSE 'down' END,
   'Rs. '||to_char(h.old_price/100.0,'FM999,990.00')||' to Rs. '||to_char(h.new_price/100.0,'FM999,990.00')||' on '||to_char(h.created_at AT TIME ZONE 'Asia/Karachi','DD/MM/YYYY'),h.created_at,h.unit_id,u.label,
   CASE WHEN $2=0 THEN 'Stock' ELSE 'Shift Wizard' END
   FROM rate_history h JOIN items i ON i.id=h.item_id
   JOIN (SELECT id,label FROM mine UNION SELECT unit_id,'' FROM parties WHERE id=$2 AND unit_id NOT IN (SELECT id FROM mine)) u ON u.id=h.unit_id
   WHERE h.old_price<>h.new_price AND h.created_at>now()-interval '7 days'
)
SELECT coalesce(json_agg(t),'[]') FROM (SELECT * FROM n ORDER BY at DESC LIMIT 50) t`

// Notify returns only the caller's own notices.
func Notify(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodGet)
	if !ok {
		return
	}
	var ids []string
	for id := range who.Units {
		if who.Manages(id) {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
	}
	var out []byte
	if err := db.QueryRowContext(r.Context(), notifySQL, strings.Join(ids, ","), who.Staff, who.Owner, who.Org).Scan(&out); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, json.RawMessage(out))
}
