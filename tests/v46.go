//go:build v46

// v46 harness: the fixes of the 2027-01-01 live retest, each as a counted check against the real
// handlers and a real PostgreSQL. Calls go through /api/index?route=<name>, exactly as Vercel's
// rewrite delivers them, so the read-only and permission rules are tested the way they run live.
// Run it against the previous source too: every check marked NEW must fail there.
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

var fail, pass int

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
		name := r.URL.Query().Get("route")
		if name == "" {
			name = strings.TrimPrefix(r.URL.Path, "/api/")
		}
		switch name {
		case "account":
			handler.Account(w, r)
		case "login":
			handler.Login(w, r)
		case "state":
			handler.State(w, r)
		case "manage":
			handler.Manage(w, r)
		case "shifts":
			handler.Shifts(w, r)
		case "money":
			handler.Money(w, r)
		case "report":
			handler.Report(w, r)
		case "ops":
			handler.Ops(w, r)
		case "purchase":
			handler.Purchase(w, r)
		case "history":
			handler.History(w, r)
		default:
			w.WriteHeader(404)
		}
	}).ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

const R = "/api/index?route="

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
		fmt.Printf("FAIL %-66s got %v want %v\n", name, g, w)
		fail++
	} else {
		fmt.Printf("PASS %-66s %v\n", name, g)
		pass++
	}
}

func scan(db *sql.DB, dest any, q string, args ...any) {
	if err := db.QueryRow(q, args...).Scan(dest); err != nil {
		panic(err)
	}
}

func main() {
	os.Setenv("PLATFORM_EMAILS", "umartechstudio@gmail.com")
	os.Setenv("APP_KEY", "local-test-setup-key")
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// ---- setup: a tenant with one station, a supplier, a product; the platform owner ----
	own := must("", "POST", R+"account", map[string]any{"action": "register", "business": "Tenant One", "email": "t1@test.com", "password": "longenough10"})["token"].(string)
	ten := must("", "POST", R+"account", map[string]any{"action": "register", "business": "Tenant Two", "email": "t2@test.com", "password": "longenough10"})["token"].(string)
	pf := must("", "POST", R+"account", map[string]any{"action": "register", "business": "Platform", "email": "umartechstudio@gmail.com", "password": "longenough10", "setup_key": "local-test-setup-key"})
	platform := pf["token"].(string)
	must(own, "POST", R+"manage", map[string]any{"action": "station", "name": "Site"})
	me := must(own, "GET", R+"state", nil)
	var fuel float64
	for _, u := range me["units"].([]any) {
		if m := u.(map[string]any); m["kind"] == "fuel" {
			fuel = m["id"].(float64)
		}
	}
	var orgID int64
	scan(db, &orgID, `SELECT id FROM orgs WHERE name='Tenant One'`)

	// ================= B2/B3: suspension is a state of its own =================
	fmt.Println("== suspension: the server says 'suspended', not 'expired'")
	c, out := call(platform, "POST", R+"account", map[string]any{"action": "term", "id": orgID, "days": 0, "reason": "payment not received"})
	check("NEW platform Suspend -> 201", c, 201)
	st := must(own, "GET", R+"state", nil)
	check("NEW state carries suspended=true", st["suspended"], true)
	check("NEW state expired=false while suspended", st["expired"], false)
	c, out = call(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "x"})
	check("suspended org cannot add entries -> 402", c, 402)
	check("NEW 402 message says suspended", strings.Contains(fmt.Sprint(out["error"]), "suspended"), true)
	check("NEW 402 message does not say expired", strings.Contains(fmt.Sprint(out["error"]), "expired"), false)
	check("NEW 402 body carries suspended=true", out["suspended"], true)
	c, _ = call(own, "GET", R+"state", nil)
	check("suspended org still reads -> 200", c, 200)
	// Unsuspend: flags clear at once, and the real expiry date comes back.
	c, _ = call(platform, "POST", R+"account", map[string]any{"action": "unsuspend", "id": orgID, "reason": "paid by bank"})
	check("platform Unsuspend -> 201", c, 201)
	st = must(own, "GET", R+"state", nil)
	check("NEW after unsuspend suspended=false", st["suspended"], false)
	check("NEW after unsuspend expired=false", st["expired"], false)
	c, _ = call(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "After unsuspend"})
	check("after unsuspend entries are accepted -> 201", c, 201)
	var detail string
	scan(db, &detail, `SELECT detail FROM licence_log WHERE org_id=$1 ORDER BY id DESC LIMIT 1`, orgID)
	check("licence log names the unsuspend", strings.HasPrefix(detail, "Unsuspended"), true)
	// Extend on a suspended business lifts the suspension too (v45 left it flagged).
	must(platform, "POST", R+"account", map[string]any{"action": "term", "id": orgID, "days": 0, "reason": "again"})
	must(platform, "POST", R+"account", map[string]any{"action": "term", "id": orgID, "days": 30, "reason": "paid"})
	st = must(own, "GET", R+"state", nil)
	check("NEW extend after suspend: suspended=false", st["suspended"], false)
	check("NEW extend after suspend: expired=false", st["expired"], false)
	scan(db, &detail, `SELECT detail FROM licence_log WHERE org_id=$1 ORDER BY id DESC LIMIT 1`, orgID)
	check("NEW licence log says suspension lifted", strings.Contains(detail, "suspension lifted"), true)
	acct := must(platform, "GET", R+"account", nil)
	var listed string
	for _, o := range acct["orgs"].([]any) {
		if m := o.(map[string]any); fmt.Sprint(m["name"]) == "Tenant One" {
			listed = fmt.Sprint(m["suspended"])
		}
	}
	check("NEW licence manager no longer lists it as suspended", listed, "false")

	// ================= B2: an expired business can still pay and sign out =================
	fmt.Println("== expired: view only, but payment requests and sign-out stay open (Vercel paths)")
	must(own, "POST", R+"account", map[string]any{"action": "pay", "plan": "basic", "ref": "PRE-EXPIRED-1"})
	if _, err := db.Exec(`UPDATE orgs SET expires_at=now()-interval '1 day' WHERE id=$1`, orgID); err != nil {
		panic(err)
	}
	st = must(own, "GET", R+"state", nil)
	check("expired org: expired=true", st["expired"], true)
	check("NEW expired org: suspended=false", st["suspended"], false)
	c, out = call(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "y"})
	check("expired org cannot add entries -> 402", c, 402)
	check("expired 402 message says subscription expired", strings.Contains(fmt.Sprint(out["error"]), "subscription expired"), true)
	c, _ = call(own, "POST", R+"account", map[string]any{"action": "pay", "plan": "basic", "ref": "PAY-WHILE-EXPIRED-1"})
	check("NEW expired org sends a payment request -> 201", c, 201)
	c, _ = call(own, "POST", R+"account", map[string]any{"action": "password", "password": "another-long-pw"})
	check("expired org changes its password -> 201", c, 201)
	pw := "another-long-pw"
	if c != 201 {
		pw = "longenough10" // on the old source the change was refused: keep going with the old password
	}
	c, _ = call(own, "DELETE", R+"login", nil)
	check("expired org signs out -> 200", c, 200)
	own = must("", "POST", R+"account", map[string]any{"action": "login", "email": "t1@test.com", "password": pw})["token"].(string)
	db.Exec(`UPDATE orgs SET expires_at=now()+interval '20 days' WHERE id=$1`, orgID)
	c, _ = call(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "customer", "name": "z"})
	check("once paid, entries are accepted again -> 201", c, 201)

	// ================= B4: one invoice number, one purchase =================
	fmt.Println("== purchase: the same invoice number is saved once")
	must(own, "POST", R+"manage", map[string]any{"action": "item", "unit": fuel, "name": "Petrol", "price": 30600, "amount": 29000, "qty": 5000000})
	must(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "supplier", "name": "Pak Oil"})
	must(own, "POST", R+"manage", map[string]any{"action": "party", "unit": fuel, "type": "supplier", "name": "Shell Depot"})
	st = must(own, "GET", fmt.Sprintf("%sstate&unit=%.0f", R, fuel), nil)
	var pak, shell float64
	for _, p := range st["parties"].([]any) {
		m := p.(map[string]any)
		if m["name"] == "Pak Oil" {
			pak = m["id"].(float64)
		}
		if m["name"] == "Shell Depot" {
			shell = m["id"].(float64)
		}
	}
	p := func(id string, sup float64, invoice string) (int, map[string]any) {
		return call(own, "POST", R+"purchase", map[string]any{"id": id, "unit": fuel, "supplier": sup, "item": 1, "invoice": invoice, "qty": 1000000, "rate": 28000})
	}
	c, _ = p("purchase-inv-0001", pak, "INV-1001")
	check("first purchase INV-1001 -> 201", c, 201)
	var stock1 int64
	scan(db, &stock1, `SELECT stock FROM items WHERE id=1`)
	c, out = p("purchase-inv-0002", pak, "INV-1001")
	check("NEW same invoice again -> 409", c, 409)
	check("NEW refusal names the invoice", strings.Contains(fmt.Sprint(out["error"]), "INV-1001 is already saved"), true)
	c, _ = p("purchase-inv-0003", pak, "  inv-1001 ")
	check("NEW same invoice, other case and spaces -> 409", c, 409)
	var stock2 int64
	scan(db, &stock2, `SELECT stock FROM items WHERE id=1`)
	check("NEW refused duplicates left the stock unchanged", stock2-stock1, int64(0))
	var n int
	scan(db, &n, `SELECT count(*) FROM purchases WHERE invoice='INV-1001'`)
	check("NEW one purchase row for INV-1001", n, 1)
	var owed int64
	scan(db, &owed, `SELECT coalesce(sum(amount),0) FROM ledger WHERE party_id=$1`, int64(pak))
	check("NEW supplier owed once for INV-1001 (Rs 280,000)", owed, int64(28000000))
	c, _ = p("purchase-inv-0004", pak, "INV-1002")
	check("next invoice number -> 201", c, 201)
	c, _ = p("purchase-inv-0005", shell, "INV-1001")
	check("same number from another supplier -> 201", c, 201)
	c, out = p("purchase-inv-0004", pak, "INV-1003")
	check("NEW a retried request (same reference) -> 409", c, 409)
	check("NEW retry says already saved", strings.Contains(fmt.Sprint(out["error"]), "already saved"), true)
	scan(db, &n, `SELECT count(*) FROM pg_indexes WHERE indexname='purchases_invoice_once'`)
	check("NEW unique index purchases_invoice_once exists", n, 1)
	// A duplicate arriving as a race is stopped by the index itself.
	_, e := db.Exec(`INSERT INTO purchases(id,unit_id,supplier_id,item_id,invoice,qty,rate,old_rate,sale_rate,total,carriage,tip) VALUES('race-0001',$1,$2,1,'INV-1001',1000,1,1,1,1000,0,0)`, int64(fuel), int64(pak))
	check("NEW index refuses a duplicate written directly", e != nil && strings.Contains(e.Error(), "purchases_invoice_once"), true)

	// ================= B8: tenant 403, staff PIN, restore (the proofs the phone test could not reach) =================
	fmt.Println("== permissions: a tenant never reaches platform controls")
	for _, a := range []string{"term", "plan", "note", "unsuspend", "unlock", "decide"} {
		c, _ = call(ten, "POST", R+"account", map[string]any{"action": a, "id": orgID, "days": 30, "plan": "pro", "reason": "forged", "approve": true})
		check("tenant "+a+" -> 403", c, 403)
	}
	c, _ = call(ten, "GET", R+"account", nil)
	check("tenant account list shows no other business", len(must(ten, "GET", R+"account", nil)["orgs"].([]any)), 0)
	var note string
	scan(db, &note, `SELECT platform_note FROM orgs WHERE id=$1`, orgID)
	check("tenant attempts wrote nothing", strings.Contains(note, "forged"), false)

	fmt.Println("== staff PIN: hashed, locked after five wrong tries, reset only with a reason")
	sf := must(own, "POST", R+"manage", map[string]any{"action": "staff", "unit": fuel, "name": "Ali", "role": "salesman", "pin": "1234", "amount": 5000000})
	code := sf["staff_id"].(string)
	var ali float64
	for _, p := range must(own, "GET", fmt.Sprintf("%sstate&unit=%.0f", R, fuel), nil)["parties"].([]any) {
		if m := p.(map[string]any); m["name"] == "Ali" {
			ali = m["id"].(float64)
		}
	}
	var codeNum int
	fmt.Sscan(code, &codeNum)
	stationCode := me["units"].([]any)[0].(map[string]any)["code"].(string)
	var hash string
	scan(db, &hash, `SELECT pin_hash FROM parties WHERE staff_code=$1`, codeNum)
	check("PIN stored as a bcrypt hash, never as typed", strings.HasPrefix(hash, "$2"), true)
	check("hash does not contain the PIN", strings.Contains(hash, "1234"), false)
	for i := 0; i < 5; i++ {
		c, _ = call("", "POST", R+"login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "0000"})
	}
	c, out = call("", "POST", R+"login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "1234"})
	check("locked after five wrong PINs, even with the right PIN", c, 401)
	check("lock message names the minutes", strings.Contains(fmt.Sprint(out["error"]), "minute"), true)
	c, _ = call(own, "POST", R+"manage", map[string]any{"action": "staff", "unit": fuel, "party": ali, "name": "Ali", "role": "salesman", "pin": "4321", "amount": 5000000, "active": true})
	check("PIN reset without a reason -> 422", c, 422)
	must(own, "POST", R+"manage", map[string]any{"action": "staff", "unit": fuel, "party": ali, "name": "Ali", "role": "salesman", "pin": "4321", "amount": 5000000, "active": true, "reason": "forgot PIN"})
	c, _ = call("", "POST", R+"login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "1234"})
	check("old PIN refused after the reset", c, 401)
	salesman := must("", "POST", R+"login", map[string]any{"station": stationCode, "staff_id": codeNum, "pin": "4321"})["token"].(string)
	c, _ = call(salesman, "POST", R+"purchase", map[string]any{"id": "salesman-pur-01", "unit": fuel, "supplier": pak, "item": 1, "invoice": "X-1", "qty": 1, "rate": 1})
	check("salesman cannot post a purchase", c, 404)

	fmt.Println("== backup and restore: nothing secret in the file, PINs set again after restore")
	bk := must(own, "GET", R+"report&backup=1", nil)
	raw, _ := json.Marshal(bk)
	check("backup holds no PIN hash", strings.Contains(string(raw), "pin_hash"), false)
	check("backup holds no lock state", strings.Contains(string(raw), "locked_until"), false)
	rec := must("", "POST", R+"account", map[string]any{"action": "register", "business": "Recovered", "email": "rec@test.com", "password": "longenough10"})["token"].(string)
	c, _ = call(rec, "POST", R+"report", map[string]any{"action": "restore", "confirm": "Recovered", "data": bk})
	check("restore into an empty business -> 201", c, 201)
	var rFuel float64
	for _, u := range must(rec, "GET", R+"state", nil)["units"].([]any) {
		if m := u.(map[string]any); m["kind"] == "fuel" {
			rFuel = m["id"].(float64)
		}
	}
	rst := must(rec, "GET", fmt.Sprintf("%sstate&unit=%.0f", R, rFuel), nil)
	var rStock float64
	for _, it := range rst["items"].([]any) {
		if m := it.(map[string]any); m["name"] == "Petrol" {
			rStock = m["stock"].(float64)
		}
	}
	check("restored stock = 5,000 L + three deliveries of 1,000 L", rStock, 8000000.0)
	var rCode int
	scan(db, &rCode, `SELECT staff_code FROM parties WHERE unit_id=$1 AND name='Ali'`, int64(rFuel))
	rstCode := must(rec, "GET", R+"state", nil)["units"].([]any)[0].(map[string]any)["code"].(string)
	c, _ = call("", "POST", R+"login", map[string]any{"station": rstCode, "staff_id": rCode, "pin": "4321"})
	check("after restore the old PIN does not sign in", c, 401)
	c, _ = call(rec, "POST", R+"report", map[string]any{"action": "restore", "confirm": "Recovered", "data": bk})
	check("second restore into a used business refused -> 422", c, 422)

	fmt.Printf("\n%d passed, %d failed\n", pass, fail)
	if fail == 0 {
		fmt.Println("ALL PASS")
	} else {
		fmt.Println(fail, "FAILURES")
		os.Exit(1)
	}
}
