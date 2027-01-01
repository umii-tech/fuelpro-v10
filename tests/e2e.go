//go:build e2e

// End-to-end exercise of the Pump-Nigran handlers against a real PostgreSQL.
package main

import (
	"bytes"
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
		fmt.Printf("FAIL %s: got %v want %v\n", name, g, w)
		fail++
	} else {
		fmt.Printf("ok   %s = %v\n", name, g)
	}
}

func main() {
	// Owner registers, adds a station (code issued), product, nozzle, staff (random code) and customers.
	r := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Model Town", "email": "owner@test.com", "password": "longenough10"})
	own := r["token"].(string)
	st := must(own, "POST", "/api/manage", map[string]any{"action": "station", "name": "Model Town"})
	_ = st
	me := must(own, "GET", "/api/state", nil)
	units := me["units"].([]any)
	var fuel, lube float64
	var stationCode string
	for _, u := range units {
		m := u.(map[string]any)
		if m["kind"] == "fuel" {
			fuel, stationCode = m["id"].(float64), m["code"].(string)
		}
		if m["kind"] == "lube" {
			lube = m["id"].(float64)
		}
	}
	check("station code issued (6 chars)", len(stationCode), 6)
	must(own, "POST", "/api/manage", map[string]any{"action": "item", "unit": fuel, "name": "Petrol", "price": 30600, "amount": 29000, "qty": 5000000, "reorder": 1000000})
	must(own, "POST", "/api/manage", map[string]any{"action": "nozzle", "unit": fuel, "item": 1, "name": "N1", "qty": 1000000})
	sf := must(own, "POST", "/api/manage", map[string]any{"action": "staff", "unit": fuel, "name": "Ali", "role": "salesman", "pin": "1234", "amount": 5000000})
	staffCode := sf["staff_id"].(string)
	codeNum := 0
	fmt.Sscan(sf["staff_id"].(string), &codeNum)
	check("staff ID is a random 5 digit code", len(staffCode), 5)
	must(own, "POST", "/api/manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "Rashid", "phone": "0300-1234567"})
	must(own, "POST", "/api/manage", map[string]any{"action": "party", "unit": fuel, "type": "supplier", "name": "Pak Oil", "phone": ""})
	// Master data of the lube business stays apart from fuel (data mixing test).
	must(own, "POST", "/api/manage", map[string]any{"action": "item", "unit": lube, "name": "Engine Oil 4L", "price": 320000, "amount": 260000, "qty": 40000})
	must(own, "POST", "/api/manage", map[string]any{"action": "party", "unit": lube, "type": "customer", "name": "Lube Customer", "phone": ""})

	// 10/19. Staff sign in: Station Code + Staff ID + PIN.
	c, _ := call("", "POST", "/api/login", map[string]any{"station": "WRONG1", "staff_id": codeNum, "pin": "1234"})
	check("wrong station code refused", c, 401)
	c, _ = call("", "POST", "/api/login", map[string]any{"station": stationCode, "staff_id": 1, "pin": "1234"})
	check("old running number no longer signs in", c, 401)
	lr := must("", "POST", "/api/login", map[string]any{"station": strings.ToLower(stationCode), "staff_id": codeNum, "pin": "1234"})
	staff := lr["token"].(string)
	for i := 0; i < 5; i++ {
		c, _ = call("", "POST", "/api/login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "0000"})
	}
	c, out := call("", "POST", "/api/login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "1234"})
	check("locked after five wrong PINs", c, 401)
	check("lock message names the minutes", strings.Contains(fmt.Sprint(out["error"]), "minute"), true)
	must(own, "POST", "/api/manage", map[string]any{"action": "staff", "party": 1, "unit": fuel, "name": "Ali", "role": "salesman", "amount": 5000000, "active": true, "reason": "unlock"}) // edit clears the lock

	// Acceptance shift: 148 L x Rs 306 = 45,288; udhaar 23,000; counted 22,288; variance 0.
	sh := must(own, "POST", "/api/shifts", map[string]any{"id": "shift-accept-0001", "unit": fuel, "staff_id": 1, "date": "",
		"lines": []any{map[string]any{"nozzle_id": 1, "opening": 1000000, "closing": 1148000, "test": 0}}, "items": []any{},
		"float": 0, "digital": 0, "expense": 0, "counted": 2228800, "shift_type": "morning",
		"credits": []any{map[string]any{"party_id": 2, "amount": 2300000}}})
	check("acceptance sales", sh["sales"], 4.5288e+06)
	check("acceptance variance", sh["variance"], 0.0)
	// 1. A closing below the opening is refused by the server too.
	c, _ = call(own, "POST", "/api/shifts", map[string]any{"id": "shift-negative-001", "unit": fuel, "staff_id": 1, "date": "",
		"lines": []any{map[string]any{"nozzle_id": 1, "opening": 1148000, "closing": 1000000, "test": 0}}, "items": []any{}, "float": 0, "counted": 0})
	check("closing below opening refused", c, 422)

	// 3. Purchases remember costs before and after; the second delivery carries a real old cost.
	p1 := must(own, "POST", "/api/purchase", map[string]any{"id": "purchase-0001-aaaa", "unit": fuel, "supplier": 3, "item": 1, "invoice": "INV-1", "qty": 2000000, "rate": 28000, "carriage": 500000, "tip": 100000})
	check("purchase bill", p1["total"], 5.6e+07)
	must(own, "POST", "/api/purchase", map[string]any{"id": "purchase-0002-aaaa", "unit": fuel, "supplier": 3, "item": 1, "invoice": "INV-2", "qty": 2000000, "rate": 30000})
	h := must(own, "GET", "/api/history?unit="+fmt.Sprint(fuel), nil)
	pz := h["purchases"].([]any)
	first, second := pz[1].(map[string]any), pz[0].(map[string]any)
	check("first purchase: old cost is the cost before it", first["old_cost"], 29000.0)
	check("first purchase: new cost is the weighted average", first["cost"], 28708.0)
	check("second purchase: real old cost", second["old_cost"], first["cost"])
	check("second purchase: new cost is the weighted average", second["cost"], 29000.0)

	// 4/16. Advance is not an expense; salary is; a loan is a receivable repaid by installments.
	must(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 500000, "account": "cash", "id": "e2e-advance-0001"})
	c, out = call(own, "POST", "/api/manage", map[string]any{"action": "loan", "unit": fuel, "party": 1, "amount": 5000000, "account": "cash", "id": "e2e-loan-0001"})
	fmt.Println("   loan call:", c, out)
	check("owner gives loan", c, 201)
	must(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "salary", "amount": 4500000, "loan": 1000000, "account": "cash", "id": "e2e-salary-0001"})
	c, _ = call(own, "POST", "/api/manage", map[string]any{"action": "pay", "unit": fuel, "party": 1, "type": "advance", "amount": 1000, "loan": 500, "account": "cash", "id": "e2e-advance-0002"})
	check("installment only on salary", c, 422)
	st2 := must(own, "GET", "/api/state?unit="+fmt.Sprint(fuel), nil)
	ali := st2["parties"].([]any)[0].(map[string]any)
	check("loan balance = 50,000 - 10,000", ali["loan"], 4000000.0)
	check("remaining salary after advance 5,000 and salary 45,000 = 0", ali["remaining"], 0.0)
	check("staff code exposed to managers", fmt.Sprint(ali["staff_code"]), staffCode)
	h = must(own, "GET", "/api/history?unit="+fmt.Sprint(fuel), nil)
	cats := ""
	for _, e := range h["expenses"].([]any) {
		cats += e.(map[string]any)["category"].(string) + ","
	}
	check("advance is not an expense", strings.Contains(cats, "advance"), false)
	check("salary is an expense", strings.Contains(cats, "salary"), true)
	audit := ""
	for _, a := range st2["audit"].([]any) {
		audit += a.(map[string]any)["detail"].(string) + " | "
	}
	check("audit names salary", strings.Contains(audit, "Salary paid to Ali"), true)
	check("audit names advance", strings.Contains(audit, "Advance given to Ali"), true)
	check("audit names loan", strings.Contains(audit, "Loan given to Ali"), true)

	// 7. Lube discount cuts the gross margin, and profit stays per business.
	must(own, "POST", "/api/ops", map[string]any{"action": "sale", "unit": lube, "sale": map[string]any{"id": "sale-lube-00001", "customer": 0, "account": "cash", "discount": 60000,
		"items": []any{map[string]any{"item_id": 2, "qty": 3000}}}})
	rep := must(own, "GET", "/api/report?unit="+fmt.Sprint(lube)+"&from=2026-12-01&to=2027-01-31", nil)
	pl := rep["pl"].(map[string]any)
	check("lube list margin", pl["margin"], 180000.0)
	check("lube discount", pl["discount"], 60000.0)
	check("lube expenses exclude discount", pl["expenses"], 0.0)
	repF := must(own, "GET", "/api/report?unit="+fmt.Sprint(fuel)+"&from=2026-12-01&to=2027-01-31", nil)
	plF := repF["pl"].(map[string]any)
	check("fuel margin separate", plF["margin"], 236800.0)
	check("fuel discount none", plF["discount"], 0.0)
	check("fuel expenses: salary 45,000 + carriage and tip 6,000", plF["expenses"], 5100000.0)

	// 12. Second station on the trial plan (limit 1) is refused with the plan reason.
	c, out = call(own, "POST", "/api/manage", map[string]any{"action": "station", "name": "Second"})
	check("second station refused", c, 422)
	check("limit error names the plan", strings.Contains(fmt.Sprint(out["error"]), "plan allows 1 station"), true)

	// 8/9. A tenant never reaches platform controls or another business; a salesman never sees costs.
	t := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Tenant Motors", "email": "tenant@test.com", "password": "tenantpass123"})
	tenant := t["token"].(string)
	c, _ = call(tenant, "POST", "/api/account", map[string]any{"action": "term", "id": 1, "days": 30, "reason": "extend"})
	check("tenant cannot extend", c, 403)
	c, _ = call(tenant, "POST", "/api/account", map[string]any{"action": "unlock", "id": 1})
	check("tenant cannot unlock", c, 403)
	c, _ = call(tenant, "POST", "/api/manage", map[string]any{"action": "item", "unit": fuel, "name": "X", "price": 1})
	check("tenant cannot touch another business", c, 404)
	acct := must(tenant, "GET", "/api/account", nil)
	check("tenant sees only own org", len(acct["orgs"].([]any)), 0)
	lr = must("", "POST", "/api/login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "1234"})
	staff = lr["token"].(string)
	ss := must(staff, "GET", "/api/state?unit="+fmt.Sprint(fuel), nil)
	it := ss["items"].([]any)[0].(map[string]any)
	_, hasCost := it["cost"]
	check("salesman cost zeroed", it["cost"], 0.0)
	check("salesman sees cost field shape", hasCost, true)
	c, _ = call(staff, "GET", "/api/history?unit="+fmt.Sprint(fuel), nil)
	check("salesman cannot read history", c, 404)
	c, _ = call(staff, "GET", "/api/report?unit="+fmt.Sprint(fuel)+"&from=2026-12-01&to=2027-01-31", nil)
	check("salesman cannot read profit", c, 404)
	loans := ss["loans"].([]any)
	check("salesman sees own loan entries only", len(loans) > 0, true)

	// 18. Backup from the owner, restored into a brand-new empty business.
	bk := must(own, "GET", "/api/report?backup=1", nil)
	newReg := must("", "POST", "/api/account", map[string]any{"action": "register", "business": "Recovered Co", "email": "recovered@test.com", "password": "recoverpass12"})
	rec := newReg["token"].(string)
	c, _ = call(rec, "POST", "/api/report", map[string]any{"action": "restore", "confirm": "wrong name", "data": bk})
	check("restore needs the business name", c, 422)
	rr := must(rec, "POST", "/api/report", map[string]any{"action": "restore", "confirm": "Recovered Co", "data": bk})
	check("restored shifts", rr["restored"].(map[string]any)["shifts"], 1.0)
	check("restored staff loans", rr["restored"].(map[string]any)["staff_loans"], 2.0)
	rme := must(rec, "GET", "/api/state", nil)
	var rFuel float64
	for _, u := range rme["units"].([]any) {
		if m := u.(map[string]any); m["kind"] == "fuel" {
			rFuel = m["id"].(float64)
		}
	}
	rst := must(rec, "GET", "/api/state?unit="+fmt.Sprint(rFuel), nil)
	rshift := rst["shifts"].([]any)[0].(map[string]any)
	check("restored shift keeps its sales", rshift["sales"], 4528800.0)
	rn := rst["nozzles"].([]any)[0].(map[string]any)
	check("restored nozzle reading", rn["reading"], 1148000.0)
	c, _ = call(rec, "POST", "/api/report", map[string]any{"action": "restore", "confirm": "Recovered Co", "data": bk})
	check("second restore into a used business refused", c, 422)

	if fail == 0 {
		fmt.Println("ALL PASS")
	} else {
		fmt.Println(fail, "FAILURES")
		os.Exit(1)
	}
}
