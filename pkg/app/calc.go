// Package app holds shared domain logic. Money is paisa, volume is millilitres.
package app

import "errors"

const max = int64(1_000_000_000_000)

type Line struct {
	NozzleID int64 `json:"nozzle_id"`
	Opening  int64 `json:"opening"`
	Closing  int64 `json:"closing"`
	Test     int64 `json:"test"`
	Price    int64 `json:"price"`
	TestNew  int64 `json:"test_new,omitempty"` // test litres drawn after a mid-shift rate change
}

type Entry struct {
	PartyID int64 `json:"party_id"`
	Amount  int64 `json:"amount"`
}

type Sale struct {
	ItemID int64 `json:"item_id"`
	Qty    int64 `json:"qty"`
	Price  int64 `json:"price"`
}

// Move is cash leaving the till that is neither a sale reduction nor an expense.
type Move struct {
	ClientID  string `json:"client_id"`
	Type      string `json:"type"`
	Amount    int64  `json:"amount"`
	ToStaff   int64  `json:"to_staff"`
	Recipient string `json:"recipient_name"`
	BankID    int64  `json:"bank_account_id"`
	Purpose   string `json:"purpose"`
}

// Receipt is a handover counted in by the receiver; Received may be zero.
type Receipt struct {
	MoveID   int64 `json:"move_id"`
	Received int64 `json:"received"`
}

type Input struct {
	ID         string  `json:"id"`
	Unit       int64   `json:"unit"`
	StaffID    int64   `json:"staff_id"`
	Lines      []Line  `json:"lines"`
	Items      []Sale  `json:"items"` // counter sales (lube)
	Float      int64   `json:"float"`
	Digital    int64   `json:"digital"`
	Bank       int64   `json:"bank"`
	BankID     int64   `json:"bank_id"`
	DigitalID  int64   `json:"digital_id"`
	Expense    int64   `json:"expense"`
	Counted    int64   `json:"counted"`
	ShiftType  string  `json:"shift_type"`
	Date       string  `json:"date"`
	Reason     string  `json:"reason"`
	Head       string  `json:"head"` // expense category
	Note       string  `json:"note"` // expense description
	Credits    []Entry `json:"credits"`
	Recoveries []Entry `json:"recoveries"` // cash only
	Payments   []Entry `json:"payments"`   // cash to suppliers
	Moves      []Move    `json:"moves,omitempty"`
	Receipts   []Receipt `json:"receipts,omitempty"`
}

func (in Input) Validate() error {
	if len(in.ID) < 8 || in.Unit <= 0 || in.StaffID <= 0 {
		return errors.New("staff member is required")
	}
	vals := []int64{in.Float, in.Digital, in.Bank, in.Expense, in.Counted}
	seen := map[int64]bool{}
	for _, l := range in.Lines {
		if seen[l.NozzleID] {
			return errors.New("nozzle repeated")
		}
		seen[l.NozzleID] = true
		if l.Closing < l.Opening || l.Test < 0 || l.TestNew < 0 || l.Test+l.TestNew > l.Closing-l.Opening {
			return errors.New("check closing and test readings")
		}
		vals = append(vals, l.Opening, l.Closing)
	}
	for _, s := range in.Items {
		if s.Qty <= 0 || s.Qty > 1_000_000_000 {
			return errors.New("check item quantity")
		}
	}
	for _, list := range [][]Entry{in.Credits, in.Recoveries, in.Payments} {
		for _, e := range list {
			if e.PartyID <= 0 || e.Amount <= 0 {
				return errors.New("choose a name and amount")
			}
			vals = append(vals, e.Amount)
		}
	}
	for _, m := range in.Moves {
		switch m.Type {
		case "handover", "owner_advance", "purchase_advance", "owner_drawing", "bank_deposit":
		default:
			return errors.New("unknown cash movement")
		}
		if m.Amount <= 0 || len(m.ClientID) < 8 {
			return errors.New("check the cash movement")
		}
		vals = append(vals, m.Amount)
	}
	for _, r := range in.Receipts {
		vals = append(vals, r.Received)
	}
	for _, v := range vals {
		if v < 0 || v > max {
			return errors.New("value out of range")
		}
	}
	return nil
}

// Value rounds half-up: millilitres x paisa per litre.
func Value(ml, rate int64) int64 { return (ml*rate + 500) / 1000 }

func Sum(es []Entry) (t int64) {
	for _, e := range es {
		t += e.Amount
	}
	return
}

func Expected(in Input, sales int64) int64 {
	var net int64
	for _, r := range in.Receipts {
		net += r.Received
	}
	for _, m := range in.Moves {
		net -= m.Amount
	}
	return net + in.Float + sales + Sum(in.Recoveries) - Sum(in.Credits) - Sum(in.Payments) - in.Digital - in.Bank - in.Expense
}
