package es_test

import (
	"fmt"
	"time"

	es "github.com/hbenslama/the-scaling-edge/p033-event-sourcing"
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
	reserve(4, "cmd-81", t0.Add(time.Minute))
	reserve(900, "cmd-82", t0.Add(2*time.Minute))
	st.Append("jazz-0312", 2, es.Event{Kind: "cancelled", Seats: 4,
		Ref: "cmd-81", At: t0.Add(time.Hour)})

	now := es.Fold(st.Load("jazz-0312"), time.Time{})
	then := es.Fold(st.Load("jazz-0312"), t0.Add(30*time.Minute))
	fmt.Println("maintenant :", now.Reserved, "réservées")
	fmt.Println("à 10 h 30 :", then.Reserved, "réservées")
	// Output:
	// cmd-81 <nil>
	// cmd-82 es: plus assez de places : 900 demandées, 796 libres
	// maintenant : 0 réservées
	// à 10 h 30 : 4 réservées
}
