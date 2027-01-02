package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"fuelpro/pkg/app"
)

const rateSQL = `SELECT json_build_object('unit_id',$1::bigint,
 'changes',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT c.*,i.name item,(c.effective_at<=now()) due,(SELECT coalesce(json_agg(json_build_object('nozzle_id',n.id,'name',n.name,'reading',r.reading,'used',r.shift_id IS NOT NULL) ORDER BY n.id),'[]') FROM nozzles n LEFT JOIN rate_readings r ON r.nozzle_id=n.id AND r.change_id=c.id WHERE n.item_id=c.item_id) nozzles FROM rate_changes c JOIN items i ON i.id=c.item_id WHERE c.unit_id=$1 AND c.status<>'cancelled' ORDER BY c.id DESC LIMIT 20) x),
 'items',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT i.id,i.name,i.price FROM items i WHERE i.unit_id=$1 AND EXISTS(SELECT 1 FROM nozzles n WHERE n.item_id=i.id)) x),
 'audit',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT change_id,actor,detail,created_at FROM rate_audit WHERE unit_id=$1 AND $2 ORDER BY id DESC LIMIT 50) x))`

// Rate schedules a price change, takes the meter readings at the pump and records the
// owner's approval.
func Rate(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, r.Method)
	if !ok {
		return
	}
	var q struct {
		Unit     int64            `json:"unit"`
		Action   string           `json:"action"`
		ID       int64            `json:"id"`
		Item     int64            `json:"item"`
		Price    int64            `json:"price"`
		At       string           `json:"at"` // Pakistan time, 2006-01-02 15:04
		Reason   string           `json:"reason"`
		Readings map[string]int64 `json:"readings"`
	}
	if r.Method == http.MethodGet {
		q.Unit, _ = strconv.ParseInt(r.URL.Query().Get("unit"), 10, 64)
	} else if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	owner := who.Owner
	if !who.Can(q.Unit) || (r.Method == http.MethodPost && q.Action != "read" && !owner) {
		app.Fail(w, 404, "not found")
		return
	}
	ctx := r.Context()
	if r.Method == http.MethodGet {
		var out []byte
		if err := db.QueryRowContext(ctx, rateSQL, q.Unit, who.Manages(q.Unit)).Scan(&out); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	// The same lock as settlement, so a shift cannot post between two steps of a change.
	if _, err = tx.ExecContext(ctx, `SELECT 1 FROM units WHERE id=$1 FOR UPDATE`, q.Unit); err != nil {
		app.Internal(w, err)
		return
	}
	q.Reason = strings.TrimSpace(q.Reason)
	id, detail := q.ID, ""
	fail := func(msg string) { app.Fail(w, 422, msg) }
	switch q.Action {
	case "schedule":
		err = tx.QueryRowContext(ctx, `INSERT INTO rate_changes(unit_id,item_id,new_price,effective_at) SELECT unit_id,id,$3,($4::timestamp AT TIME ZONE 'Asia/Karachi') FROM items i WHERE unit_id=$1 AND id=$2 AND price<>$3 AND EXISTS(SELECT 1 FROM nozzles WHERE item_id=i.id) RETURNING id`, q.Unit, q.Item, q.Price, q.At).Scan(&id)
		if err != nil {
			fail("check product, rate and time; only one change can be open per product")
			return
		}
		detail = fmt.Sprintf("Scheduled rate Rs %.2f at %s", float64(q.Price)/100, q.At)
	case "cancel":
		res, e := tx.ExecContext(ctx, `UPDATE rate_changes SET status='cancelled' WHERE id=$1 AND unit_id=$2 AND status='scheduled'`, id, q.Unit)
		if e != nil {
			app.Internal(w, e)
			return
		}
		if n, _ := res.RowsAffected(); n != 1 {
			fail("only a scheduled change can be cancelled")
			return
		}
		detail = "Cancelled"
	case "read":
		var item int64
		var late bool
		if tx.QueryRowContext(ctx, `SELECT item_id,effective_at<now()-interval '15 minutes' FROM rate_changes WHERE id=$1 AND unit_id=$2 AND status='scheduled' AND effective_at<=now()`, id, q.Unit).Scan(&item, &late) != nil {
			fail("this change is not due, or its reading is already entered")
			return
		}
		// Entered by the owner with a reason and, if known, the real time of the change.
		if owner && late && len(q.Reason) < 3 {
			fail("give a reason for entering the reading late")
			return
		}
		rows, e := tx.QueryContext(ctx, `SELECT n.id,greatest(n.reading,coalesce((SELECT max(r.reading) FROM rate_readings r WHERE r.nozzle_id=n.id AND r.shift_id IS NULL),0)) FROM nozzles n WHERE n.item_id=$1 AND n.unit_id=$2 ORDER BY n.id`, item, q.Unit)
		if e != nil {
			app.Internal(w, e)
			return
		}
		var nozzles [][2]int64
		for rows.Next() {
			var n [2]int64
			if e = rows.Scan(&n[0], &n[1]); e != nil {
				rows.Close()
				app.Internal(w, e)
				return
			}
			nozzles = append(nozzles, n)
		}
		rows.Close()
		for _, n := range nozzles {
			v, has := q.Readings[strconv.FormatInt(n[0], 10)]
			if !has || v < n[1] || v > 1_000_000_000_000 {
				fail("enter every nozzle's reading, not below its opening reading")
				return
			}
			if _, e = tx.ExecContext(ctx, `INSERT INTO rate_readings(change_id,nozzle_id,reading) VALUES($1,$2,$3)`, id, n[0], v); e != nil {
				app.Internal(w, e)
				return
			}
			detail += fmt.Sprintf(" nozzle %d=%.3f;", n[0], float64(v)/1000)
		}
		if _, e = tx.ExecContext(ctx, `UPDATE rate_changes SET status='read',read_by=$2,late_reason=$3,changed_at=coalesce(CASE WHEN $4 THEN nullif($5,'')::timestamp AT TIME ZONE 'Asia/Karachi' END,now()) WHERE id=$1`, id, who.Name, q.Reason, owner, q.At); e != nil {
			fail("check the change time")
			return
		}
		detail = "Readings:" + detail + " " + q.Reason
	case "approve":
		var item, price int64
		if tx.QueryRowContext(ctx, `UPDATE rate_changes c SET status='approved',approved_by=$3,approved_at=now(),old_price=i.price FROM items i WHERE i.id=c.item_id AND c.id=$1 AND c.unit_id=$2 AND c.status='read' RETURNING c.item_id,c.new_price`, id, q.Unit, who.Name).Scan(&item, &price) != nil {
			fail("no reading is waiting for approval")
			return
		}
		if _, err = tx.ExecContext(ctx, `SELECT set_config('app.ratechange','1',true),set_config('app.actor',$1,true)`, who.Name); err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE items SET price=$1 WHERE id=$2`, price, item)
		}
		detail = fmt.Sprintf("Approved, rate is now Rs %.2f", float64(price)/100)
	case "back":
		res, e := tx.ExecContext(ctx, `UPDATE rate_changes SET status='scheduled',changed_at=NULL,read_by=NULL WHERE id=$1 AND unit_id=$2 AND status='read'`, id, q.Unit)
		if e != nil {
			app.Internal(w, e)
			return
		}
		if n, _ := res.RowsAffected(); n != 1 {
			fail("no reading is waiting")
			return
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM rate_readings WHERE change_id=$1`, id)
		detail = "Reading sent back"
	default:
		fail("unknown action")
		return
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO rate_audit(unit_id,change_id,actor,detail) VALUES($1,$2,$3,$4)`, q.Unit, id, who.Name, detail)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, map[string]int64{"id": id})
}
