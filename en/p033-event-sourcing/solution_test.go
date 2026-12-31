package es

import (
	"testing"
	"time"
)

// Solution to the exercise of entry P033. Statement and explanation:
// solutions/, at the root of the repository.

// Snapshots keeps the state every Every events.
type Snapshots struct {
	Every int
	last  map[string]Show
	Read  int // events reread by the last Load
}

func (s *Snapshots) Load(st *Store, id string) Show {
	show := s.last[id]
	tail := st.Load(id)[show.Version:] // in a database: WHERE version > $1
	s.Read = len(tail)
	for _, e := range tail {
		show = show.Apply(e)
		if show.Version%s.Every == 0 {
			s.last[id] = show
		}
	}
	return show
}

func TestLoadRestartsFromTheSnapshot(t *testing.T) {
	st := NewStore()
	st.Append("s1", 0, Event{Kind: "opened", Seats: 1000})
	for v := 1; v < 250; v++ {
		if err := st.Append("s1", v, Event{Kind: "reserved", Seats: 1}); err != nil {
			t.Fatal(err)
		}
	}
	s := &Snapshots{Every: 100, last: map[string]Show{}}
	if got := s.Load(st, "s1"); got != Fold(st.Load("s1"), time.Time{}) || s.Read != 250 {
		t.Fatalf("%+v, %d", got, s.Read)
	}
	if got := s.Load(st, "s1"); got.Reserved != 249 || got.Version != 250 || s.Read != 50 {
		t.Fatalf("%+v, %d reread instead of 50", got, s.Read)
	}
}
