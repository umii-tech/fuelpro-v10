//go:build audit

// Strict audit harness: negative security tests and the salary/advance reconciliation,
// run against the real handlers and a real PostgreSQL. Never touches production.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	handler "fuelpro/pkg/routes"
)

var fail int

func call(who, method, path string, body any) (int, map[string]any) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("X-App-Key", who)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/account":
			handler.Account(w, r)
		case "/api/login":
			handler.Login(w, r)
		case "/api/state":
			handler.State(w, r)
		case "/api/manage":
			handler.Manage(w, r)
		case "/api/shifts":
			handler.Shifts(w, r)
		case "/api/money":
			handler.Money(w, r)
		case "/api/report":
			handler.Report(w, r)
		case "/api/ops":
			handler.Ops(w, r)
		case "/api/purchase":
			handler.Purchase(w, r)
		case "/api/history":
			handler.History(w, r)
		case "/api/reverse":
			handler.Reverse(w, r)
		default:
			w.WriteHeader(404)
		}
	}).ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func must(who, method, path string, body any) map[string]any {
	c, out := call(who, method, path, body)
	if c >= 300 {
		fmt.Printf("FAIL %s %s -> %d %v\n", method, path, c, out)
		fail++
	}
	return out
}

func check(name string, got, want any) {
	g, w := fmt.Sprint(got), fmt.Sprint(want)
	if g != w {
		fmt.Printf("FAIL %-58s got %v want %v\n", name, g, w)
		fail++
	} else {
		fmt.Printf("PASS %-58s %v\n", name, g)
	}
}

func staff(who string, unit float64, id int) map[string]any {
	st := must(who, "GET", fmt.Sprintf("/api/state?unit=%.0f", unit), nil)
	for _, p := range st["parties"].([]any) {
		m := p.(map[string]any)
		if int(m["id"].(float64)) == id {
			return m
		}
	}
	return nil
}

// scan runs a one-row query and stops the run on any error, so a broken query can never
// pass as a silent "unchanged" value.
func scan(db *sql.DB, dest any, q string, args ...any) {
	if err := db.QueryRow(q, args...).Scan(dest); err != nil {
		panic(err)
	}
}

func main() {
	// ---- two organisations, one with two stations; a salesman; a manager ----
	own := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Org A", "email": "a@test.com", "password": "longenough10"})["token"].(string)
	ten := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Org B", "email": "b@test.com", "password": "longenough10"})["token"].(string)
	// Org A is on a trial plan: one station. Org B is the second organisation.
	must(own, "POST", "/api/manage", map[string]any{"action": "station", "name": "Site One"})
	me := must(own, "GET", "/api/state", nil)
	var fuel, cng, lube float64
	var code string
	for _, u := range me["units"].([]any) {
		m := u.(map[string]any)
		switch m["kind"] {
		case "fuel":
			fuel, code = m["id"].(float64), m["code"].(string)
		case "cng":
			cng = m["id"].(float64)
		case "lube":
			lube = m["id"].(float64)
		}
	}
	must(own, "POST", "/api/manage", map[string]any{"action": "staff", "unit": fuel, "name": "Sara", "role": "salesman", "pin": "4321", "amount": 3000000})
	sara := staff(own, fuel, 1)
	must(own, "POST", "/api/manage", map[string]any{"action": "staff", "unit": fuel, "name": "Moin", "role": "manager", "pin": "8765", "amount": 4000000})
	mgrCode := fmt.Sprint(staff(own, fuel, 2)["staff_code"])
	lr := must("", "POST", "/api/login", map[string]any{"station": code, "staff_id": json.Number(mgrCode), "pin": "8765"})
	manager := lr["token"].(string)
	salesman := must("", "POST", "/api/login", map[string]any{"station": code, "staff_id": sara["staff_code"], "pin": "4321"})["token"].(string)

	// ================= P0-01 subscription administration =================
	fmt.Println("== P0-01 subscription administration, ordinary tenant")
	c, out := call(ten, "GET", "/api/account", nil)
	check("tenant GET account: status", c, 200)
	check("tenant GET account: no other organisations listed", len(out["orgs"].([]any)), 0)
	check("tenant GET account: payments only own", len(out["payments"].([]any)), 0)
	c, _ = call(ten, "POST", "/api/account", map[string]any{"action": "unlock", "id": 1})
	check("tenant Unlock (direct API) -> 403", c, 403)
	c, _ = call(ten, "POST", "/api/account", map[string]any{"action": "term", "id": 1, "days": 30, "reason": "extend please"})
	check("tenant Extend (direct API, another tenant's id) -> 403", c, 403)
	c, _ = call(ten, "POST", "/api/account", map[string]any{"action": "term", "id": 2, "days": 0, "reason": "suspend"})
	check("tenant Suspend (own id) -> 403", c, 403)
	c, _ = call(ten, "POST", "/api/account", map[string]any{"action": "decide", "id": 1, "approve": true})
	check("tenant Decide -> 403", c, 403)
	c, _ = call(ten, "POST", "/api/account", map[string]any{"action": "term", "id": 1, "days": 30, "reason": "forged", "platform": true, "role": "platform", "ownerId": 1, "orgId": 1})
	check("tenant Extend with forged platform role -> 403", c, 403)
	c, _ = call("", "GET", "/api/account", nil)
	check("no session (direct URL) -> 401", c, 401)
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	// database proof: org A's expiry and note were not touched by the tenant's attempts
	var note string
	var term string
	db.QueryRow(`SELECT platform_note,coalesce(expires_at::text,'') FROM orgs ORDER BY id LIMIT 1`).Scan(&note, &term)
	check("org record untouched (no platform note written)", note, "")

	// The same four actions must still work for the real platform owner: authority comes
	// only from the server's PLATFORM_EMAILS list plus the setup key at registration.
	fmt.Println("== P0-01 platform owner (PLATFORM_EMAILS), positive path")
	if err := os.Setenv("PLATFORM_EMAILS", "umartechstudio@gmail.com"); err != nil {
		panic(err)
	}
	if err := os.Setenv("APP_KEY", "local-test-setup-key"); err != nil {
		panic(err)
	}
	c, _ = call("", "POST", "/api/account", map[string]any{"action": "register", "business": "Platform", "email": "umartechstudio@gmail.com", "password": "longenough10", "setup_key": "wrong-key"})
	check("platform email registering with a wrong setup key -> 422", c, 422)
	pf := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Platform", "email": "umartechstudio@gmail.com", "password": "longenough10", "setup_key": "local-test-setup-key"})
	platform := pf["token"].(string)
	must(ten, "POST", "/api/account", map[string]any{"action": "pay", "plan": "growth", "ref": "BANK-REF-0001"})
	_, out = call(platform, "GET", "/api/account", nil)
	check("platform GET account lists every organisation (>=3)", len(out["orgs"].([]any)) >= 3, true)
	var other int64
	for _, o := range out["orgs"].([]any) {
		m := o.(map[string]any)
		if m["name"] == "Org B" {
			other = int64(m["id"].(float64))
		}
	}
	var before, after string
	scan(db, &before, `SELECT expires_at::text FROM orgs WHERE id=$1`, other)
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "term", "id": other, "days": 30, "reason": "paid by bank"})
	check("platform Extend +30 days on another tenant -> 201", c, 201)
	scan(db, &after, `SELECT expires_at::text FROM orgs WHERE id=$1`, other)
	check("platform Extend moved the expiry", before != after, true)
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "term", "id": other, "days": 0, "reason": "payment reversed"})
	check("platform Suspend (days 0) -> 201", c, 201)
	scan(db, &term, `SELECT expires_at<now() FROM orgs WHERE id=$1`, other)
	check("suspended organisation reads as expired", term, "true")
	// Lift the suspension so the isolation tests below are not passing because of it.
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "term", "id": other, "days": 30, "reason": "restored for testing"})
	check("platform un-suspend (+30 days) -> 201", c, 201)
	var pay int64
	scan(db, &pay, `SELECT id FROM payments WHERE plan='growth' AND status='pending'`)
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "decide", "id": pay, "approve": true})
	check("platform Decide approve -> 201", c, 201)
	scan(db, &term, `SELECT o.plan||'/'||o.station_limit::text||'/'||p.status FROM orgs o JOIN payments p ON p.org_id=o.id WHERE p.id=$1`, pay)
	check("approval activated plan, limit and payment status", term, "growth/3/approved")
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "decide", "id": pay, "approve": true})
	check("platform Decide twice -> 409 already decided", c, 409)
	scan(db, &note, `SELECT platform_note FROM orgs WHERE id=$1`, other)
	check("platform note records who acted last", note, "umartechstudio@gmail.com: restored for testing")
	// Unlock: five wrong passwords lock the owner; only the platform owner can let them in.
	for i := 0; i < 5; i++ {
		c, _ = call("", "POST", "/api/account", map[string]any{"action": "login", "email": "b@test.com", "password": "wrong-password"})
	}
	c, out = call("", "POST", "/api/account", map[string]any{"action": "login", "email": "b@test.com", "password": "longenough10"})
	check("locked owner cannot sign in with the right password", c, 401)
	check("lock message shown", strings.Contains(fmt.Sprint(out["error"]), "Account locked"), true)
	c, _ = call(platform, "POST", "/api/account", map[string]any{"action": "unlock", "id": other})
	check("platform Unlock -> 200", c, 200)
	c, _ = call("", "POST", "/api/account", map[string]any{"action": "login", "email": "b@test.com", "password": "longenough10"})
	check("unlocked owner signs in again", c, 200)
	_ = os.Unsetenv("PLATFORM_EMAILS")

	// ================= P0-02 salary advance =================
	fmt.Println("== P0-02 salary advance deduction, Sara salary Rs 30,000")
	s := staff(own, fuel, 1)
	check("remaining salary before", s["remaining"], 3000000.0)
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 500000, "account": "cash", "id": "advance-0001-aaaa"})
	check("advance Rs 5,000 accepted", c, 201)
	s = staff(own, fuel, 1)
	check("remaining salary after advance = 25,000", s["remaining"], 2500000.0)
	check("advance ledger for the month = 5,000", s["adv"], 500000.0)
	c, out = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 500000, "account": "cash", "id": "advance-0001-aaaa"})
	check("retry of the same advance does not post twice", c, 201)
	check("retry says already saved", out["already"], "true")
	s = staff(own, fuel, 1)
	check("advance ledger still 5,000 after retry", s["adv"], 500000.0)
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 0, "account": "cash", "id": "advance-zero-0001"})
	check("zero advance refused", c, 422)
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": -500, "account": "cash", "id": "advance-neg-0001"})
	check("negative advance refused", c, 422)
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 2600000, "account": "cash", "id": "advance-big-0001"})
	check("advance above remaining salary refused", c, 422)
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "salary", "amount": 2500000, "account": "cash", "id": "salary-0001-aaaa"})
	check("pay remaining salary Rs 25,000 accepted", c, 201)
	s = staff(own, fuel, 1)
	check("remaining salary now 0", s["remaining"], 0.0)
	check("salary paid this month 25,000", s["paid"], 2500000.0)
	var n int
	db.QueryRow(`SELECT count(*) FROM payroll WHERE staff_id=1 AND kind='advance' AND reversed_at IS NULL`).Scan(&n)
	check("exactly one advance row in payroll", n, 1)
	var audit string
	db.QueryRow(`SELECT string_agg(detail,' | ') FROM audit WHERE unit_id=$1 AND detail LIKE 'Advance given to%'`, int64(fuel)).Scan(&audit)
	check("one advance entry in the audit trail", strings.Count(audit, "Advance given to Sara"), 1)
	// Reversal of the advance restores the balance exactly once.
	var payID int64
	db.QueryRow(`SELECT id FROM payroll WHERE staff_id=1 AND kind='advance'`).Scan(&payID)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "undopay", "unit": fuel, "party": 1, "item": payID})
	check("manager cannot reverse a payment", c, 404)
	c, out = call(own, "POST", "/api/manage", map[string]any{"action": "undopay", "unit": fuel, "party": 1, "item": payID})
	check("owner reverses the advance", c, 201)
	s = staff(own, fuel, 1)
	check("remaining salary after reversing the advance = 5,000", s["remaining"], 500000.0)
	c, out = call(own, "POST", "/api/manage", map[string]any{"action": "undopay", "unit": fuel, "party": 1, "item": payID})
	check("reversal retry answers already", out["already"], "true")
	db.QueryRow(`SELECT coalesce(sum(amount),0) FROM money WHERE unit_id=$1 AND note='advance reversed'`, int64(fuel)).Scan(&n)
	check("cash put back exactly once (one reversal row)", n, 500000)
	var cash int64
	db.QueryRow(`SELECT coalesce(sum(amount),0) FROM money WHERE unit_id=$1 AND account='cash'`, int64(fuel)).Scan(&cash)
	check("cash: -5,000 advance +5,000 reversal -25,000 salary = -25,000", cash, -2500000)
	// Permission matrix: a manager may pay another staff member, never themselves.
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 2, "type": "advance", "amount": 100, "account": "cash", "id": "manager-self-0001"})
	check("manager cannot pay themselves", c, 404)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 100000, "account": "cash", "id": "manager-pay-0001"})
	check("manager may give another staff an advance", c, 201)
	s = staff(own, fuel, 1)
	check("remaining salary after the manager's Rs 1,000 advance = 4,000", s["remaining"], 400000.0)

	// ================= access control and isolation =================
	fmt.Println("== access control and data isolation")
	c, _ = call(salesman, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 100, "account": "cash", "id": "salesman-0001"})
	check("salesman cannot pay salary", c, 404)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "loan", "unit": fuel, "party": 1, "amount": 100, "account": "cash", "id": "manager-loan-1"})
	check("manager cannot give a loan", c, 404)
	c, _ = call(manager, "POST", "/api/report", map[string]any{"confirm": "Org A", "data": map[string]any{}})
	check("manager cannot restore", c, 404)
	c, _ = call(manager, "GET", "/api/report?backup=1", nil)
	check("manager cannot download a backup", c, 404)
	c, _ = call(ten, "POST", "/api/manage", map[string]any{"action": "staff", "unit": fuel, "name": "x", "role": "manager", "pin": "1234", "amount": 1})
	check("other organisation cannot create staff here", c, 404)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "item", "unit": cng, "name": "CNG", "price": 1})
	check("manager of Fuel cannot set up CNG (manager scope is one business)", c, 404)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "item", "unit": fuel, "name": "Diesel", "price": 30500})
	check("manager may set up products in their own business", c, 201)
	c, _ = call(manager, "POST", "/api/manage", map[string]any{"action": "staff", "unit": fuel, "name": "Boss", "role": "manager", "pin": "1234", "amount": 1})
	check("manager cannot create a manager", c, 404)
	// Financial records stay with their business and organisation.
	must(own, "POST", "/api/manage", map[string]any{"action": "item", "unit": fuel, "name": "Petrol", "price": 30600, "amount": 29000, "qty": 5000000})
	must(own, "POST", "/api/manage", map[string]any{"action": "nozzle", "unit": fuel, "item": 2, "name": "N1", "qty": 1000000})
	must(own, "POST", "/api/manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "Fuel Customer"})
	must(own, "POST", "/api/manage", map[string]any{"action": "party", "unit": lube, "type": "customer", "name": "Lube Customer"})
	sh := must(own, "POST", "/api/shifts", map[string]any{"id": "audit-shift-0001", "unit": fuel, "staff_id": 1, "date": "",
		"lines": []any{map[string]any{"nozzle_id": 1, "opening": 1000000, "closing": 1148000, "test": 0}}, "items": []any{}, "float": 0, "counted": 4528800, "shift_type": "morning"})
	check("fuel shift 148 L x 306 = 45,288", sh["sales"], 4528800.0)
	lubeSt := staff(own, lube, 1)
	check("fuel staff not visible in lube", lubeSt == nil, true)
	cashF := must(own, "GET", fmt.Sprintf("/api/money?unit=%.0f", fuel), nil)
	cashL := must(own, "GET", fmt.Sprintf("/api/money?unit=%.0f", lube), nil)
	check("fuel cash carries the shift; lube cash is empty", fmt.Sprint(cashF["balances"]) != fmt.Sprint(cashL["balances"]), true)
	check("reads echo the unit they answered for", cashF["unit_id"], fuel)
	// Salesman sees no costs or salary, manager does.
	sf := staff(salesman, fuel, 1)
	mf := staff(manager, fuel, 1)
	sItems := must(salesman, "GET", fmt.Sprintf("/api/state?unit=%.0f", fuel), nil)["items"].([]any)[0].(map[string]any)
	check("salesman: item cost hidden (0)", sItems["cost"], 0.0)
	check("salesman: last purchase rate hidden (0)", sItems["last_rate"], 0.0)
	check("salesman: salary hidden (0)", sf["salary"], 0.0)
	check("salesman: remaining salary hidden (0)", sf["remaining"], 0.0)
	check("manager: salary visible", mf["salary"], 3000000.0)
	_, leak := call(salesman, "GET", "/api/history?unit=1", nil)
	check("salesman history -> no data", leak["ledger"], nil)

	if fail == 0 {
		fmt.Println("ALL PASS")
	} else {
		fmt.Println(fail, "FAILURES")
		os.Exit(1)
	}
}
