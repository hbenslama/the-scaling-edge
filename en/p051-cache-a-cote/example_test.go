package cacheaside_test

import (
	"fmt"
	"time"

	ca "github.com/hbenslama/the-scaling-edge/en/p051-cache-a-cote"
)

type mapDB map[string]string

func (m mapDB) Load(id string) (string, error) { return m[id], nil }
func (m mapDB) Save(id, v string) error        { m[id] = v; return nil }

func Example() {
	db := mapDB{"e42": "Jazz à Vienne, 412 seats"}
	s := ca.New(db, 30*time.Second)
	for range 10_000 {
		s.Get("e42")
	}
	fmt.Println("10000 reads,", s.Loads, "from the database")

	s.Update("e42", "Jazz à Vienne, sold out")
	v, _ := s.Get("e42")
	fmt.Println(v, "|", s.Loads, "from the database")
	// Output:
	// 10000 reads, 1 from the database
	// Jazz à Vienne, sold out | 2 from the database
}
