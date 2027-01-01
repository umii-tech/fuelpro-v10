package routes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

// expenseHeads keeps office expense categories the same as shift expense heads.
var expenseHeads = map[string]bool{"tea and food": true, "electricity": true, "repair": true, "transport": true, "cleaning": true, "other": true}

const moneySQL = `SELECT json_build_object('unit_id',$1::bigint,
 'balances',(SELECT coalesce(json_object_agg(account,total),'{}') FROM (SELECT account,sum(amount) total FROM money WHERE unit_id=$1 GROUP BY account) x),
 'entries',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT account,amount,note,created_at FROM money WHERE unit_id=$1 AND amount<>0 ORDER BY id DESC LIMIT 200) x),
 'aging',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.name,p.credit_limit,coalesce(sum(l.amount),0) balance,
   greatest(coalesce(sum(l.amount),0)-coalesce(sum(l.amount) FILTER(WHERE l.amount>0 AND l.created_at>now()-interval '30 days'),0),0) over30,
   greatest(coalesce(sum(l.amount),0)-coalesce(sum(l.amount) FILTER(WHERE l.amount>0 AND l.created_at>now()-interval '60 days'),0),0) over60
   FROM parties p LEFT JOIN ledger l ON l.party_id=p.id WHERE p.unit_id=$1 AND p.type='customer' GROUP BY p.id ORDER BY 3 DESC) x))`

// Money handles accounts, opening balances, office payments and credit limits.
func Money(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, r.Method)
	if !ok {
		return
	}
	ctx := r.Context()
	var q struct {
		ID     string `json:"id"`
		Unit   int64  `json:"unit"`
		Action string `json:"action"`
		Party  int64  `json:"party"`
		From   string `json:"from"`
		To     string `json:"to"`
		Head   string `json:"head"`
		Amount int64  `json:"amount"`
		Reason string `json:"reason"`
	}
	if r.Method == http.MethodGet {
		q.Unit, _ = strconv.ParseInt(r.URL.Query().Get("unit"), 10, 64)
	} else if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	if !who.Manages(q.Unit) {
		app.Fail(w, 404, "not found")
		return
	}
	if r.Method == http.MethodGet {
		var out []byte
		if err := db.QueryRowContext(ctx, moneySQL, q.Unit).Scan(&out); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	// Opening balances may be negative (advance held); everything else must be positive.
	opening := q.Action == "open_party" || q.Action == "open_account"
	if len(q.ID) < 8 || q.Amount > 1_000_000_000_000 || q.Amount < -1_000_000_000_000 || (!opening && q.Action != "limit" && q.Amount <= 0) || (q.Action == "limit" && q.Amount < 0) {
		app.Fail(w, 422, "check the amount")
		return
	}
	if (opening || q.Action == "limit") && !who.Owner {
		app.Fail(w, 403, "owner only")
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	good := true
	// An office expense posts to an account; the reason names it in the audit trail.
	if q.Action == "expense" {
		switch q.From {
		case "cash", "bank", "digital", "safe":
		default:
			app.Fail(w, 422, "choose an account paid from")
			return
		}
		if len(strings.TrimSpace(q.Reason)) < 3 {
			app.Fail(w, 422, "describe the expense")
			return
		}
		if !expenseHeads[q.Head] {
			q.Head = "other"
		}
	}
	if _, err := tx.ExecContext(r.Context(), `SELECT set_config('app.actor',$1,true)`, who.Name); err != nil {
		app.Internal(w, err)
		return
	}
	run := func(query string, args ...any) {
		if !good {
			return
		}
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			good = false
			return
		}
		n, _ := res.RowsAffected()
		good = n > 0
	}
	run(`SELECT 1 FROM units WHERE id=$1 FOR UPDATE`, q.Unit)
	covered := func(account string) {
		run(`SELECT 1 WHERE (SELECT coalesce(sum(amount),0) FROM money WHERE unit_id=$1 AND account=$2)>=0`, q.Unit, account)
	}
	if q.Action == "transfer" && len(q.Reason) < 3 {
		good = false
	}
	run(`INSERT INTO ops(id) VALUES($1) ON CONFLICT DO NOTHING`, q.ID)
	switch q.Action {
	case "open_party": // once per party
		run(`INSERT INTO ledger(unit_id,party_id,amount,note) SELECT unit_id,id,$3,'opening balance' FROM parties p WHERE unit_id=$1 AND id=$2 AND type<>'staff' AND NOT EXISTS(SELECT 1 FROM ledger WHERE party_id=p.id AND note='opening balance')`, q.Unit, q.Party, q.Amount)
	case "open_account":
		run(`INSERT INTO money(unit_id,account,amount,note) SELECT $1,$2,$3,'opening balance' WHERE NOT EXISTS(SELECT 1 FROM money WHERE unit_id=$1 AND account=$2 AND note='opening balance')`, q.Unit, q.To, q.Amount)
	case "transfer":
		run(`INSERT INTO money(unit_id,account,amount,note) SELECT $1,a,v,CASE WHEN v<0 THEN 'transfer to '||$3||': '||$5 ELSE 'transfer from '||$2||': '||$5 END FROM (VALUES($2::text,-$4::bigint),($3::text,$4::bigint)) t(a,v) WHERE $2::text<>$3::text`, q.Unit, q.From, q.To, q.Amount, strings.TrimSpace(q.Reason))
		covered(q.From)
	case "pay": // supplier
		run(`INSERT INTO ledger(unit_id,party_id,amount,note) SELECT unit_id,id,-$3::bigint,'payment' FROM parties WHERE unit_id=$1 AND id=$2 AND type='supplier'`, q.Unit, q.Party, q.Amount)
		run(`INSERT INTO money(unit_id,account,amount,note) VALUES($1,$2,-$3::bigint,'supplier payment')`, q.Unit, q.From, q.Amount)
		covered(q.From)
	case "receive": // customer
		run(`INSERT INTO ledger(unit_id,party_id,amount,note) SELECT unit_id,id,-$3::bigint,'recovery' FROM parties WHERE unit_id=$1 AND id=$2 AND type='customer'`, q.Unit, q.Party, q.Amount)
		run(`INSERT INTO money(unit_id,account,amount,note) VALUES($1,$2,$3,'customer recovery')`, q.Unit, q.To, q.Amount)
	case "expense": // office expense paid from an account, outside any shift
		run(`INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,$2,$3,$4)`, q.Unit, q.Head+": "+strings.TrimSpace(q.Reason), q.Amount, q.ID)
		run(`INSERT INTO money(unit_id,account,amount,note,ref) VALUES($1,$2,-$3::bigint,'office expense',$4)`, q.Unit, q.From, q.Amount, q.ID)
		covered(q.From)
	case "limit":
		run(`UPDATE parties SET credit_limit=$3 WHERE unit_id=$1 AND id=$2 AND type='customer'`, q.Unit, q.Party, q.Amount)
	default:
		good = false
	}
	run(`INSERT INTO audit(unit_id,actor,detail) VALUES($1,$2,$3)`, q.Unit, who.Name, q.Action+" "+strconv.FormatInt(q.Amount/100, 10)+" "+q.Reason)
	if !good {
		app.Fail(w, 422, "not saved: not enough balance, missing reason, duplicate, or opening already set")
		return
	}
	if err = tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, map[string]bool{"ok": true})
}
