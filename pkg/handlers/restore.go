package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"sort"
	"strings"

	"fuelpro/pkg/app"
)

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
	{"money", "id", map[string]string{"unit_id": "units.id"}, []string{"ref"}},
	{"payroll", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"movements", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, []string{"ref"}},
	{"rate_history", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"audit", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"attendance", "", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
	{"dips", "id", map[string]string{"unit_id": "units.id", "item_id": "items.id"}, nil},
	{"meter_resets", "id", map[string]string{"unit_id": "units.id", "nozzle_id": "nozzles.id"}, nil},
	{"staff_loans", "id", map[string]string{"unit_id": "units.id", "staff_id": "parties.id"}, nil},
}

// Restore imports a backup file into a business that has no stations yet.
// Nothing is overwritten: every row is copied with new numbers that belong to
// the current business, and the owner must type the business name to confirm.
func Restore(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, http.MethodPost)
	if !ok {
		return
	}
	if !who.Owner {
		app.Fail(w, 404, "not found")
		return
	}
	var q struct {
		Confirm string                     `json:"confirm"`
		Data    map[string]json.RawMessage `json:"data"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 24<<20)).Decode(&q) != nil || q.Data == nil {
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
		// Prepare every row before the table is locked: issuing staff codes reads parties on another connection.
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
					row["staff_code"] = staffCode(ctx, db)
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
