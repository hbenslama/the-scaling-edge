package saga

import (
	"context"
	"errors"
	"testing"
)

// Solution to the exercise of entry P037. Statement and explanation:
// solutions/, at the root of the repository.

func TestTicketExchange(t *testing.T) {
	seats := map[string]string{"A1": "alice"}
	paid := 40
	run := func(cardOK bool) error {
		put := func(seat, who string) func(context.Context) error {
			return func(context.Context) error {
				if who != "" && seats[seat] != "" && seats[seat] != who {
					return errors.New("seat taken")
				}
				seats[seat] = who
				return nil
			}
		}
		return Run(context.Background(), []Step{
			{Name: "reserve the new seat", Do: put("B7", "alice"), Undo: put("B7", "")},
			{Name: "adjust the payment", Do: func(context.Context) error {
				if !cardOK {
					return errors.New("card declined")
				}
				paid += 15
				return nil
			}, Undo: func(context.Context) error { paid -= 15; return nil }},
			// Release last: while the payment can fail, alice keeps A1.
			{Name: "give the old seat back", Do: put("A1", ""), Undo: put("A1", "alice")},
		}, func(string, string) {})
	}
	if err := run(false); err == nil || seats["A1"] != "alice" || seats["B7"] != "" || paid != 40 {
		t.Fatalf("failure: %v %v %d", err, seats, paid)
	}
	if err := run(true); err != nil || seats["A1"] != "" || seats["B7"] != "alice" || paid != 55 {
		t.Fatalf("success: %v %v %d", err, seats, paid)
	}
}
