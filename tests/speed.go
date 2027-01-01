//go:build speed

// Speed measurement: how long the two state reads take on a business with a year of books.
// Prints the median and p95 of 30 calls for /api/state and /api/state?unit=, so the same
// numbers can be taken on the previous source and compared. Not a pass/fail test.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"time"

	handler "fuelpro/pkg/routes"
)

func get(key, path string) time.Duration {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("X-App-Key", key)
	rec := httptest.NewRecorder()
	http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/api/") {
		case "state":
			handler.State(w, r)
		case "account":
			handler.Account(w, r)
		case "manage":
			handler.Manage(w, r)
		default:
			w.WriteHeader(404)
		}
	}).ServeHTTP(rec, req)
	if rec.Code != 200 {
		panic(fmt.Sprint(rec.Code, rec.Body.String()))
	}
	return time.Duration(0)
}

func timed(key, path string) (time.Duration, []byte) {
	start := time.Now()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("X-App-Key", key)
	rec := httptest.NewRecorder()
	http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.State(w, r)
	}).ServeHTTP(rec, req)
	if rec.Code != 200 {
		panic(fmt.Sprint(rec.Code, rec.Body.String()))
	}
	return time.Since(start), rec.Body.Bytes()
}

func stats(ds []time.Duration) string {
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return fmt.Sprintf("median %6.1f ms   p95 %6.1f ms", float64(s[len(s)/2].Microseconds())/1000, float64(s[len(s)*95/100].Microseconds())/1000)
}

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	var body []byte
	{
		req := httptest.NewRequest("POST", "/api/account", strings.NewReader(`{"action":"register","business":"Speed","email":"speed@test.com","password":"longenough10"}`))
		rec := httptest.NewRecorder()
		handler.Account(rec, req)
		body, _ = io.ReadAll(rec.Body)
	}
	var out map[string]any
	json.Unmarshal(body, &out)
	key := out["token"].(string)
	for _, b := range []string{`{"action":"station","name":"Speed Site"}`, `{"action":"item","unit":1,"name":"Petrol","price":30600,"amount":29000,"qty":5000000}`,
		`{"action":"nozzle","unit":1,"item":1,"name":"N1","qty":1000000}`} {
		req := httptest.NewRequest("POST", "/api/manage", strings.NewReader(b))
		req.Header.Set("X-App-Key", key)
		rec := httptest.NewRecorder()
		handler.Manage(rec, req)
	}
	for i := 0; i < 40; i++ {
		req := httptest.NewRequest("POST", "/api/manage", strings.NewReader(fmt.Sprintf(`{"action":"party","unit":1,"type":"customer","name":"Customer %02d","phone":"0300"}`, i)))
		req.Header.Set("X-App-Key", key)
		rec := httptest.NewRecorder()
		handler.Manage(rec, req)
	}
	for i := 0; i < 12; i++ {
		req := httptest.NewRequest("POST", "/api/manage", strings.NewReader(fmt.Sprintf(`{"action":"staff","unit":1,"name":"Staff %02d","role":"salesman","pin":"1234","amount":5000000}`, i)))
		req.Header.Set("X-App-Key", key)
		rec := httptest.NewRecorder()
		handler.Manage(rec, req)
	}
	// A year of books: 4,000 ledger lines, 900 payroll rows, 1,500 money rows, 360 shifts, 1,000 audit lines.
	// setseed makes the random amounts identical on every run, so two source versions can be
	// compared answer for answer (DUMP=<file> writes the state?unit answer).
	must := func(q string) {
		if _, e := db.Exec(q); e != nil {
			panic(e)
		}
	}
	must(`SELECT setseed(0.42)`)
	must(`INSERT INTO ledger(unit_id,party_id,amount,note,created_at) SELECT 1,p.id,(random()*500000)::bigint,'udhaar',now()-(random()*365)::int*interval '1 day' FROM parties p, generate_series(1,100) g WHERE p.type='customer'`)
	must(`INSERT INTO payroll(unit_id,staff_id,kind,amount,created_at) SELECT 1,p.id,(CASE WHEN g%3=0 THEN 'advance' ELSE 'salary' END),(random()*200000)::bigint+1000,now()-(random()*120)::int*interval '1 day' FROM parties p, generate_series(1,75) g WHERE p.type='staff'`)
	must(`INSERT INTO money(unit_id,account,amount,note,created_at) SELECT 1,(CASE WHEN g%4=0 THEN 'bank' ELSE 'cash' END),(random()*100000)::bigint-50000,'shift cash',now()-(random()*365)::int*interval '1 day' FROM generate_series(1,1500) g`)
	must(`INSERT INTO shifts(id,unit_id,staff_id,entered_by,input,sales,expected,counted,created_at) SELECT 'seed-'||g,1,(SELECT id FROM parties WHERE type='staff' ORDER BY id LIMIT 1),'Owner','{"lines":[]}'::jsonb,(random()*5000000)::bigint,0,(random()*5000000)::bigint,now()-(g%360)::int*interval '1 day' FROM generate_series(1,360) g`)
	must(`INSERT INTO audit(unit_id,actor,detail,created_at) SELECT 1,'Owner','Seed audit line',now()-(random()*365)::int*interval '1 day' FROM generate_series(1,1000) g`)
	must(`INSERT INTO expenses(unit_id,category,amount,created_at) SELECT 1,'other',(random()*10000)::bigint,now()-(random()*365)::int*interval '1 day' FROM generate_series(1,1200) g`)
	must(`ANALYZE`)
	var me, unit []time.Duration
	var size int
	var last []byte
	for i := 0; i < 30; i++ {
		d, b := timed(key, "/api/state")
		me = append(me, d)
		d, b = timed(key, "/api/state?unit=1")
		unit = append(unit, d)
		size, last = len(b), b
	}
	var rows int
	db.QueryRow(`SELECT (SELECT count(*) FROM ledger)+(SELECT count(*) FROM payroll)+(SELECT count(*) FROM shifts)+(SELECT count(*) FROM money)`).Scan(&rows)
	fmt.Printf("rows in the books: %d, state?unit answer: %d bytes\n", rows, size)
	if f := os.Getenv("DUMP"); f != "" { // DUMP=<file> also writes the last state?unit answer, for a byte comparison
		os.WriteFile(f, last, 0o644)
	}
	fmt.Println("/api/state        ", stats(me))
	fmt.Println("/api/state?unit=1 ", stats(unit))
	_ = get
}
