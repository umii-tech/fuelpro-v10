package routes

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

const inRange = ` AND (x.created_at AT TIME ZONE 'Asia/Karachi')::date BETWEEN $2::date AND $3::date`

// No row limits, so every total matches its detail rows.
const reportSQL = `SELECT json_build_object('unit_id',$1::bigint,
 'pos',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,x.actor,x.discount,x.total,x.refunded,x.total-x.refunded net FROM sales x WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'shifts',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name staff,x.sales,x.expected,x.counted,x.counted-x.expected variance,greatest(x.expected-x.counted,0) original_short,
  (SELECT coalesce(sum(l.amount),0) FROM late_udhaar l WHERE l.shift_id=x.id AND l.status='approved') late_adjusted,
  (SELECT coalesce(sum(CASE WHEN a.kind='assign' THEN a.amount ELSE -a.amount END),0) FROM staff_receivables a LEFT JOIN staff_receivables o ON o.unit_id=a.unit_id AND o.client_id=a.ref
    WHERE a.shift_id=x.id AND (a.kind='assign' OR (a.kind='reversal' AND o.kind='assign'))) receivable_adjusted,
  (SELECT greatest(coalesce(sum(e.amount),0),0) FROM expenses e WHERE e.unit_id=x.unit_id AND e.ref=x.id AND e.category='cash short/excess') remaining_short
  FROM shifts x JOIN parties p ON p.id=x.staff_id WHERE x.unit_id=$1 AND x.reversed_at IS NULL` + inRange + ` ORDER BY x.created_at) t),
 'purchases',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name supplier,x.invoice,x.qty,x.rate,x.total FROM purchases x JOIN parties p ON p.id=x.supplier_id WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'expenses',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,x.category,x.amount FROM expenses x WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'khata',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,p.name,p.type,x.note,x.amount FROM ledger x JOIN parties p ON p.id=x.party_id WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'credit',(SELECT coalesce(json_agg(t ORDER BY t.created_at,(t.amount<0),t.id),'[]') FROM (SELECT x.id,x.created_at,coalesce(s.name,o.actor,x.actor,'Office') salesman,p.name,p.type,x.note,x.amount,x.balance
  FROM (SELECT *,sum(amount) OVER (PARTITION BY party_id ORDER BY created_at,(amount<0),id) balance FROM ledger WHERE unit_id=$1) x JOIN parties p ON p.id=x.party_id
  LEFT JOIN shifts h ON h.id=x.shift_ref LEFT JOIN parties s ON s.id=h.staff_id LEFT JOIN sales o ON o.id=x.shift_ref
  WHERE x.note NOT IN('reversal','opening balance') AND h.reversed_at IS NULL AND (p.type='customer' OR (p.type='supplier' AND x.amount<0))` + inRange + `) t),
 'audit',(SELECT coalesce(json_agg(t ORDER BY t.created_at),'[]') FROM (SELECT x.created_at,x.input->>'date' shift_date,x.input->>'shift_type' shift_type,p.name staff,x.entered_by,q.decided_by approved_by,x.sales,x.counted-x.expected variance,x.reversed_by,a.detail reason
  FROM shifts x JOIN parties p ON p.id=x.staff_id
  LEFT JOIN pending q ON q.id=x.id AND q.status='approved'
  LEFT JOIN audit a ON a.unit_id=x.unit_id AND a.created_at=x.reversed_at AND a.detail LIKE 'Shift reversed:%'
  WHERE x.unit_id=$1` + inRange + `) t),
 'moves',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.id,x.created_at,x.type,f.name sender,coalesce(r.name,x.recipient_name) receiver,x.amount,x.received_amount,move_outstanding(x) outstanding,x.status,x.from_shift,x.to_shift FROM cash_moves x JOIN parties f ON f.id=x.from_staff LEFT JOIN parties r ON r.id=x.to_staff WHERE x.unit_id=$1` + inRange + ` ORDER BY x.created_at) t),
 'money',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT x.created_at,coalesce((SELECT name FROM bank_accounts b WHERE b.id=x.sub_id),x.account) account,x.note,x.amount FROM money x WHERE x.unit_id=$1 AND x.amount<>0` + inRange + ` ORDER BY x.created_at) t),
 'pl',(SELECT to_jsonb(t) FROM (SELECT
  (SELECT coalesce(round(sum(-qty::numeric*(price-cost))/1000),0) FROM movements x WHERE x.unit_id=$1 AND x.kind IN('sale','reversal') AND x.cost>0` + inRange + `) margin,
  (SELECT coalesce(sum(x.amount),0) FROM expenses x WHERE x.unit_id=$1 AND x.category='discount'` + inRange + `) discount,
  (SELECT count(*) FROM movements x WHERE x.unit_id=$1 AND x.kind='sale' AND x.cost=0` + inRange + `) uncosted,
  (SELECT coalesce(sum(x.amount),0) FROM expenses x WHERE x.unit_id=$1 AND x.category<>'discount'` + inRange + `) expenses) t),
 'products',(SELECT coalesce(json_agg(t),'[]') FROM (SELECT i.name,coalesce(sum(-x.qty),0) qty,
  coalesce(round(sum(-x.qty::numeric*x.price)/1000),0) sales,
  coalesce(round(sum(-x.qty::numeric*(x.price-x.cost)) FILTER(WHERE x.cost>0)/1000),0) margin
  FROM movements x JOIN items i ON i.id=x.item_id WHERE x.unit_id=$1 AND x.kind IN('sale','reversal')` + inRange + `
  GROUP BY i.name HAVING coalesce(sum(-x.qty),0)<>0 ORDER BY sales DESC) t))`

// Report serves date-range reports and, with backup=1, the owner's data export.
func Report(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // restore arrives as POST /api/report {confirm, data}
		restoreBackup(w, r)
		return
	}
	db, who, ok := app.Guard(w, r, http.MethodGet)
	if !ok {
		return
	}
	q := r.URL.Query()
	var out []byte
	var err error
	if q.Get("backup") == "1" {
		if !who.Owner {
			app.Fail(w, 404, "not found")
			return
		}
		parts := []string{`'stations',(SELECT coalesce(json_agg(s),'[]') FROM stations s WHERE org_id=$1)`,
			`'units',(SELECT coalesce(json_agg(u),'[]') FROM units u JOIN stations s ON s.id=u.station_id WHERE s.org_id=$1)`}
		for _, t := range []string{"parties", "items", "nozzles", "shifts", "pending", "ledger", "bank_accounts", "cash_moves", "advance_settlements", "handover_resolutions", "money", "payroll", "sales", "sale_lines", "purchases", "expenses", "movements", "rate_history", "late_udhaar", "staff_receivables", "audit", "attendance", "dips", "dip_charts", "meter_resets", "staff_loans"} {
			// Table names come from this fixed list; secrets are stripped from every row.
			parts = append(parts, `'`+t+`',(SELECT coalesce(json_agg(to_jsonb(x)-'pin_hash'-'fails'-'locked_until'),'[]') FROM `+t+` x JOIN units u ON u.id=x.unit_id JOIN stations s ON s.id=u.station_id WHERE s.org_id=$1)`)
		}
		var ready bool
		if err = db.QueryRowContext(r.Context(), `SELECT to_regclass('late_udhaar') IS NOT NULL AND to_regclass('staff_receivables') IS NOT NULL`).Scan(&ready); err == nil && !ready {
			app.Fail(w, 500, "backup NOT created: run db/024_late_udhaar.sql and db/025_short_receivable.sql first")
			return
		}
		err = db.QueryRowContext(r.Context(), `SELECT json_build_object(`+strings.Join(parts, ",")+`)`, who.Org).Scan(&out)
	} else {
		unit, _ := strconv.ParseInt(q.Get("unit"), 10, 64)
		if !who.Manages(unit) {
			app.Fail(w, 404, "not found")
			return
		}
		from, e1 := time.Parse(time.DateOnly, q.Get("from"))
		to, e2 := time.Parse(time.DateOnly, q.Get("to"))
		if e1 != nil || e2 != nil || to.Before(from) || to.Sub(from) > 366*24*time.Hour {
			app.Fail(w, 422, "choose a date range of up to one year")
			return
		}
		err = db.QueryRowContext(r.Context(), reportSQL, unit, q.Get("from"), q.Get("to")).Scan(&out)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 200, json.RawMessage(out))
}

// restoreOrder lists every backup table in dependency order. id is the running number
// that is re-numbered ("" keeps a text key as it is); refs maps a column to the
// "table.id" it points at, so children follow their new parents.
var restoreOrder = []struct {
	table string
	id    string
	refs  map[string]string
	trefs []string // columns holding the text key of a shift, pending shift or sale
}{
	{"stations", "id", nil, nil},
	{"units", "id", map[string]string{"station_id": "stations.id"}, nil},
	{"parties", "id", map[string]string{"unit_id": "units.id"}, nil},
	{"items", "id", map[string]string{"unit_id": "units.id"}, nil},
	{"nozzles", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"shifts", "", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"pending", "", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"sales", "", map[string]string{"unit_id": "units.id", "customer_id": "parties.id"}, nil},
	{"sale_lines", "", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, []string{"sale_id"}},
	{"purchases", "", map[string]string{"unit_id": "units.id", "supplier_id": "parties.id", "item_id": "items.id"}, nil},
	{"expenses", "id", map[string]string{"unit_id": "units.id"}, []string{"ref"}},
	{"ledger", "id", map[string]string{"unit_id": "units.id", "party_id": "parties.id"}, []string{"shift_ref"}},
	{"bank_accounts", "id", map[string]string{"unit_id": "units.id"}, nil},
	{"cash_moves", "id", map[string]string{"unit_id": "units.id", "from_staff": "parties.id", "to_staff": "parties.id", "bank_account_id": "bank_accounts.id"}, []string{"from_shift", "to_shift"}},
	{"advance_settlements", "id", map[string]string{"unit_id": "units.id", "move_id": "cash_moves.id"}, []string{"purchase_id"}},
	{"handover_resolutions", "id", map[string]string{"unit_id": "units.id", "move_id": "cash_moves.id", "responsible_staff": "parties.id"}, nil},
	{"money", "id", map[string]string{"unit_id": "units.id", "sub_id": "bank_accounts.id", "move_id": "cash_moves.id"}, []string{"ref"}},
	{"payroll", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"movements", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, []string{"ref"}},
	{"rate_history", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"late_udhaar", "id", map[string]string{"unit_id": "units.id", "customer_id": "parties.id"}, []string{"shift_id"}},
	{"staff_receivables", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, []string{"shift_id"}},
	{"audit", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"attendance", "", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"dips", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"dip_charts", "", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"meter_resets", "id", map[string]string{"unit_id": "units.id", "nozzle_id": "nozzles.id"}, nil},
	{"staff_loans", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
}

// Restore imports a backup file into a business that has no stations yet.
// Nothing is overwritten: every row is copied with new numbers that belong to
// the current business, and the owner must type the business name to confirm.
// restoreBackup is reached through POST /api/report, so the deployment keeps its twelve functions.
func restoreBackup(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	if !who.Owner {
		app.Fail(w, 404, "not found")
		return
	}
	var q struct {
		Action  string                     `json:"action"`
		Confirm string                     `json:"confirm"`
		Data    map[string]json.RawMessage `json:"data"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20)).Decode(&q) != nil || q.Action != "restore" || q.Data == nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	var name string
	var stations int
	if err := db.QueryRowContext(r.Context(), `SELECT name,(SELECT count(*) FROM stations WHERE org_id=o.id) FROM orgs o WHERE id=$1`, who.Org).Scan(&name, &stations); err != nil {
		app.Internal(w, err)
		return
	}
	if strings.TrimSpace(q.Confirm) != strings.TrimSpace(name) {
		app.Fail(w, 422, "type the business name exactly as it is written to confirm the restore")
		return
	}
	if stations > 0 {
		app.Fail(w, 422, "restore works only into a business with no stations yet; it never overwrites existing data")
		return
	}
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	// Never wait here: issuing staff codes needs a second connection from a small pool.
	var free bool
	err = tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(47900,$1::int)`, who.Org).Scan(&free)
	if err == nil && !free {
		app.Fail(w, 409, "a restore of this business is already running")
		return
	}
	if err == nil {
		err = tx.QueryRowContext(ctx, `SELECT count(*) FROM stations WHERE org_id=$1`, who.Org).Scan(&stations)
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	if stations > 0 {
		app.Fail(w, 422, "restore works only into a business with no stations yet; it never overwrites existing data")
		return
	}
	newID := map[string]map[int64]int64{}
	// Shift, pending and sale keys are text and unique across the whole database, so restored ones get a new key.
	textNew := map[string]string{}
	newText := func(old string) string {
		if textNew[old] == "" {
			textNew[old] = old + "." + stationCode()
		}
		return textNew[old]
	}
	for _, s := range restoreOrder {
		newID[s.table] = map[int64]int64{}
	}
	counts := map[string]int{}
	issued := map[int64]bool{}
	for _, s := range restoreOrder {
		raw, has := q.Data[s.table]
		if !has {
			continue
		}
		var rows []map[string]any
		if err = json.Unmarshal(raw, &rows); err != nil {
			app.Fail(w, 422, "the backup file is damaged in table "+s.table)
			return
		}
		if len(rows) == 0 {
			continue
		}
		cols, err := columns(ctx, tx, s.table)
		if err != nil {
			app.Internal(w, err)
			return
		}
		// Prepare every row before the table is locked: issuing staff codes reads parties.
		for _, row := range rows {
			if s.table == "stations" {
				row["org_id"] = who.Org
				row["code"] = stationCode()
			}
			if s.table == "parties" {
				delete(row, "pin_hash") // every PIN is set again after a restore
				delete(row, "fails")
				delete(row, "locked_until")
				if row["type"] == "staff" {
					// Read on the restore's own transaction: a second connection may never come free.
					code := staffCode(ctx, tx)
					for issued[code] {
						code = staffCode(ctx, tx)
					}
					issued[code] = true
					row["staff_code"] = code
				}
			}
			if s.table == "shifts" || s.table == "pending" {
				if in, ok := row["input"].(map[string]any); ok {
					remapInput(in, newID)
				}
			}
			if s.table == "shifts" || s.table == "pending" || s.table == "sales" || s.table == "purchases" {
				if old, ok := row["id"].(string); ok {
					row["id"] = newText(old)
				}
			}
			for _, col := range s.trefs {
				if v, ok := row[col].(string); ok && textNew[v] != "" {
					row[col] = textNew[v]
				}
			}
			if s.table == "audit" {
				if data, ok := row["data"].(map[string]any); ok {
					remapAudit(data, newID, textNew)
				}
			}
			for col, ref := range s.refs {
				if v, ok := row[col].(float64); ok {
					parts := strings.SplitN(ref, ".", 2)
					row[col] = newID[parts[0]][int64(v)]
				}
			}
			if s.id != "" {
				row["_restore_old"] = row[s.id]
				delete(row, s.id)
			}
			for k := range row {
				if _, known := cols[k]; !known && k != "_restore_old" {
					delete(row, k)
				}
			}
		}
		if _, err = tx.ExecContext(ctx, `ALTER TABLE `+s.table+` DISABLE TRIGGER USER`); err != nil {
			app.Fail(w, 422, "the database user is not allowed to restore (table triggers)")
			return
		}
		// A temporary column carries each row's old number through the insert.
		if s.id != "" {
			if _, err = tx.ExecContext(ctx, `ALTER TABLE `+s.table+` ADD COLUMN _restore_old bigint`); err != nil {
				app.Internal(w, err)
				return
			}
			cols["_restore_old"] = true
		}
		payload, _ := json.Marshal(rows)
		// Only the columns present in the rows are inserted, so a missing running number takes its sequence default.
		names := make([]string, 0, len(rows[0]))
		for k := range rows[0] {
			names = append(names, k)
		}
		sort.Strings(names)
		list := strings.Join(names, ",")
		if s.id != "" {
			res, e := tx.QueryContext(ctx, `INSERT INTO `+s.table+` (`+list+`) SELECT `+list+` FROM jsonb_populate_recordset(NULL::public.`+s.table+`,$1::jsonb) RETURNING id,_restore_old`, string(payload))
			err = e
			if err == nil {
				var id, old int64
				for res.Next() {
					if err = res.Scan(&id, &old); err == nil {
						newID[s.table][old] = id
					}
				}
				res.Close()
			}
			if err == nil {
				_, err = tx.ExecContext(ctx, `ALTER TABLE `+s.table+` DROP COLUMN _restore_old`)
			}
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO `+s.table+` (`+list+`) SELECT `+list+` FROM jsonb_populate_recordset(NULL::public.`+s.table+`,$1::jsonb)`, string(payload))
		}
		if err != nil {
			app.Fail(w, 422, "restore stopped at "+s.table+": "+strings.SplitN(err.Error(), "\n", 2)[0]+". Nothing was changed.")
			return
		}
		if _, err = tx.ExecContext(ctx, `ALTER TABLE `+s.table+` ENABLE TRIGGER USER`); err != nil {
			app.Internal(w, err)
			return
		}
		counts[s.table] = len(rows)
	}
	for _, s := range restoreOrder {
		if s.id != "" {
			if _, err = tx.ExecContext(ctx, `SELECT setval(pg_get_serial_sequence($1,'id'),coalesce((SELECT max(id) FROM `+s.table+`),0)+1,false)`, s.table); err != nil {
				app.Internal(w, err)
				return
			}
		}
	}
	if err = tx.Commit(); err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, map[string]any{"restored": counts, "message": "Restored. Set every staff PIN again from the Staff page."})
}

// remapInput re-numbers the staff, nozzle, item and party references inside a saved shift.
func remapInput(in map[string]any, ids map[string]map[int64]int64) {
	fix := func(list any, key, table string) {
		rows, ok := list.([]any)
		if !ok {
			return
		}
		for _, x := range rows {
			if m, ok := x.(map[string]any); ok {
				if v, ok := m[key].(float64); ok {
					m[key] = ids[table][int64(v)]
				}
			}
		}
	}
	if v, ok := in["staff_id"].(float64); ok {
		in["staff_id"] = ids["parties"][int64(v)]
	}
	fix(in["lines"], "nozzle_id", "nozzles")
	fix(in["items"], "item_id", "items")
	fix(in["credits"], "party_id", "parties")
	fix(in["recoveries"], "party_id", "parties")
	fix(in["payments"], "party_id", "parties")
}

// remapAudit re-numbers the references inside a structured audit row. approver_* ids stay
// as they were recorded: they name who decided in the original business.
func remapAudit(data map[string]any, ids map[string]map[int64]int64, text map[string]string) {
	for key, table := range map[string]string{"unit_id": "units", "salesman_id": "parties", "customer_id": "parties", "late_udhaar_id": "late_udhaar", "receivable_id": "staff_receivables"} {
		if v, ok := data[key].(float64); ok {
			data[key] = ids[table][int64(v)]
		}
	}
	if v, ok := data["shift_id"].(string); ok && text[v] != "" {
		data["shift_id"] = text[v]
	}
}

// columns returns the column names of a table, so rows from another version
// only fill columns that exist here.
func columns(ctx context.Context, tx *sql.Tx, table string) (map[string]bool, error) {
	res, err := tx.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=$1`, table)
	if err != nil {
		return nil, err
	}
	defer res.Close()
	out := map[string]bool{}
	for res.Next() {
		var c string
		if err = res.Scan(&c); err != nil {
			return nil, err
		}
		out[c] = true
	}
	return out, res.Err()
}

// stationCode makes a fresh six character station code for a restored station.
func stationCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	for i := range b {
		v, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return ""
		}
		b[i] = alphabet[v.Int64()]
	}
	return string(b)
}
