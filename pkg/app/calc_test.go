package app

import "testing"

func TestExpected(t *testing.T) {
	in := Input{Float: 1000000, Digital: 3000000, Expense: 350000,
		Credits: []Entry{{1, 5000000}}, Recoveries: []Entry{{2, 2000000}}}
	sales := Value(1190000, 25000) + 400000
	if got := Expected(in, sales); got != 24800000 {
		t.Fatalf("got %d", got)
	}
}

func TestExpectedCashMoves(t *testing.T) {
	night := Input{Moves: []Move{{Type: "handover", Amount: 8000000}}}
	if got := Expected(night, 15000000); got != 7000000 {
		t.Fatalf("night: %d", got)
	}
	for received, want := range map[int64]int64{8000000: 3000000, 7500000: 2500000} {
		day := Input{Receipts: []Receipt{{MoveID: 1, Received: received}}, Moves: []Move{{Type: "owner_advance", Amount: 10000000}}}
		if got := Expected(day, 5000000); got != want {
			t.Fatalf("morning: %d, want %d", got, want)
		}
	}
}
