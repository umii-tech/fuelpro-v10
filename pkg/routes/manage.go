package routes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

var pinRule = regexp.MustCompile(`^[0-9]{4,6}$`)

type req struct {
	Action  string `json:"action"`
	Email   string `json:"email"`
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
	Loan    int64  `json:"loan"` // installment cut from this salary payment
	ID      string `json:"id"`   // idempotency key for money-moving actions
	Code    string `json:"code"` // station code
	Pin     string `json:"pin"`
	Reason  string `json:"reason"`
	Account string `json:"account"`
	Sub     int64  `json:"sub"`
	Role    string `json:"role"`
	Active  bool   `json:"active"`
}

var codeRule = regexp.MustCompile(`^[A-Z0-9]{3,10}$`)

// staffCode issues a random five digit staff ID that is not in use.
func staffCode(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) int64 {
	for i := 0; i < 100; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(90000))
		if err != nil {
			return 0
		}
		c := 10000 + v.Int64()
		var taken bool
		if q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM parties WHERE staff_code=$1)`, c).Scan(&taken) != nil || !taken {
			return c
		}
	}
	return 0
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
	q.Email = strings.ToLower(strings.TrimSpace(q.Email))
	if q.Action == "email" && q.Email != "" && (len(q.Email) > 254 || !strings.Contains(q.Email, "@") || strings.ContainsAny(q.Email, " ,;<>\"\r\n")) {
		app.Fail(w, 422, "enter one valid email address")
		return
	}
	q.Code = strings.ToUpper(strings.TrimSpace(q.Code))
	switch {
	case q.Action == "station" || q.Action == "rename":
		ok = who.Owner
	case q.Action == "mypin":
		ok = who.Staff > 0
		q.Unit, q.Party = who.Unit, who.Staff
	default:
		ok = who.Manages(q.Unit)
	}
	// Loans and the station code are owner matters.
	if (q.Action == "loan" || q.Action == "stationcode" || q.Action == "undopay") && !who.Owner {
		ok = false
	}
	// Only the owner may create or change managers. Nobody pays themselves.
	if !who.Owner && (q.Action == "staff" && q.Role != "salesman" || q.Action == "pay" && q.Party == who.Staff) {
		ok = false
	}
	if !ok {
		app.Fail(w, 404, "not found")
		return
	}
	// 12. A second station is refused with the plan reason, not a generic failure.
	if q.Action == "station" {
		var plan string
		var limit int
		var full bool
		if err := db.QueryRowContext(r.Context(), `SELECT plan,station_limit,(SELECT count(*) FROM stations WHERE org_id=o.id)>=station_limit FROM orgs o WHERE id=$1`, who.Org).Scan(&plan, &limit, &full); err != nil {
			app.Internal(w, err)
			return
		}
		if full {
			app.Fail(w, 422, fmt.Sprintf("your %s plan allows %d station%s; upgrade the plan to add another (one site with Fuel, CNG and Lube is one station)", strings.ToUpper(plan[:1])+plan[1:], limit, map[bool]string{true: "", false: "s"}[limit == 1]))
			return
		}
	}
	if (q.Action == "pay" || q.Action == "loan") && len(q.ID) < 8 {
		app.Fail(w, 422, "this request has no reference, reopen the form and try again")
		return
	}
	if q.Action == "pay" && (q.Amount <= 0 || q.Amount > 1_000_000_000_000) {
		app.Fail(w, 422, "enter an amount above zero")
		return
	}
	if q.Action == "undopay" && q.Item <= 0 {
		app.Fail(w, 422, "choose the payment to reverse")
		return
	}
	if q.Action == "loan" && (q.Amount <= 0 || q.Amount > 1_000_000_000_000) {
		app.Fail(w, 422, "check the loan amount")
		return
	}
	if q.Action == "loan" && q.Account == "" {
		q.Account = "cash"
	}
	switch q.Action {
	case "station", "rename", "editparty", "party", "item", "nozzle", "editnozzle", "staff":
		if q.Name == "" {
			app.Fail(w, 422, "name is required")
			return
		}
	}
	if q.Action == "stationcode" && !codeRule.MatchString(q.Code) {
		app.Fail(w, 422, "station code is 3 to 10 letters or digits")
		return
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
		query = `WITH o AS (SELECT id FROM orgs WHERE id=$2 AND (SELECT count(*) FROM stations WHERE org_id=$2)<station_limit FOR UPDATE),
			s AS (INSERT INTO stations(name,org_id,code) SELECT $1,id,upper(substring(md5(random()::text||clock_timestamp()::text) from 1 for 6)) FROM o RETURNING id)
			INSERT INTO units(station_id,kind) SELECT s.id,k FROM s, unnest(ARRAY['fuel','cng','lube']) k`
		args = []any{q.Name, who.Org}
	case "stationcode":
		query, args = `UPDATE stations SET code=$2 WHERE org_id=$3 AND id=(SELECT station_id FROM units WHERE id=$1)`, []any{q.Unit, q.Code, who.Org}
	case "rename":
		query, args = `UPDATE stations SET name=$2 WHERE id=(SELECT station_id FROM units WHERE id=$1)`, []any{q.Unit, q.Name}
	case "staff":
		if q.Party == 0 {
			code := staffCode(r.Context(), db)
			if code == 0 {
				app.Fail(w, 500, "could not issue a staff ID")
				return
			}
			query = `INSERT INTO parties(unit_id,type,name,phone,role,salary,pin_hash,staff_code) VALUES($1,'staff',$2,$3,$4,$5,crypt($6,gen_salt('bf')),$7) RETURNING staff_code`
			args = []any{q.Unit, q.Name, q.Phone, q.Role, q.Amount, q.Pin, code}
		} else { // edit; any change signs the person out
			query = `WITH x AS (DELETE FROM sessions WHERE staff_id IN (SELECT id FROM parties WHERE unit_id=$1 AND id=$2))
				UPDATE parties SET name=$3,phone=$4,role=$5,salary=$6,active=$7,fails=0,locked_until=NULL,
				pin_hash=CASE WHEN $8='' THEN pin_hash ELSE crypt($8,gen_salt('bf')) END
				WHERE unit_id=$1 AND id=$2 AND type='staff' AND ($9 OR role='salesman') RETURNING staff_code`
			args = []any{q.Unit, q.Party, q.Name, q.Phone, q.Role, q.Amount, q.Active, q.Pin, who.Owner}
		}
	case "editparty":
		query, args = `UPDATE parties SET name=$3,phone=$4 WHERE unit_id=$1 AND id=$2 AND type IN('customer','supplier')`, []any{q.Unit, q.Party, q.Name, q.Phone}
	case "email":
		query, args = `UPDATE parties SET email=$3 WHERE unit_id=$1 AND id=$2`, []any{q.Unit, q.Party, q.Email}
	case "mypin":
		query, args = `UPDATE parties SET pin_hash=crypt($2,gen_salt('bf')) WHERE id=$1`, []any{who.Staff, q.Pin}
	case "pay":
		if q.Account == "" {
			q.Account = "cash"
		}
		// An installment only makes sense on a salary payment.
		if q.Loan < 0 || q.Loan > 1_000_000_000_000 || (q.Loan > 0 && (q.Type != "salary" || q.Loan >= q.Amount)) {
			app.Fail(w, 422, "the loan installment must be smaller than the salary payment")
			return
		}
		query = `INSERT INTO payroll(unit_id,staff_id,kind,amount,account,loan) SELECT unit_id,id,$3,$4,$5,$6 FROM parties WHERE unit_id=$1 AND id=$2 AND type='staff'`
		args = []any{q.Unit, q.Party, q.Type, q.Amount, q.Account, q.Loan}
	case "undopay": // handled inside the transaction below
		query, args = `SELECT 1`, nil
	case "loan": // owner gives a loan: cash out, tracked as a receivable from the staff member
		query = `WITH l AS (INSERT INTO staff_loans(unit_id,staff_id,kind,amount,note,actor) SELECT unit_id,id,'loan',$3,$4,$5 FROM parties WHERE unit_id=$1 AND id=$2 AND type='staff' AND active RETURNING unit_id)
			INSERT INTO money(unit_id,account,amount,note) SELECT $1,$6,-$3::bigint,'staff loan' FROM l`
		args = []any{q.Unit, q.Party, q.Amount, strings.TrimSpace(q.Reason), who.Name, q.Account}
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
			ON CONFLICT(unit_id,name) DO UPDATE SET price=EXCLUDED.price,cost=COALESCE(NULLIF(EXCLUDED.cost,0),items.cost),reorder=EXCLUDED.reorder
			WHERE items.price=EXCLUDED.price OR NOT EXISTS(SELECT 1 FROM nozzles WHERE item_id=items.id)`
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
	if q.Action == "pay" || q.Action == "loan" {
		if _, err = tx.ExecContext(r.Context(), `SELECT set_config('app.sub',$1,true)`, strconv.FormatInt(q.Sub, 10)); err != nil {
			app.Internal(w, err)
			return
		}
	}
	// P0-02: a retried request (same reference) is answered as already saved and never posted twice.
	if q.Action == "pay" || q.Action == "loan" {
		res, e := tx.ExecContext(r.Context(), `INSERT INTO ops(id) VALUES($1) ON CONFLICT DO NOTHING`, q.ID)
		if e != nil {
			app.Internal(w, e)
			return
		}
		if k, _ := res.RowsAffected(); k == 0 {
			out["already"] = "true"
			if err = tx.Commit(); err != nil {
				app.Internal(w, err)
				return
			}
			app.JSON(w, 201, out)
			return
		}
	}
	var n, id int64
	if q.Action == "pay" {
		// Remaining salary = salary - advances this month - salary already paid this month. Nothing may exceed it.
		var left int64
		if err = tx.QueryRowContext(r.Context(), `SELECT p.salary-coalesce((SELECT sum(amount) FROM payroll WHERE staff_id=p.id AND reversed_at IS NULL AND date_trunc('month',created_at AT TIME ZONE 'Asia/Karachi')=date_trunc('month',now() AT TIME ZONE 'Asia/Karachi')),0)
			FROM parties p WHERE p.unit_id=$1 AND p.id=$2 AND p.type='staff'`, q.Unit, q.Party).Scan(&left); err != nil {
			app.Fail(w, 422, "staff member not found in this business")
			return
		}
		if q.Amount > left {
			app.Fail(w, 422, rsText(q.Amount)+" is more than the remaining salary of "+rsText(left)+" (salary minus advances and salary already paid this month)")
			return
		}
	}
	if q.Action == "undopay" {
		// Reverse one salary or advance payment exactly once: cash and expense are put back, an installment returns to the loan.
		var kind, account string
		var amount, loan, sub int64
		e := tx.QueryRowContext(r.Context(), `UPDATE payroll SET reversed_at=now(),reversed_by=$3 WHERE id=$1 AND staff_id=$2 AND unit_id=$4 AND reversed_at IS NULL RETURNING kind,amount,loan,account,coalesce(sub_id,0)`,
			q.Item, q.Party, who.Name, q.Unit).Scan(&kind, &amount, &loan, &account, &sub)
		if e == sql.ErrNoRows {
			out["already"] = "true"
			if err = tx.Commit(); err != nil {
				app.Internal(w, err)
				return
			}
			app.JSON(w, 201, out)
			return
		}
		if e != nil {
			app.Internal(w, e)
			return
		}
		// The money goes back to the same named account it was paid from.
		if _, e = tx.ExecContext(r.Context(), `SELECT set_config('app.sub',$1,true)`, strconv.FormatInt(sub, 10)); e != nil {
			app.Internal(w, e)
			return
		}
		for _, st := range []struct {
			q string
			a []any
		}{
			{`INSERT INTO money(unit_id,account,amount,note) VALUES($1,$2,$3,$4)`, []any{q.Unit, account, amount, kind + " reversed"}},
			{`INSERT INTO expenses(unit_id,category,amount) SELECT $1,'salary',-$2::bigint WHERE $3='salary'`, []any{q.Unit, amount, kind}},
			{`INSERT INTO staff_loans(unit_id,staff_id,kind,amount,note,actor) SELECT $1,$2,'undo_repayment',$3::bigint,'installment returned by a reversed salary payment',$4 WHERE $3::bigint>0`, []any{q.Unit, q.Party, loan, who.Name}},
			{`INSERT INTO money(unit_id,account,amount,note) SELECT $1,$2,-$3::bigint,'loan installment reversed' WHERE $3>0`, []any{q.Unit, account, loan}},
		} {
			if _, e = tx.ExecContext(r.Context(), st.q, st.a...); e != nil {
				app.Internal(w, e)
				return
			}
		}
		if _, e = tx.ExecContext(r.Context(), `INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,$2,$3,$4)`, q.Unit, q.Party, who.Name,
			"Reversed "+map[string]string{"salary": "salary payment to ", "advance": "advance given to "}[kind]+staffName(r.Context(), tx, q.Unit, q.Party)+" "+rsText(amount)); e != nil {
			app.Internal(w, e)
			return
		}
		if err = tx.Commit(); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 201, out)
		return
	}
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
	if err != nil && strings.Contains(err.Error(), "stations_code_key") {
		app.Fail(w, 422, "that station code is already taken by another station")
		return
	}
	if err != nil && strings.Contains(err.Error(), "not enough balance in this account") {
		app.Fail(w, 422, "not enough balance in the chosen account: pick another account or a smaller amount")
		return
	}
	if err != nil || n == 0 {
		app.Fail(w, 422, "could not save: duplicate name, invalid value, or your plan station limit is reached")
		return
	}
	// 16. A loan installment stays in the cash box and reduces what the staff member owes.
	if q.Action == "pay" && q.Loan > 0 {
		res, err := tx.ExecContext(r.Context(), `INSERT INTO staff_loans(unit_id,staff_id,kind,amount,note,actor)
			SELECT unit_id,id,'repayment',$3::bigint,'installment from salary',$4 FROM parties WHERE unit_id=$1 AND id=$2
			AND $3::bigint <= (SELECT coalesce(sum(CASE kind WHEN 'repayment' THEN -amount ELSE amount END),0) FROM staff_loans WHERE staff_id=parties.id)`, q.Unit, q.Party, q.Loan, who.Name)
		var rows int64
		if err == nil {
			rows, err = res.RowsAffected()
		}
		if err != nil || rows != 1 {
			app.Fail(w, 422, "the installment is larger than the loan balance")
			return
		}
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO money(unit_id,account,amount,note) VALUES($1,$2,$3,'loan installment')`, q.Unit, q.Account, q.Loan); err != nil {
			app.Internal(w, err)
			return
		}
	}
	// 4. Salary, advance and loan entries read differently in the audit trail.
	detail := fmt.Sprintf("%s %s %.2f", q.Action, q.Name, float64(q.Amount)/100)
	switch q.Action {
	case "pay":
		detail = map[string]string{"salary": "Salary paid to ", "advance": "Advance given to "}[q.Type] + staffName(r.Context(), tx, q.Unit, q.Party) + " " + rsText(q.Amount) + " from " + q.Account
		if q.Loan > 0 {
			detail += ", loan installment " + rsText(q.Loan)
		}
	case "loan":
		detail = "Loan given to " + staffName(r.Context(), tx, q.Unit, q.Party) + " " + rsText(q.Amount) + " from " + q.Account
	case "stationcode":
		detail = "Station code set to " + q.Code
	}
	if q.Unit > 0 {
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,NULLIF($2,0),$3,$4)`, q.Unit, q.Party, who.Name, strings.TrimSpace(detail+" "+q.Reason)); err != nil {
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

func staffName(ctx context.Context, tx *sql.Tx, unit, id int64) string {
	var s string
	if tx.QueryRowContext(ctx, `SELECT name FROM parties WHERE unit_id=$1 AND id=$2`, unit, id).Scan(&s) != nil {
		s = "staff"
	}
	return s
}

// rsText formats paisa for the audit trail.
func rsText(v int64) string {
	if v%100 != 0 {
		return fmt.Sprintf("Rs. %d.%02d", v/100, v%100)
	}
	return fmt.Sprintf("Rs. %d", v/100)
}
