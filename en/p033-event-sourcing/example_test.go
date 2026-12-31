package es_test

import (
	"fmt"
	"time"

	es "github.com/hbenslama/the-scaling-edge/en/p033-event-sourcing"
)

func Example() {
	st := es.NewStore()
	t0 := time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)
	st.Append("jazz-0312", 0, es.Event{Kind: "opened", Seats: 800, At: t0})

	reserve := func(seats int, ref string, at time.Time) {
		s := es.Fold(st.Load("jazz-0312"), time.Time{})
		e, err := es.Reserve(s, seats, ref, at)
		if err == nil {
			err = st.Append("jazz-0312", s.Version, e)
		}
		fmt.Println(ref, err)
	}
	reserve(4, "ord-81", t0.Add(time.Minute))
	reserve(900, "ord-82", t0.Add(2*time.Minute))
	st.Append("jazz-0312", 2, es.Event{Kind: "cancelled", Seats: 4,
		Ref: "ord-81", At: t0.Add(time.Hour)})

	now := es.Fold(st.Load("jazz-0312"), time.Time{})
	then := es.Fold(st.Load("jazz-0312"), t0.Add(30*time.Minute))
	fmt.Println("now:", now.Reserved, "reserved")
	fmt.Println("at 10:30:", then.Reserved, "reserved")
	// Output:
	// ord-81 <nil>
	// ord-82 es: not enough seats: 900 requested, 796 free
	// now: 0 reserved
	// at 10:30: 4 reserved
}
