package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

var pinRule = regexp.MustCompile(`^[0-9]{4,6}$`)

type req struct {
	Action  string `json:"action"`
	Unit    int64  `json:"unit"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Phone   string `json:"phone"`
	Item    int64  `json:"item"`
	Party   int64  `json:"party"`
	Price   int64  `json:"price"`
	Qty     int64  `json:"qty"`
	Amount  int64  `json:"amount"`
	Reorder int64  `json:"reorder"`
	Pin     string `json:"pin"`
	Reason  string `json:"reason"`
	Account string `json:"account"`
	Role    string `json:"role"`
	Active  bool   `json:"active"`
}

// Manage handles master data and purchases. Every statement is scoped by unit.
func Manage(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	var q req
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	q.Name = strings.TrimSpace(q.Name)
	switch {
	case q.Action == "station" || q.Action == "rename":
		ok = who.Owner
	case q.Action == "mypin":
		ok = who.Staff > 0
		q.Unit, q.Party = who.Unit, who.Staff
	default:
		ok = who.Manages(q.Unit)
	}
	// Only the owner may create or change managers. Nobody pays themselves.
	if !who.Owner && (q.Action == "staff" && q.Role != "salesman" || q.Action == "pay" && q.Party == who.Staff) {
		ok = false
	}
	if !ok {
		app.Fail(w, 404, "not found")
		return
	}
	switch q.Action {
	case "station", "rename", "editparty", "party", "item", "nozzle", "editnozzle", "staff":
		if q.Name == "" {
			app.Fail(w, 422, "name is required")
			return
		}
	}
	if q.Action == "staff" && q.Party > 0 && q.Pin != "" && len(strings.TrimSpace(q.Reason)) < 3 {
		app.Fail(w, 422, "give a reason for the PIN reset")
		return
	}
	if q.Action == "item" && (q.Reorder < 0 || q.Reorder > 1_000_000_000_000) {
		app.Fail(w, 422, "check the low stock level")
		return
	}
	pinNeeded := q.Action == "mypin" || q.Action == "staff" && q.Party == 0
	if (pinNeeded || q.Pin != "") && !pinRule.MatchString(q.Pin) {
		app.Fail(w, 422, "PIN must be 4 to 6 digits")
		return
	}
	var query string
	var args []any
	out := map[string]string{}
	switch q.Action {
	case "station":
		query = `WITH o AS (SELECT id FROM orgs WHERE id=$2 AND (SELECT count(*) FROM stations WHERE org_id=$2)<station_limit FOR UPDATE), s AS (INSERT INTO stations(name,org_id) SELECT $1,id FROM o RETURNING id) INSERT INTO units(station_id,kind) SELECT s.id,k FROM s, unnest(ARRAY['fuel','cng','lube']) k`
		args = []any{q.Name, who.Org}
	case "rename":
		query, args = `UPDATE stations SET name=$2 WHERE id=(SELECT station_id FROM units WHERE id=$1)`, []any{q.Unit, q.Name}
	case "staff":
		if q.Party == 0 {
			query = `INSERT INTO parties(unit_id,type,name,phone,role,salary,pin_hash) VALUES($1,'staff',$2,$3,$4,$5,crypt($6,gen_salt('bf'))) RETURNING id`
			args = []any{q.Unit, q.Name, q.Phone, q.Role, q.Amount, q.Pin}
		} else { // edit; any change signs the person out
			query = `WITH x AS (DELETE FROM sessions WHERE staff_id IN (SELECT id FROM parties WHERE unit_id=$1 AND id=$2))
				UPDATE parties SET name=$3,phone=$4,role=$5,salary=$6,active=$7,fails=0,locked_until=NULL,
				pin_hash=CASE WHEN $8='' THEN pin_hash ELSE crypt($8,gen_salt('bf')) END
				WHERE unit_id=$1 AND id=$2 AND type='staff' AND ($9 OR role='salesman') RETURNING id`
			args = []any{q.Unit, q.Party, q.Name, q.Phone, q.Role, q.Amount, q.Active, q.Pin, who.Owner}
		}
	case "editparty":
		query, args = `UPDATE parties SET name=$3,phone=$4 WHERE unit_id=$1 AND id=$2 AND type IN('customer','supplier')`, []any{q.Unit, q.Party, q.Name, q.Phone}
	case "mypin":
		query, args = `UPDATE parties SET pin_hash=crypt($2,gen_salt('bf')) WHERE id=$1`, []any{who.Staff, q.Pin}
	case "pay":
		query = `INSERT INTO payroll(unit_id,staff_id,kind,amount,account) SELECT unit_id,id,$3,$4,$5 FROM parties WHERE unit_id=$1 AND id=$2 AND type='staff'`
		if q.Account == "" {
			q.Account = "cash"
		}
		args = []any{q.Unit, q.Party, q.Type, q.Amount, q.Account}
	case "discount":
		if !who.Owner {
			app.Fail(w, 404, "not found")
			return
		}
		query, args = `UPDATE units SET discount_pct=$2 WHERE id=$1 AND $2 BETWEEN 0 AND 100`, []any{q.Unit, q.Amount}
	case "limit":
		query, args = `UPDATE units SET variance_limit=$2 WHERE id=$1 AND $2>=0`, []any{q.Unit, q.Amount}
	case "party":
		if q.Type == "staff" {
			app.Fail(w, 422, "add staff with a PIN")
			return
		}
		query, args = `INSERT INTO parties(unit_id,type,name,phone) VALUES($1,$2,$3,$4)`, []any{q.Unit, q.Type, q.Name, q.Phone}
	case "item": // same name again updates the price, not the stock
		query = `INSERT INTO items(unit_id,name,price,stock,cost,reorder) SELECT id,$2,$3,CASE WHEN kind='cng' THEN NULL ELSE $4::bigint END,$5::bigint,$6::bigint FROM units WHERE id=$1
			ON CONFLICT(unit_id,name) DO UPDATE SET price=EXCLUDED.price,cost=COALESCE(NULLIF(EXCLUDED.cost,0),items.cost),reorder=EXCLUDED.reorder`
		args = []any{q.Unit, q.Name, q.Price, q.Qty, q.Amount, q.Reorder}
	case "nozzle":
		query, args = `INSERT INTO nozzles(unit_id,item_id,name,reading) VALUES($1,$2,$3,$4)`, []any{q.Unit, q.Item, q.Name, q.Qty}
	case "editnozzle": // name only; product and reading are tied to saved shifts
		query, args = `UPDATE nozzles SET name=$3 WHERE unit_id=$1 AND id=$2`, []any{q.Unit, q.Party, q.Name}
	default:
		app.Fail(w, 400, "unknown action")
		return
	}
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), `SELECT set_config('app.actor',$1,true)`, who.Name); err != nil {
		app.Internal(w, err)
		return
	}
	var n, id int64
	if q.Action == "staff" {
		if err = tx.QueryRowContext(r.Context(), query, args...).Scan(&id); err == nil {
			n, q.Party = 1, id
			out["staff_id"] = strconv.FormatInt(id, 10)
		}
	} else {
		var res sql.Result
		if res, err = tx.ExecContext(r.Context(), query, args...); err == nil {
			n, _ = res.RowsAffected()
		}
	}
	if err != nil || n == 0 {
		app.Fail(w, 422, "could not save: duplicate name, invalid value, or your plan station limit is reached")
		return
	}
	if q.Unit > 0 {
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,NULLIF($2,0),$3,$4)`, q.Unit, q.Party, who.Name, strings.TrimSpace(fmt.Sprintf("%s %s %.2f", q.Action, q.Name, float64(q.Amount)/100)+" "+q.Reason)); err != nil {
			app.Internal(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, out)
}
