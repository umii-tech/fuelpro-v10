//go:build completion

// v47.9 cash short, late udhaar, staff receivable, handover, backup. Local database only.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	handler "fuelpro/api"

	_ "github.com/lib/pq"
)

type M = map[string]any

var db *sql.DB
var zeros = regexp.MustCompile(`\.0+\b`)
var passed, failed int

func call(who, method, path string, body any) (int, M, []byte) {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("X-App-Key", who)
	rec := httptest.NewRecorder()
	handler.Handler(rec, req)
	var out M
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.Bytes()
}
func post(who, route string, body M) (int, M) {
	c, o, _ := call(who, "POST", "/api/"+route, body)
	return c, o
}
func must(who, route string, body M) M {
	c, o := post(who, route, body)
	if c >= 300 {
		check(fmt.Sprintf("setup %s %v -> %d %v", route, body, c, o), false, true)
	}
	return o
}
func check(name string, got, want any) {
	if fmt.Sprint(got) == fmt.Sprint(want) {
		passed++
		fmt.Printf("PASS %-78s %v\n", name, got)
	} else {
		failed++
		fmt.Printf("FAIL %-78s got %v want %v\n", name, got, want)
	}
}
func one(q string, a ...any) string {
	var s string
	if err := db.QueryRow("SELECT coalesce(("+q+")::text,'null')", a...).Scan(&s); err != nil {
		return err.Error()
	}
	return zeros.ReplaceAllString(s, "")
}
func id(q string, a ...any) int {
	var n int
	db.QueryRow(q, a...).Scan(&n)
	return n
}
func race(n int, f func(i int) int) (ok int) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if c := f(i); c < 300 {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	return
}
func register(name, email string) string {
	return must("", "account", M{"action": "register", "business": name, "email": email, "password": "longenough10"})["token"].(string)
}

const reading0 = 1000000

var reading = reading0

// shift sells litres at Rs 200 and counts the given rupees.
func shift(who, key string, staff, litres, counted int, extra M) (int, M) {
	b := M{"id": key, "unit": 1, "staff_id": staff, "date": "", "items": []M{}, "shift_type": "morning", "counted": counted * 100,
		"lines": []M{{"nozzle_id": 1, "opening": reading, "closing": reading + litres*1000, "test": 0}}}
	for k, v := range extra {
		b[k] = v
	}
	c, o := post(who, "shifts", b)
	if c < 300 {
		reading += litres * 1000
	}
	return c, o
}
func short(key string) string {
	return one(`SELECT coalesce(sum(amount),0)/100 FROM expenses WHERE ref=$1 AND category='cash short/excess'`, key)
}
func balance() string {
	return one(`SELECT coalesce(sum(l.amount),0)/100 FROM ledger l JOIN parties p ON p.id=l.party_id WHERE p.name='Customer' AND p.unit_id=1`)
}
func money() string { return one(`SELECT coalesce(sum(amount),0)/100 FROM money WHERE unit_id=1`) }
func shiftRow(k string) string {
	return one(`SELECT sales||'/'||expected||'/'||counted||'/'||created_at||'/'||input::text FROM shifts WHERE id=$1`, k)
}

// fingerprint is everything that must survive a restore, without any renumbered id.
func fingerprint(org int) string {
	scope := fmt.Sprintf(`IN (SELECT u.id FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=%d)`, org)
	q := []string{
		`SELECT string_agg(concat_ws('|',l.amount,l.status,l.reason,l.decision_note,l.decided_by LIKE '%@%',l.created_at,p.name,s.created_at,s.sales,s.counted,st.name),';' ORDER BY l.client_id) FROM late_udhaar l JOIN parties p ON p.id=l.customer_id AND p.unit_id=l.unit_id JOIN shifts s ON s.id=l.shift_id AND s.unit_id=l.unit_id JOIN parties st ON st.id=s.staff_id WHERE l.unit_id `,
		`SELECT string_agg(concat_ws('|',a.client_id,a.kind,a.amount,a.ref,a.account,a.note,a.created_at,p.name,s.created_at),';' ORDER BY a.client_id) FROM staff_receivables a JOIN parties p ON p.id=a.staff_id AND p.unit_id=a.unit_id JOIN shifts s ON s.id=a.shift_id AND s.unit_id=a.unit_id WHERE a.unit_id `,
		`SELECT string_agg(concat_ws('|',p.name,x.total),';' ORDER BY p.name) FROM (SELECT party_id,sum(amount) total FROM ledger GROUP BY 1) x JOIN parties p ON p.id=x.party_id WHERE p.unit_id `,
		`SELECT string_agg(concat_ws('|',s.created_at,x.total),';' ORDER BY s.created_at,x.total) FROM (SELECT ref,sum(amount) total FROM expenses WHERE category='cash short/excess' GROUP BY 1) x JOIN shifts s ON s.id=x.ref WHERE s.unit_id `,
		`SELECT string_agg(concat_ws('|',account,n,total),';' ORDER BY account) FROM (SELECT account,count(*) n,sum(amount) total FROM money WHERE unit_id `,
		`SELECT string_agg(concat_ws('|',a.actor LIKE '%@%',a.detail,a.data->>'decision',a.data->>'amount',a.data->>'short_before',a.data->>'short_after',a.data->>'balance_before',a.data->>'balance_after',p.name,c.name,s.created_at,l.status,r.kind),';' ORDER BY a.created_at,a.detail) FROM audit a
		  LEFT JOIN parties p ON p.id=(a.data->>'salesman_id')::int LEFT JOIN parties c ON c.id=(a.data->>'customer_id')::int LEFT JOIN shifts s ON s.id=a.data->>'shift_id'
		  LEFT JOIN late_udhaar l ON l.id=(a.data->>'late_udhaar_id')::bigint AND l.unit_id=a.unit_id LEFT JOIN staff_receivables r ON r.id=(a.data->>'receivable_id')::bigint AND r.unit_id=a.unit_id WHERE a.data IS NOT NULL AND a.unit_id `,
		`SELECT string_agg(concat_ws('|',m.amount,m.received_amount,m.status,move_outstanding(m),f.name,t.name),';' ORDER BY m.client_id) FROM cash_moves m JOIN parties f ON f.id=m.from_staff JOIN parties t ON t.id=m.to_staff WHERE m.unit_id `,
	}
	out := ""
	for i, s := range q {
		s += scope
		if i == 4 {
			s += " GROUP BY 1) x"
		}
		out += one(s) + "\n"
	}
	return out
}

func main() {
	db, _ = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	own := register("Test", "owner@test.com")
	must(own, "manage", M{"action": "station", "name": "TEST Station"})
	must(own, "manage", M{"action": "item", "unit": 1, "name": "Petrol", "price": 20000, "amount": 19000, "qty": 100000000})
	must(own, "manage", M{"action": "nozzle", "unit": 1, "item": 1, "name": "N1", "qty": reading0})
	code := one(`SELECT code FROM stations WHERE id=1`)
	login := func(name string) (int, string) {
		must(own, "manage", M{"action": "staff", "unit": 1, "name": name, "role": "salesman", "pin": "1234", "amount": 3000000})
		staff := id(`SELECT id FROM parties WHERE name=$1`, name)
		var sc int
		fmt.Sscan(one(`SELECT staff_code FROM parties WHERE id=$1`, staff), &sc)
		return staff, must("", "login", M{"station": code, "staff_id": sc, "pin": "1234"})["token"].(string)
	}
	s1, t1 := login("Night")
	s2, t2 := login("Morning")
	must(own, "manage", M{"action": "party", "unit": 1, "type": "customer", "name": "Customer", "phone": ""})
	cust := id(`SELECT id FROM parties WHERE name='Customer'`)
	late := func(who, key, sh string, rupees int) (int, M) {
		return post(who, "late", M{"unit": 1, "action": "request", "client_id": key, "shift_id": sh, "customer_id": cust, "amount": rupees * 100, "reason": "forgot udhaar"})
	}
	lid := func(key string) int { return id(`SELECT id FROM late_udhaar WHERE client_id=$1`, key) }
	decide := func(who, action, key, reason string) int {
		c, _ := post(who, "late", M{"unit": 1, "action": action, "id": lid(key), "reason": reason})
		return c
	}
	rec := func(who string, body M) int { body["unit"] = 1; c, _ := post(who, "receivable", body); return c }

	fmt.Println("== A. full late udhaar, shift 3 days old")
	day1 := time.Now().In(time.FixedZone("PKT", 5*3600)).AddDate(0, 0, -3).Format(time.DateOnly)
	c, _ := shift(own, "shift-A-00001", s1, 100, 15000, M{"date": day1, "reason": "day one entry"})
	check("shift posted", c, 201)
	before, cash, sales := shiftRow("shift-A-00001"), money(), one(`SELECT sum(sales) FROM shifts`)
	check("original short", short("shift-A-00001"), 5000)
	c, _ = late(t1, "late-A-0001", "shift-A-00001", 5000)
	check("salesman submits late udhaar on day 4", c, 200)
	check("nothing moves while pending", balance()+"/"+short("shift-A-00001"), "0/5000")
	check("salesman cannot approve", decide(t1, "approve", "late-A-0001", "self"), 403)
	check("approval without a reason refused", decide(own, "approve", "late-A-0001", ""), 422)
	check("owner approves", decide(own, "approve", "late-A-0001", "receipt seen"), 200)
	check("customer balance", balance(), 5000)
	check("remaining short", short("shift-A-00001"), 0)
	check("original shift unchanged", shiftRow("shift-A-00001") == before, true)
	check("no new revenue", one(`SELECT sum(sales) FROM shifts`), sales)
	check("no new station cash", money(), cash)
	check("original date differs from recorded date", one(`SELECT (s.created_at AT TIME ZONE 'Asia/Karachi')::date::text=$1 AND l.created_at::date>s.created_at::date FROM late_udhaar l JOIN shifts s ON s.id=l.shift_id`, day1), "true")
	check("audit has every required field", one(`SELECT count(*) FROM audit WHERE data ?& array['late_udhaar_id','unit_id','customer_id','salesman_id','shift_id','transaction_at','recorded_at','amount','short_before','short_after','balance_before','balance_after','approver_owner_id','decision','reason'] AND created_at IS NOT NULL`), 1)
	check("audit figures short 5000>0, balance 0>5000", one(`SELECT concat_ws('/',data->>'short_before',data->>'short_after',data->>'balance_before',data->>'balance_after') FROM audit WHERE data IS NOT NULL`), "500000/0/0/500000")
	_, err := db.Exec(`UPDATE audit SET detail='x' WHERE data IS NOT NULL`)
	check("decision audit cannot be overwritten", err != nil, true)
	check("second approval refused", decide(own, "approve", "late-A-0001", "again"), 409)
	check("one audit row after the repeat", one(`SELECT count(*) FROM audit WHERE data IS NOT NULL`), 1)

	fmt.Println("== B. partial, and two adjustments")
	shift(own, "shift-B-00001", s1, 100, 15000, nil)
	late(own, "late-B-0001", "shift-B-00001", 3000)
	check("approve 3000", decide(own, "approve", "late-B-0001", "partial"), 200)
	check("balance and remaining", balance()+"/"+short("shift-B-00001"), "8000/2000")
	late(own, "late-B-0002", "shift-B-00001", 2500)
	check("more than the remaining refused", decide(own, "approve", "late-B-0002", "too much"), 409)
	late(own, "late-B-0003", "shift-B-00001", 500)
	check("second adjustment of 500", decide(own, "approve", "late-B-0003", "second"), 200)
	check("balance and remaining after two", balance()+"/"+short("shift-B-00001"), "8500/1500")

	fmt.Println("== C. rejected")
	shift(own, "shift-C-00001", s1, 100, 15000, nil)
	late(own, "late-C-0001", "shift-C-00001", 5000)
	check("reject without reason refused", decide(own, "reject", "late-C-0001", ""), 422)
	check("reject", decide(own, "reject", "late-C-0001", "no proof"), 200)
	check("balance and short unchanged", balance()+"/"+short("shift-C-00001"), "8500/5000")
	check("reason recorded and audited", one(`SELECT l.decision_note||'/'||(a.data->>'decision') FROM late_udhaar l JOIN audit a ON (a.data->>'late_udhaar_id')::int=l.id WHERE l.client_id='late-C-0001'`), "no proof/rejected")

	fmt.Println("== D. staff receivable")
	cash, loans := money(), one(`SELECT count(*) FROM staff_loans`)
	check("salesman explains", rec(t1, M{"action": "explain", "client_id": "exp-D-00001", "shift_id": "shift-C-00001", "reason": "I do not know"}), 200)
	check("owner rejects the explanation", rec(own, M{"action": "reject_explanation", "client_id": "rej-D-00001", "shift_id": "shift-C-00001", "reason": "not accepted"}), 200)
	check("case stays open", short("shift-C-00001"), 5000)
	assign := M{"action": "assign", "client_id": "asg-D-00001", "shift_id": "shift-C-00001", "amount": 500000, "reason": "investigated"}
	check("salesman cannot assign", rec(t1, assign), 403)
	check("owner assigns 5000", rec(own, assign), 200)
	check("same request again", rec(own, assign), 200)
	check("one assignment", one(`SELECT count(*)||'/'||sum(amount)/100 FROM staff_receivables WHERE kind='assign'`), "1/5000")
	check("remaining unassigned short", short("shift-C-00001"), 0)
	check("cash out is zero", money(), cash)
	check("no loan created", one(`SELECT count(*) FROM staff_loans`), loans)
	c, _ = post(own, "reverse", M{"unit": 1, "id": "shift-C-00001", "reason": "test"})
	check("shift reversal blocked while assigned", c, 409)
	recover := M{"action": "recover", "client_id": "rcv-D-00001", "ref": "asg-D-00001", "amount": 200000, "account": "cash", "reason": "paid part"}
	check("recover 2000", rec(own, recover), 200)
	check("same recovery again", rec(own, recover), 200)
	check("cash in once", one(`SELECT sum(amount)/100 FROM money WHERE note='cash short recovery'`), 2000)
	check("recovery above owed refused", rec(own, M{"action": "recover", "client_id": "rcv-D-00002", "ref": "asg-D-00001", "amount": 300001, "account": "cash", "reason": "too much"}), 409)
	check("assignment reversal needs recoveries reversed", rec(own, M{"action": "reverse", "client_id": "rev-D-00001", "ref": "asg-D-00001", "reason": "undo"}), 409)
	check("reverse the recovery", rec(own, M{"action": "reverse", "client_id": "rev-D-00002", "ref": "rcv-D-00001", "reason": "wrong entry"}), 200)
	check("cash back to before", money(), cash)
	check("reverse the assignment", rec(own, M{"action": "reverse", "client_id": "rev-D-00003", "ref": "asg-D-00001", "reason": "undo"}), 200)
	check("short is open again", short("shift-C-00001"), 5000)
	check("reverse twice refused", rec(own, M{"action": "reverse", "client_id": "rev-D-00004", "ref": "asg-D-00001", "reason": "undo"}), 409)
	check("assign again", rec(own, M{"action": "assign", "client_id": "asg-D-00002", "shift_id": "shift-C-00001", "amount": 500000, "reason": "final"}), 200)
	check("recover 1000", rec(own, M{"action": "recover", "client_id": "rcv-D-00003", "ref": "asg-D-00002", "amount": 100000, "account": "safe", "reason": "instalment"}), 200)
	_, err = db.Exec(`DELETE FROM staff_receivables`)
	check("receivable history cannot be deleted", err != nil, true)

	fmt.Println("== E. handover 80,000 / 75,000")
	cash = money()
	c, _ = shift(own, "shift-E-00001", s1, 500, 20000, M{"moves": []M{{"client_id": "move-E-0001", "type": "handover", "amount": 8000000, "to_staff": s2}}})
	check("outgoing shift posted", c, 201)
	move := id(`SELECT id FROM cash_moves`)
	_, o, _ := call(t2, "GET", "/api/state?unit=1", nil)
	check("incoming salesman sees the transfer", len(o["handovers"].([]any)), 1)
	check("and colleague names to send to", len(o["colleagues"].([]any)), 2)
	c, _ = shift(own, "shift-E-00000", s2, 0, 0, nil)
	check("incoming shift without counting refused", c, 422)
	c, _ = shift(own, "shift-E-00002", s2, 0, 75000, M{"receipts": []M{{"move_id": move, "received": 7500000}}})
	check("incoming shift posted", c, 201)
	check("claimed/received/disputed/status", one(`SELECT concat_ws('/',amount/100,received_amount/100,move_outstanding(cash_moves)/100,status) FROM cash_moves`), "80000/75000/5000/disputed")
	tag := fmt.Sprintf("%%#%d %%", move)
	check("same transfer id in both salesman audits", one(`SELECT count(DISTINCT staff_id) FROM audit WHERE detail LIKE $1`, tag), 2)
	check("station money rose by sales only (100,000), not twice", one(`SELECT (coalesce(sum(amount),0)-$1::numeric*100)/100 FROM money WHERE unit_id=1`, cash), 100000)
	check("disputed stays in transit", one(`SELECT sum(amount)/100 FROM money WHERE account='transit'`), 5000)
	res := M{"unit": 1, "move_id": move, "client_id": "res-E-00001", "outcome": "received_later", "amount": 200000, "reason": "found in drawer"}
	c, _ = post(t1, "handover", res)
	check("salesman cannot resolve", c, 403)
	c, _ = post(own, "handover", res)
	check("owner resolves 2000", c, 200)
	post(own, "handover", res)
	check("still disputed 3000, decided once", one(`SELECT move_outstanding(cash_moves)/100||'/'||(SELECT count(*) FROM handover_resolutions) FROM cash_moves`), "3000/1")
	check("owner decision in both audits", one(`SELECT count(DISTINCT staff_id) FROM audit WHERE detail LIKE '%difference%'`), 2)

	fmt.Println("== F. duplicate and concurrent")
	shift(own, "shift-F-00001", s1, 100, 15000, nil)
	check("10 identical late requests succeed", race(10, func(int) int { c, _ := late(own, "late-F-0001", "shift-F-00001", 5000); return c }), 10)
	check("but make one row", one(`SELECT count(*) FROM late_udhaar WHERE client_id='late-F-0001'`), 1)
	bal := balance()
	check("10 simultaneous approvals: one wins", race(10, func(int) int { return decide(own, "approve", "late-F-0001", "ok go") }), 1)
	check("one ledger and one audit effect", one(`SELECT (SELECT sum(amount)/100 FROM ledger)-$1::numeric||'/'||(SELECT count(*) FROM audit WHERE data->>'late_udhaar_id'=$2)`, bal, fmt.Sprint(lid("late-F-0001"))), "5000/1")
	shift(own, "shift-F-00002", s1, 100, 15000, nil)
	late(own, "late-F-0002", "shift-F-00002", 5000)
	check("approval against 9 assignments: one wins", race(10, func(i int) int {
		if i == 0 {
			return decide(own, "approve", "late-F-0002", "ok go")
		}
		return rec(own, M{"action": "assign", "client_id": fmt.Sprintf("asg-F-%05d", i), "shift_id": "shift-F-00002", "amount": 500000, "reason": "race"})
	}), 1)
	check("short never below zero", short("shift-F-00002"), 0)
	check("10 different full recoveries: one wins", race(10, func(i int) int {
		return rec(own, M{"action": "recover", "client_id": fmt.Sprintf("rcv-F-%05d", i), "ref": "asg-D-00002", "amount": 400000, "account": "cash", "reason": "race"})
	}), 1)
	n := one(`SELECT count(*) FROM shifts`)
	post(own, "shifts", M{"id": "shift-F-00001", "unit": 1, "staff_id": s1, "date": "", "items": []M{}, "counted": 0, "lines": []M{{"nozzle_id": 1, "opening": reading - 100000, "closing": reading, "test": 0}}})
	check("a repeated shift id posts nothing", one(`SELECT count(*) FROM shifts`), n)

	fmt.Println("== Credit limit")
	must(own, "money", M{"unit": 1, "id": "limit-0001", "action": "limit", "party": cust, "amount": 100})
	c, _ = shift(own, "shift-L-00001", s1, 100, 0, M{"credits": []M{{"party_id": cust, "amount": 2000000}}})
	check("shift udhaar over the limit refused", c, 422)
	shift(own, "shift-L-00002", s1, 100, 15000, nil)
	late(own, "late-L-0001", "shift-L-00002", 5000)
	check("late udhaar over the limit refused", decide(own, "approve", "late-L-0001", "limit"), 409)
	c, _ = post(own, "money", M{"unit": 1, "id": "open-0001", "action": "open_party", "party": cust, "amount": 100000})
	check("KNOWN: owner-only opening balance is not held to the limit", c, 201)
	must(own, "money", M{"unit": 1, "id": "limit-0002", "action": "limit", "party": cust, "amount": 0})

	fmt.Println("== G. isolation")
	other := register("Other", "other@test.com")
	must(other, "manage", M{"action": "station", "name": "Other Station"})
	for _, a := range []string{"list", "explain", "assign", "recover", "reverse"} {
		c = rec(other, M{"action": a, "client_id": "iso-" + a + "-0001", "shift_id": "shift-C-00001", "ref": "asg-D-00002", "amount": 100, "account": "cash", "reason": "intrude"})
		check("other business: receivable "+a, c, 403)
	}
	for _, a := range []string{"list", "request", "approve", "reject"} {
		c, _ = post(other, "late", M{"unit": 1, "action": a, "id": 1, "client_id": "iso-late-001", "reason": "intrude", "amount": 1, "shift_id": "shift-C-00001", "customer_id": cust})
		check("other business: late "+a, c, 403)
	}
	c, _ = post(other, "handover", M{"unit": 1, "move_id": move, "client_id": "iso-hand-001", "outcome": "received_later", "amount": 100, "reason": "intrude"})
	check("other business: handover", c, 403)
	c, _, _ = call(other, "GET", "/api/state?unit=1", nil)
	check("other business: state", c, 404)
	c, _ = post(other, "advance", M{"unit": 1, "action": "list"})
	check("other business: advance", c, 403)
	own2 := id(`SELECT u.id FROM units u JOIN stations s ON s.id=u.station_id WHERE s.name='Other Station' AND u.kind='fuel'`)
	c, _ = post(other, "receivable", M{"unit": own2, "action": "recover", "client_id": "iso-cross-001", "ref": "asg-D-00002", "amount": 100, "account": "cash", "reason": "intrude"})
	check("own unit, another business's receivable id", c, 409)
	c, _ = late(t2, "late-G-0001", "shift-C-00001", 100)
	check("salesman cannot claim on another salesman's shift", c, 409)
	check("salesman cannot explain another's shift", rec(t2, M{"action": "explain", "client_id": "exp-G-00001", "shift_id": "shift-C-00001", "reason": "not mine"}), 404)
	_, _, raw := call(t2, "POST", "/api/receivable", M{"unit": 1, "action": "list"})
	check("salesman sees only his own cases", strings.Contains(string(raw), "Night"), false)
	_, _, raw = call(t2, "POST", "/api/late", M{"unit": 1, "action": "list"})
	check("salesman sees only his own late udhaar", strings.Contains(string(raw), "Night"), false)

	fmt.Println("== Reports")
	today := time.Now().Format(time.DateOnly)
	_, o, _ = call(own, "GET", "/api/report?unit=1&from="+day1+"&to="+today, nil)
	rows, _ := o["shifts"].([]any)
	if len(rows) > 0 {
		r := rows[0].(M)
		check("report row A: original/late/receivable/remaining", fmt.Sprint(r["original_short"], "/", r["late_adjusted"], "/", r["receivable_adjusted"], "/", r["remaining_short"]), "500000/500000/0/0")
	}
	check("report loaded", len(rows) > 0, true)

	fmt.Println("== H. backup and restore")
	c, backup, _ := call(own, "GET", "/api/report?backup=1", nil)
	check("backup taken", c, 200)
	if p := os.Getenv("BACKUP_OUT"); p != "" {
		raw, _ := json.Marshal(backup)
		os.WriteFile(p, raw, 0o600)
	}
	for _, t := range []string{"late_udhaar", "staff_receivables"} {
		list, _ := backup[t].([]any)
		check("backup rows of "+t, fmt.Sprint(len(list)), one(`SELECT count(*) FROM `+t))
	}
	org := func(email string) int { return id(`SELECT org_id FROM owners WHERE email=$1`, email) }
	want := fingerprint(org("owner@test.com"))
	restore := func(who, name string, data M) int {
		c, o := post(who, "report", M{"action": "restore", "confirm": name, "data": data})
		if c >= 300 {
			fmt.Println("     restore said:", c, o["error"])
		}
		return c
	}
	third := register("Third", "third@test.com")
	check("10 simultaneous restores: one import", race(10, func(int) int { return restore(third, "Third", backup) }), 1)
	got := fingerprint(org("third@test.com"))
	check("restored records, links, balances, short, cash, audit, handover match", got == want, true)
	if got != want {
		fmt.Println("WANT\n" + want + "GOT\n" + got)
	}
	check("restoring again is refused", restore(third, "Third", backup), 422)
	check("and nothing was duplicated", fingerprint(org("third@test.com")) == want, true)
	c, _ = post(third, "receivable", M{"unit": id(`SELECT u.id FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=$1 AND u.kind='fuel'`, org("third@test.com")), "action": "list"})
	check("restored business can list its receivables", c, 200)
	delete(backup, "late_udhaar")
	delete(backup, "staff_receivables")
	for _, a := range backup["audit"].([]any) {
		delete(a.(M), "data")
	}
	check("a backup from an older build still restores", restore(register("Old", "old@test.com"), "Old", backup), 201)
	db.Exec(`ALTER TABLE staff_receivables RENAME TO hidden_receivables`)
	c, o, _ = call(own, "GET", "/api/report?backup=1", nil)
	check("missing table: backup fails and says so", c == 500 && strings.Contains(fmt.Sprint(o["error"]), "NOT created"), true)

	fmt.Printf("\n%d passed, %d failed\n", passed, failed)
	if failed > 0 {
		os.Exit(1)
	}
}
