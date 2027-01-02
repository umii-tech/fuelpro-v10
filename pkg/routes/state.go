package routes

import (
	"strings"
	"encoding/json"
	"net/http"
	"strconv"

	"fuelpro/pkg/app"
)

const today = `s.reversed_at IS NULL AND (s.created_at AT TIME ZONE 'Asia/Karachi')::date=(now() AT TIME ZONE 'Asia/Karachi')::date`

const meSQL = `SELECT json_build_object('owner',$1::boolean,'platform',$5::boolean,'pending',(SELECT coalesce(json_object_agg(unit_id,n),'{}') FROM (SELECT p.unit_id,count(*) n FROM pending p JOIN units u ON u.id=p.unit_id JOIN stations s ON s.id=u.station_id WHERE s.org_id=$6 AND p.status='pending' AND ($1 OR ($3='manager' AND u.id=$2)) GROUP BY p.unit_id) z),'expired',(SELECT expires_at<now() AND saved_expiry IS NULL FROM orgs WHERE id=$6),'suspended',(SELECT saved_expiry IS NOT NULL FROM orgs WHERE id=$6),'role',$3::text,'staff',$4::bigint,'units',(SELECT coalesce(json_agg(x),'[]') FROM
 (SELECT u.id,u.kind,u.variance_limit,u.discount_pct,u.station_id,s.name station,CASE WHEN $3<>'salesman' THEN s.code ELSE '' END code FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=$6 AND ($1 OR u.id=$2) ORDER BY s.name,u.id) x))`

const ownerSQL = `SELECT coalesce(json_agg(x),'[]') FROM (SELECT st.name station,u.kind,
 (SELECT coalesce(sum(sales),0) FROM shifts s WHERE s.unit_id=u.id AND ` + today + `)+(SELECT coalesce(sum(total-refunded),0) FROM sales s WHERE s.unit_id=u.id AND (s.created_at AT TIME ZONE 'Asia/Karachi')::date=(now() AT TIME ZONE 'Asia/Karachi')::date) sales,
 (SELECT coalesce(sum(counted-expected),0) FROM shifts s WHERE s.unit_id=u.id AND ` + today + `) variance,
 (SELECT count(*) FROM pending q WHERE q.unit_id=u.id AND q.status='pending') flagged,
 (SELECT coalesce(sum(l.amount),0) FROM ledger l JOIN parties p ON p.id=l.party_id WHERE l.unit_id=u.id AND p.type='customer') receivable,
 (SELECT coalesce(sum(l.amount),0) FROM ledger l JOIN parties p ON p.id=l.party_id WHERE l.unit_id=u.id AND p.type='supplier') payable
 FROM units u JOIN stations st ON st.id=u.station_id WHERE st.org_id=$1 ORDER BY st.name,u.id) x`

// $2 is 0 for managers and owners, or the salesman whose limited view this is.
// Every figure comes from one grouped pass per table (not one subquery per party and per day),
// so the business screen costs the same number of database round trips whatever its size.
const handoverSQL = ` 'handovers',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT m.id,p.name sender,m.amount,m.to_staff,m.created_at FROM cash_moves m JOIN parties p ON p.id=m.from_staff WHERE m.unit_id=$1 AND m.type='handover' AND m.status='pending' AND ($2=0 OR m.to_staff=$2) ORDER BY m.id) x),
`

// Every handover with what happened to it; a salesman sees only those he sent or was sent.
const transferSQL = ` 'colleagues',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT id,name FROM parties WHERE unit_id=$1 AND type='staff' AND active ORDER BY name) x),
 'transfers',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT m.id,f.name sender,t.name receiver,m.amount,m.received_amount,move_outstanding(m) outstanding,m.status,m.created_at,m.confirmed_at,
   fs.created_at from_shift_at,ts.created_at to_shift_at FROM cash_moves m JOIN parties f ON f.id=m.from_staff JOIN parties t ON t.id=m.to_staff
   LEFT JOIN shifts fs ON fs.id=m.from_shift LEFT JOIN shifts ts ON ts.id=m.to_shift
   WHERE m.unit_id=$1 AND m.type='handover' AND ($2=0 OR m.from_staff=$2 OR m.to_staff=$2) ORDER BY (m.status IN('pending','disputed')) DESC,m.id DESC LIMIT 50) x),
`

// Late udhaar and amounts moved to staff, per shift, for showing what is left of each short.
const adjustSQL = ` 'adjustments',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT s.id shift_id,
   (SELECT coalesce(sum(l.amount),0) FROM late_udhaar l WHERE l.shift_id=s.id AND l.status='approved') late,
   (SELECT coalesce(sum(CASE WHEN a.kind='assign' THEN a.amount ELSE -a.amount END),0) FROM staff_receivables a LEFT JOIN staff_receivables o ON o.unit_id=a.unit_id AND o.client_id=a.ref
     WHERE a.shift_id=s.id AND (a.kind='assign' OR (a.kind='reversal' AND o.kind='assign'))) assigned
   FROM shifts s WHERE s.unit_id=$1 AND ($2=0 OR s.staff_id=$2) ORDER BY s.created_at DESC LIMIT 100) x),
`

const unitSQL = `SELECT json_build_object('unit_id',$1::bigint,
 'pos_today',(SELECT coalesce(sum(total-refunded),0) FROM sales WHERE unit_id=$1 AND $2=0 AND (created_at AT TIME ZONE 'Asia/Karachi')::date=(now() AT TIME ZONE 'Asia/Karachi')::date),
 'daily',(SELECT coalesce(json_agg(x),'[]') FROM (WITH days AS (SELECT d::date d FROM generate_series((now() AT TIME ZONE 'Asia/Karachi')::date-interval '13 days',(now() AT TIME ZONE 'Asia/Karachi')::date,interval '1 day') d),
   sh AS (SELECT (created_at AT TIME ZONE 'Asia/Karachi')::date d,sum(sales) sales,sum(counted-expected) variance FROM shifts WHERE unit_id=$1 AND $2=0 AND reversed_at IS NULL
     AND created_at>=((now() AT TIME ZONE 'Asia/Karachi')::date-13)::timestamp AT TIME ZONE 'Asia/Karachi' GROUP BY 1),
   po AS (SELECT (created_at AT TIME ZONE 'Asia/Karachi')::date d,sum(total-refunded) sales FROM sales WHERE unit_id=$1 AND $2=0
     AND created_at>=((now() AT TIME ZONE 'Asia/Karachi')::date-13)::timestamp AT TIME ZONE 'Asia/Karachi' GROUP BY 1)
   SELECT to_char(days.d,'YYYY-MM-DD') AS day,coalesce(sh.sales,0)+coalesce(po.sales,0) sales,coalesce(sh.variance,0) variance
   FROM days LEFT JOIN sh ON sh.d=days.d LEFT JOIN po ON po.d=days.d) x),
 'accounts',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT id,type,name FROM bank_accounts WHERE unit_id=$1 AND active ORDER BY name) x),
 'items',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT id,name,price,stock,capacity,reorder,CASE WHEN $2=0 THEN cost ELSE 0 END cost,CASE WHEN $2=0 THEN last_rate ELSE 0 END last_rate FROM items WHERE unit_id=$1 ORDER BY name) x),
 'nozzles',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT n.id,n.name,n.reading,i.name product,i.price FROM nozzles n JOIN items i ON i.id=n.item_id WHERE n.unit_id=$1 ORDER BY n.id) x),
 'parties',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.id,p.type,p.name,p.phone,CASE WHEN $2=0 THEN p.email ELSE '' END email,p.role,p.active,
   CASE WHEN $2=0 THEN p.salary ELSE 0 END salary,
   CASE WHEN $2=0 THEN coalesce(l.balance,0) ELSE 0 END balance,
   CASE WHEN $2=0 THEN coalesce(pr.paid,0) ELSE 0 END paid,
   CASE WHEN $2=0 THEN coalesce(pr.adv,0) ELSE 0 END adv,
   CASE WHEN p.type='staff' AND $2=0 THEN p.salary-coalesce(pr.paid,0)-coalesce(pr.adv,0) ELSE 0 END remaining,
   CASE WHEN p.type='staff' THEN p.staff_code ELSE 0 END staff_code,
   coalesce(sl.loan,0) loan,
   coalesce(sl.loan_given,0) loan_given,
   coalesce(sl.loan_paid,0) loan_paid
   FROM parties p
   LEFT JOIN (SELECT party_id,sum(amount) balance FROM ledger WHERE party_id IN (SELECT id FROM parties WHERE unit_id=$1) GROUP BY 1) l ON l.party_id=p.id
   LEFT JOIN (SELECT staff_id,sum(amount) FILTER(WHERE kind='salary') paid,sum(amount) FILTER(WHERE kind='advance') adv FROM payroll WHERE reversed_at IS NULL AND date_trunc('month',created_at AT TIME ZONE 'Asia/Karachi')=date_trunc('month',now() AT TIME ZONE 'Asia/Karachi')
     AND staff_id IN (SELECT id FROM parties WHERE unit_id=$1) GROUP BY 1) pr ON pr.staff_id=p.id
   LEFT JOIN (SELECT staff_id,sum(CASE kind WHEN 'repayment' THEN -amount ELSE amount END) loan,sum(amount) FILTER(WHERE kind='loan') loan_given,
     sum(CASE kind WHEN 'repayment' THEN amount WHEN 'undo_repayment' THEN -amount ELSE 0 END) loan_paid FROM staff_loans WHERE staff_id IN (SELECT id FROM parties WHERE unit_id=$1) GROUP BY 1) sl ON sl.staff_id=p.id
   WHERE p.unit_id=$1 AND ($2=0 OR p.type<>'staff' OR p.id=$2) ORDER BY p.name) x),
 'shifts',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT s.id,s.shift_type,s.reversed_at IS NOT NULL reversed,s.staff_id,p.name staff,s.entered_by,s.sales,s.counted,s.counted-s.expected variance,s.created_at FROM shifts s JOIN parties p ON p.id=s.staff_id WHERE s.unit_id=$1 AND ($2=0 OR s.staff_id=$2) ORDER BY s.created_at DESC LIMIT 100) x),
 'requests',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT status,decided_by,note,created_at,decided_at FROM pending WHERE unit_id=$1 AND ($2=0 OR staff_id=$2) ORDER BY created_at DESC LIMIT 30) x),
 'audit',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT staff_id,actor,detail,created_at FROM audit WHERE unit_id=$1 AND ($2=0 OR staff_id=$2) ORDER BY id DESC LIMIT 100) x),
 'loans',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT staff_id,kind,amount,note,actor,created_at FROM staff_loans WHERE unit_id=$1 AND ($2=0 OR staff_id=$2) ORDER BY id DESC LIMIT 100) x),
 'payroll',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT pr.id,pr.staff_id,pr.kind,pr.amount,pr.loan,pr.account,pr.sub_id,pr.created_at,pr.reversed_at IS NOT NULL reversed FROM payroll pr JOIN parties p2 ON p2.id=pr.staff_id WHERE pr.unit_id=$1 AND ($2=0 OR pr.staff_id=$2) ORDER BY pr.id DESC LIMIT 100) x))`

func State(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodGet)
	if !ok {
		return
	}
	query, args := meSQL, []any{who.Owner, who.Unit, who.Role, who.Staff, app.Platform(who.Name), who.Org}
	q := r.URL.Query()
	if q.Get("view") == "owner" {
		if !who.Owner {
			app.Fail(w, 403, "owner only")
			return
		}
		query, args = ownerSQL, []any{who.Org}
	} else if s := q.Get("unit"); s != "" {
		unit, _ := strconv.ParseInt(s, 10, 64)
		if !who.Can(unit) {
			app.Fail(w, 404, "not found")
			return
		}
		self := who.Staff
		if who.Manages(unit) {
			self = 0
		}
		query, args = unitSQL, []any{unit, self}
		// Without migration 023 the business screen still opens, only without handovers.
		if app.HasCashMoves(r.Context(), db) {
			query = strings.Replace(query, " 'accounts',(", handoverSQL+transferSQL+" 'accounts',(", 1)
		}
		var ready bool
		if db.QueryRowContext(r.Context(), `SELECT to_regclass('staff_receivables') IS NOT NULL`).Scan(&ready) == nil && ready {
			query = strings.Replace(query, " 'accounts',(", adjustSQL+" 'accounts',(", 1)
		}
	}
	var out []byte
	if err := db.QueryRowContext(r.Context(), query, args...).Scan(&out); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, json.RawMessage(out))
}
