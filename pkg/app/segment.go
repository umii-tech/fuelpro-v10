package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// segment splits each nozzle line at the meter readings of approved rate changes. The split
// follows the reading taken at the pump, not the time of approval. A missing, unapproved or
// impossible reading stops the posting.
func segment(ctx context.Context, tx *sql.Tx, in *Input) error {
	var out []Line
	for _, l := range in.Lines {
		var waiting string
		err := tx.QueryRowContext(ctx, `SELECT c.status FROM rate_changes c JOIN nozzles n ON n.item_id=c.item_id WHERE n.id=$1 AND n.unit_id=$2 AND (c.status='read' OR (c.status='scheduled' AND c.effective_at<=now())) LIMIT 1`, l.NozzleID, in.Unit).Scan(&waiting)
		if err == nil && waiting == "read" {
			return errors.New("rate change reading is waiting for the owner's approval")
		} else if err == nil {
			return errors.New("rate change reading is missing: enter it before posting")
		} else if err != sql.ErrNoRows {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT c.id,r.reading,c.old_price,c.new_price FROM rate_readings r JOIN rate_changes c ON c.id=r.change_id WHERE r.nozzle_id=$1 AND c.unit_id=$2 AND c.status='approved' AND r.shift_id IS NULL ORDER BY r.reading,c.id`, l.NozzleID, in.Unit)
		if err != nil {
			return err
		}
		type cut struct{ id, at, old, new int64 }
		var cuts []cut
		for rows.Next() {
			var c cut
			if err = rows.Scan(&c.id, &c.at, &c.old, &c.new); err != nil {
				rows.Close()
				return err
			}
			cuts = append(cuts, c)
		}
		rows.Close()
		part := l
		part.Test, part.TestNew = l.Test, 0
		for _, c := range cuts {
			if c.at < part.Opening || c.at > l.Closing {
				return errors.New("the rate change reading is outside this shift's opening and closing readings")
			}
			first := part
			first.Closing, first.Price = c.at, c.old
			// Test litres that do not fit before the change move to the next part.
			carry := first.Test - (first.Closing - first.Opening)
			if carry < 0 {
				carry = 0
			}
			first.Test -= carry
			out = append(out, first)
			part.Opening, part.Price, part.Test = c.at, c.new, carry
			if _, err = tx.ExecContext(ctx, `UPDATE rate_readings SET shift_id=$1 WHERE change_id=$2 AND nozzle_id=$3`, in.ID, c.id, l.NozzleID); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO rate_audit(unit_id,change_id,actor,detail) VALUES($1,$2,'system',$3)`, in.Unit, c.id,
				fmt.Sprintf("Shift %s staff %d nozzle %d: old rate %d ml, new rate from reading %d to %d", in.ID, in.StaffID, l.NozzleID, c.at-first.Opening-first.Test, c.at, l.Closing)); err != nil {
				return err
			}
		}
		part.Test += l.TestNew
		out = append(out, part)
		for _, p := range out {
			if p.NozzleID == l.NozzleID && p.Test > p.Closing-p.Opening {
				return errors.New("test litres are more than the litres of that rate")
			}
		}
	}
	in.Lines = out
	return nil
}
