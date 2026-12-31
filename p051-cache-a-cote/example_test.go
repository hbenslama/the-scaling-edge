package cacheaside_test

import (
	"fmt"
	"time"

	ca "github.com/hbenslama/the-scaling-edge/p051-cache-a-cote"
)

type mapDB map[string]string

func (m mapDB) Load(id string) (string, error) { return m[id], nil }
func (m mapDB) Save(id, v string) error        { m[id] = v; return nil }

func Example() {
	db := mapDB{"e42": "Jazz à Vienne, 412 places"}
	s := ca.New(db, 30*time.Second)
	for range 10_000 {
		s.Get("e42")
	}
	fmt.Println("10000 lectures,", s.Loads, "en base")

	s.Update("e42", "Jazz à Vienne, complet")
	v, _ := s.Get("e42")
	fmt.Println(v, "|", s.Loads, "en base")
	// Output:
	// 10000 lectures, 1 en base
	// Jazz à Vienne, complet | 2 en base
}
