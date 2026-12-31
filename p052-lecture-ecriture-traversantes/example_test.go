package through_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p052-lecture-ecriture-traversantes"
)

func Example() {
	db := map[string]string{"org-7": "Arena Lyon"}
	loads := 0
	c := through.New(
		func(k string) (string, error) { loads++; return db[k], nil },
		func(k, v string) error { db[k] = v; return nil },
	)
	c.Get("org-7")
	c.Put("org-7", "Arena Lyon Métropole")
	v, _ := c.Get("org-7")
	fmt.Println(v, "| base :", db["org-7"], "| chargements :", loads)
	// Output:
	// Arena Lyon Métropole | base : Arena Lyon Métropole | chargements : 1
}
