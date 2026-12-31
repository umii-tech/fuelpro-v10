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
