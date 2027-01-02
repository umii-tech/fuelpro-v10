package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Snapshot fixes the sale rates at submit time and ignores any rate sent by the client.
func Snapshot(ctx context.Context, tx *sql.Tx, in *Input) error {
	for i := range in.Lines {
		if err := tx.QueryRowContext(ctx, `SELECT i.price FROM nozzles n JOIN items i ON i.id=n.item_id WHERE n.id=$1 AND n.unit_id=$2`, in.Lines[i].NozzleID, in.Unit).Scan(&in.Lines[i].Price); err != nil {
			return errors.New("nozzle not in this business")
		}
	}
	for i := range in.Items {
		if err := tx.QueryRowContext(ctx, `SELECT price FROM items WHERE id=$1 AND unit_id=$2`, in.Items[i].ItemID, in.Unit).Scan(&in.Items[i].Price); err != nil {
			return errors.New("item not in this business")
		}
	}
	return nil
}

// Settle posts a snapshotted shift. Errors are safe to show to the user.
func Settle(ctx context.Context, tx *sql.Tx, in Input, actor string, submitted time.Time) (sales, expected int64, err error) {
	if err = segment(ctx, tx, &in); err != nil {
		return 0, 0, err
	}
	raw, _ := json.Marshal(in)
	var failed error
	run := func(msg, q string, args ...any) {
		if failed != nil {
			return
		}
		res, e := tx.ExecContext(ctx, q, args...)
		if e != nil {
			failed = errors.New(msg)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			failed = errors.New(msg)
		}
	}
	// Serialise settlements per business so credit limits cannot be raced.
	run("business not found", `SELECT 1 FROM units WHERE id=$1 FOR UPDATE`, in.Unit)
	run("already saved, or staff not active here", `INSERT INTO shifts(id,unit_id,staff_id,input,entered_by) SELECT $1,unit_id,id,$4,$5 FROM parties WHERE unit_id=$2 AND id=$3 AND type='staff' AND active ON CONFLICT DO NOTHING`, in.ID, in.Unit, in.StaffID, string(raw), actor)
	run("save failed", `SELECT set_config('app.ref',$1,true)`, in.ID)
	var last sql.NullInt64
	_ = tx.QueryRowContext(ctx, `SELECT counted FROM shifts WHERE unit_id=$1 AND id<>$2 AND reversed_at IS NULL ORDER BY created_at DESC LIMIT 1`, in.Unit, in.ID).Scan(&last)
	sort.Slice(in.Lines, func(i, j int) bool {
		a, b := in.Lines[i], in.Lines[j]
		return a.NozzleID < b.NozzleID || (a.NozzleID == b.NozzleID && a.Opening < b.Opening)
	})
	for _, l := range in.Lines {
		if failed != nil {
			break
		}
		var item int64
		if e := tx.QueryRowContext(ctx, `UPDATE nozzles SET reading=$1 WHERE id=$2 AND unit_id=$3 AND reading=$4 RETURNING item_id`, l.Closing, l.NozzleID, in.Unit, l.Opening).Scan(&item); e != nil {
			failed = errors.New("opening reading changed, enter the shift again")
			break
		}
		sold := l.Closing - l.Opening - l.Test
		run("save failed", `SELECT set_config('app.price',$1::text,true)`, fmt.Sprint(l.Price))
		sales += Value(sold, l.Price)
		if sold > 0 {
			run("sale is larger than stock", `UPDATE items SET stock=stock-$1,sold=sold+$1 WHERE id=$2`, sold, item)
		}
	}
	run("save failed", `SELECT set_config('app.price','',true)`)
	for _, s := range in.Items {
		sales += Value(s.Qty, s.Price)
		run("not enough stock", `UPDATE items SET stock=stock-$1,sold=sold+$1 WHERE id=$2 AND unit_id=$3`, s.Qty, s.ItemID, in.Unit)
	}
	post := func(list []Entry, sign int64, kind, note string) {
		for _, e := range list {
			run("name does not belong to this business", `INSERT INTO ledger(unit_id,party_id,amount,note,shift_ref) SELECT unit_id,id,$3,$5,$6 FROM parties WHERE unit_id=$1 AND id=$2 AND type=$4`, in.Unit, e.PartyID, sign*e.Amount, kind, note, in.ID)
		}
	}
	post(in.Recoveries, -1, "customer", "recovery")
	post(in.Payments, -1, "supplier", "payment")
	post(in.Credits, 1, "customer", "udhaar")
	for _, e := range in.Credits {
		run("credit limit exceeded", `SELECT 1 FROM parties p WHERE id=$1 AND (credit_limit=0 OR credit_limit>=(SELECT coalesce(sum(amount),0) FROM ledger WHERE party_id=p.id))`, e.PartyID)
	}
	expected = Expected(in, sales)
	run("save failed", `UPDATE shifts SET sales=$1,expected=$2,counted=$3 WHERE id=$4`, sales, expected, in.Counted, in.ID)
	if in.Expense > 0 {
		run("save failed", `INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,coalesce(nullif($4,''),'shift expense'),$2,$3)`, in.Unit, in.Expense, in.ID, strings.Trim(in.Head+": "+in.Note, ": "))
	}
	if expected != in.Counted {
		run("save failed", `INSERT INTO expenses(unit_id,category,amount,ref) VALUES($1,'cash short/excess',$2,$3)`, in.Unit, expected-in.Counted, in.ID)
	}
	// Safe receives the counted cash less the float it lent; digital receipts sit in their own account.
	run("save failed", `INSERT INTO money(unit_id,account,amount,note,ref) VALUES($1,'cash',$2,'shift cash',$3)`, in.Unit, in.Counted-in.Float, in.ID)
	// Each receipt goes to the chosen account, which must be this business's own and of the same kind.
	for _, m := range []struct {
		kind       string
		amount, id int64
	}{{"digital", in.Digital, in.DigitalID}, {"bank", in.Bank, in.BankID}} {
		if m.amount > 0 {
			run("the chosen account is not a "+m.kind+" account of this business", `INSERT INTO money(unit_id,account,amount,note,ref,sub_id) SELECT $1,$2::text,$3,'shift '||$2::text,$4,NULLIF($5::int,0)
				WHERE $5::int=0 OR EXISTS(SELECT 1 FROM bank_accounts WHERE id=$5::int AND unit_id=$1 AND type=$2::text)`, in.Unit, m.kind, m.amount, in.ID, m.id)
		}
	}
	// A short receipt stays in transit as disputed. Nothing is charged to any staff ledger here.
	for _, r := range in.Receipts {
		run("handover is not pending for this salesman", `UPDATE cash_moves SET received_amount=$1::bigint,status=CASE WHEN amount=$1::bigint THEN 'confirmed' ELSE 'disputed' END,to_shift=$2,confirmed_by=$3,confirmed_at=now() WHERE id=$4 AND unit_id=$5 AND to_staff=$6 AND type='handover' AND status='pending'`, r.Received, in.ID, actor, r.MoveID, in.Unit, in.StaffID)
		run("save failed", `INSERT INTO audit(unit_id,staff_id,actor,detail) SELECT unit_id,to_staff,$2::text,'Cash movement #'||id||' received Rs '||round(received_amount/100.0,2)||' of Rs '||round(amount/100.0,2) FROM cash_moves WHERE id=$1`, r.MoveID, actor)
		if r.Received > 0 {
			run("save failed", `INSERT INTO money(unit_id,account,amount,note,ref,move_id) VALUES($1,'transit',$2,'handover received',$3,$4)`, in.Unit, -r.Received, in.ID, r.MoveID)
		}
	}
	if HasCashMoves(ctx, tx) {
		run("confirm or dispute the pending handover first", `SELECT 1 WHERE NOT EXISTS(SELECT 1 FROM cash_moves WHERE unit_id=$1 AND to_staff=$2 AND type='handover' AND status='pending')`, in.Unit, in.StaffID)
	} else if len(in.Moves)+len(in.Receipts) > 0 {
		return 0, 0, errors.New("database update pending: run db/023_cashmove.sql")
	}
	account := map[string]string{"handover": "transit", "owner_advance": "advance", "purchase_advance": "advance", "owner_drawing": "drawing", "bank_deposit": "bank"}
	for _, m := range in.Moves {
		if failed != nil {
			break
		}
		var id int64
		if e := tx.QueryRowContext(ctx, `INSERT INTO cash_moves(unit_id,client_id,type,amount,from_staff,to_staff,recipient_name,bank_account_id,from_shift,purpose,created_by) VALUES($1,$2,$3,$4,$5,NULLIF($6::int,0),$7,NULLIF($8::int,0),$9,$10,$11) RETURNING id`, in.Unit, m.ClientID, m.Type, m.Amount, in.StaffID, m.ToStaff, m.Recipient, m.BankID, in.ID, m.Purpose, actor).Scan(&id); e != nil {
			failed = errors.New("cash movement rejected or already saved")
			break
		}
		run("save failed", `INSERT INTO money(unit_id,account,amount,note,ref,move_id,sub_id) VALUES($1,$2,$3,$4,$5,$6,NULLIF($7::int,0))`, in.Unit, account[m.Type], m.Amount, m.Type, in.ID, id, m.BankID)
	}
	shiftType := in.ShiftType
	if shiftType == "" {
		shiftType = "morning"
	}
	run("invalid shift type", `UPDATE shifts SET shift_type=$1 WHERE id=$2`, shiftType, in.ID)
	old, dateErr := Backdated(in.Date, submitted)
	if dateErr != nil {
		return 0, 0, dateErr
	}
	// A shift approved a day later still belongs to its own date.
	if !old && failed == nil && in.Date != "" && in.Date != time.Now().In(karachi).Format(time.DateOnly) {
		for _, q := range []string{`shifts SET created_at=$1 WHERE id=$2`, `ledger SET created_at=$1 WHERE shift_ref=$2`, `expenses SET created_at=$1 WHERE ref=$2`, `money SET created_at=$1 WHERE ref=$2`, `movements SET created_at=$1 WHERE ref=$2`} {
			if _, e := tx.ExecContext(ctx, `UPDATE `+q, in.Date+" 12:00:00+05", in.ID); e != nil {
				failed = errors.New("save failed")
				break
			}
		}
	}
	if old && failed == nil {
		// Old sales must not be priced at a newer rate.
		var changed bool
		if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM rate_history WHERE unit_id=$1 AND (created_at AT TIME ZONE 'Asia/Karachi')::date>$2::date)`, in.Unit, in.Date).Scan(&changed); e != nil || changed {
			return 0, 0, errors.New("rate changed after that date, this shift cannot be backdated")
		}
		for _, q := range []string{`shifts SET created_at=$1 WHERE id=$2`, `ledger SET created_at=$1 WHERE shift_ref=$2`, `expenses SET created_at=$1 WHERE ref=$2`, `money SET created_at=$1 WHERE ref=$2`, `movements SET created_at=$1 WHERE ref=$2`} {
			if _, e := tx.ExecContext(ctx, `UPDATE `+q, in.Date+" 12:00:00+05", in.ID); e != nil && failed == nil {
				failed = errors.New("save failed")
			}
		}
	}
	note := fmt.Sprintf("Shift settled: sales Rs %.2f, variance Rs %.2f", float64(sales)/100, float64(in.Counted-expected)/100)
	if last.Valid && last.Int64 != in.Float {
		note += fmt.Sprintf(". Float Rs %.2f differs from last counted Rs %.2f", float64(in.Float)/100, float64(last.Int64)/100)
	}
	run("save failed", `INSERT INTO audit(unit_id,staff_id,actor,detail) VALUES($1,$2,$3,$4)`, in.Unit, in.StaffID, actor, note)
	return sales, expected, failed
}
