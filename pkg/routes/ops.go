package routes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fuelpro/pkg/app"
)

const opsSQL = `SELECT json_build_object('unit_id',$1::bigint,
 'sales',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT s.id,s.created_at,s.actor,s.total,s.refunded,s.discount,s.account,s.customer_id IS NOT NULL udhaar,(SELECT json_agg(json_build_object('item',l.item_id,'name',i.name,'left',l.qty-l.returned)) FROM sale_lines l JOIN items i ON i.id=l.item_id WHERE l.sale_id=s.id) lines FROM sales s WHERE s.unit_id=$1 ORDER BY s.created_at DESC LIMIT 50) x),
 'charts',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT item_id,mm,qty FROM dip_charts WHERE unit_id=$1 ORDER BY item_id,mm) x),
 'dips',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT d.created_at,i.name item,d.measured,d.book,d.actor,d.mm,d.note FROM dips d JOIN items i ON i.id=d.item_id WHERE d.unit_id=$1 ORDER BY d.id DESC LIMIT 60) x),
 'resets',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT r.created_at,n.name,r.old_reading,r.new_reading,r.reason,r.actor FROM meter_resets r JOIN nozzles n ON n.id=r.nozzle_id WHERE r.unit_id=$1 ORDER BY r.id DESC LIMIT 60) x),
 'attendance',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.name,count(*) FILTER(WHERE a.status='present') present,count(*) FILTER(WHERE a.status='late') late,count(*) FILTER(WHERE a.status='absent') absent,count(*) FILTER(WHERE a.status='half_day') half,count(*) FILTER(WHERE a.status='leave') leave
   FROM attendance a JOIN parties p ON p.id=a.staff_id WHERE a.unit_id=$1 AND date_trunc('month',a.day)=date_trunc('month',(now() AT TIME ZONE 'Asia/Karachi')::date) GROUP BY p.id ORDER BY p.name) x),
 'attendance_days',(SELECT coalesce(json_agg(x),'[]') FROM (SELECT a.staff_id,p.name,a.day,a.status FROM attendance a JOIN parties p ON p.id=a.staff_id
   WHERE a.unit_id=$1 AND a.day>=(now() AT TIME ZONE 'Asia/Karachi')::date-13 ORDER BY a.day DESC,p.name) x))`

// Ops handles tank dips, meter resets, tank capacity and attendance.
func Ops(w http.ResponseWriter, r *http.Request) {
	db, who, ok := app.Guard(w, r, r.Method)
	if !ok {
		return
	}
	var q struct {
		Unit   int64   `json:"unit"`
		Action string  `json:"action"`
		ID     int64   `json:"id"`
		Value  int64   `json:"value"`
		Text   string  `json:"text"`
		Day    string  `json:"day"`
		Sale   app.POS `json:"sale"`
		Ref    string  `json:"ref"`
		Mm     int64   `json:"mm"`
		Points []point `json:"points"`
	}
	if r.Method == http.MethodGet {
		q.Unit, _ = strconv.ParseInt(r.URL.Query().Get("unit"), 10, 64)
	} else if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&q) != nil {
		app.Fail(w, 400, "invalid request")
		return
	}
	pos := q.Action == "sale" && who.Can(q.Unit)
	if (!who.Manages(q.Unit) && !pos) || (q.Action == "reset" && !who.Owner) {
		app.Fail(w, 404, "not found")
		return
	}
	ctx := r.Context()
	if r.Method == http.MethodGet {
		var out []byte
		if err := db.QueryRowContext(ctx, opsSQL, q.Unit).Scan(&out); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 200, json.RawMessage(out))
		return
	}
	if q.Action == "sale" || q.Action == "return" {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			app.Internal(w, err)
			return
		}
		defer tx.Rollback()
		var amount int64
		// A named account for this sale; a return goes back to the account the sale was paid into.
		if q.Action == "sale" {
			_, err = tx.ExecContext(ctx, `SELECT set_config('app.sub',$1,true)`, strconv.FormatInt(q.Sale.Sub, 10))
		} else {
			_, err = tx.ExecContext(ctx, `SELECT set_config('app.sub',coalesce((SELECT sub_id::text FROM sales WHERE id=$1 AND unit_id=$2),''),true)`, q.Ref, q.Unit)
		}
		if err != nil {
			app.Internal(w, err)
			return
		}
		if q.Action == "sale" {
			amount, err = app.Sell(ctx, tx, q.Unit, q.Sale, who.Name, who.Manages(q.Unit))
		} else {
			amount, err = app.Return(ctx, tx, q.Unit, q.Ref, q.ID, q.Value)
		}
		if err == nil {
			_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,actor,detail) VALUES($1,$2,$3)`, q.Unit, who.Name, q.Action+" "+q.Ref+q.Sale.ID)
		}
		if err != nil {
			app.Fail(w, 422, err.Error())
			return
		}
		if err = tx.Commit(); err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 201, map[string]int64{"amount": amount})
		return
	}
	q.Text = strings.TrimSpace(q.Text)
	if q.Action == "chart" || (q.Action == "dip" && q.Mm > 0) {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			app.Internal(w, err)
			return
		}
		defer tx.Rollback()
		if q.Action == "chart" {
			err = saveChart(ctx, tx, q.Unit, q.ID, q.Points)
		} else {
			err = chartDip(ctx, tx, q.Unit, q.ID, q.Mm, q.Text, who.Name)
		}
		if err != nil {
			app.Fail(w, 422, err.Error())
			return
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,actor,detail) VALUES($1,$2,$3)`, q.Unit, who.Name, q.Action+" #"+strconv.FormatInt(q.ID, 10))
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			app.Internal(w, err)
			return
		}
		app.JSON(w, 201, map[string]bool{"ok": true})
		return
	}
	var query string
	var args []any
	switch {
	case q.Action == "dip" && q.Value >= 0: // records variance, never edits book stock
		query, args = `INSERT INTO dips(unit_id,item_id,measured,book,actor) SELECT unit_id,id,$3,stock,$4 FROM items WHERE unit_id=$1 AND id=$2 AND stock IS NOT NULL AND (capacity IS NULL OR $3<=capacity) AND NOT EXISTS(SELECT 1 FROM dip_charts WHERE item_id=$2)`, []any{q.Unit, q.ID, q.Value, who.Name}
	case q.Action == "capacity" && q.Value > 0:
		query, args = `UPDATE items SET capacity=$3 WHERE unit_id=$1 AND id=$2 AND (stock IS NULL OR stock<=$3)`, []any{q.Unit, q.ID, q.Value}
	case q.Action == "reset" && q.Value >= 0 && len(q.Text) >= 3:
		query = `WITH old AS (SELECT id,reading FROM nozzles WHERE unit_id=$1 AND id=$2 FOR UPDATE), u AS (UPDATE nozzles n SET reading=$3 FROM old WHERE n.id=old.id RETURNING old.id,old.reading)
			INSERT INTO meter_resets(unit_id,nozzle_id,old_reading,new_reading,reason,actor) SELECT $1,id,reading,$3,$4,$5 FROM u`
		args = []any{q.Unit, q.ID, q.Value, q.Text, who.Name}
	case q.Action == "attendance":
		if _, err := app.Backdated(q.Day, timeNow()); err != nil || q.Day == "" {
			app.Fail(w, 422, "choose a date within the last 31 days")
			return
		}
		query = `INSERT INTO attendance(unit_id,staff_id,day,status) SELECT unit_id,id,$3,$4 FROM parties WHERE unit_id=$1 AND id=$2 AND type='staff'
			ON CONFLICT(staff_id,day) DO UPDATE SET status=EXCLUDED.status`
		args = []any{q.Unit, q.ID, q.Day, q.Text}
	default:
		app.Fail(w, 422, "check the values and reason")
		return
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		app.Internal(w, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, query, args...)
	var n int64
	if err == nil {
		n, _ = res.RowsAffected()
	}
	if n == 0 {
		app.Fail(w, 422, "not saved: check capacity, stock and selection")
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO audit(unit_id,actor,detail) VALUES($1,$2,$3)`, q.Unit, who.Name, q.Action+" #"+strconv.FormatInt(q.ID, 10)+" "+strconv.FormatInt(q.Value, 10)+" "+q.Text)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		app.Internal(w, err)
		return
	}
	app.JSON(w, 201, map[string]bool{"ok": true})
}

func timeNow() time.Time { return time.Now() }
