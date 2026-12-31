package rls_test

import (
	"context"
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p096-securite-ligne"
)

func Example() {
	var db rls.Store
	lyon := rls.WithTenant(context.Background(), "lyon")
	paris := rls.WithTenant(context.Background(), "paris")

	db.Insert(lyon, rls.Order{ID: "ord-1", Amount: 90})
	db.Insert(lyon, rls.Order{ID: "ord-2", Amount: 45})
	db.Insert(paris, rls.Order{ID: "ord-3", Amount: 300})

	// The developer "forgets" the filter: the database applies it anyway.
	rows, _ := db.List(lyon)
	fmt.Println("lyon sees", len(rows), "orders")

	err := db.Insert(lyon, rls.Order{Tenant: "paris", ID: "ord-4"})
	fmt.Println("write into paris:", err)

	_, err = db.List(context.Background()) // a job without a customer context
	fmt.Println("without a customer:", err)
	// Output:
	// lyon sees 2 orders
	// write into paris: row of another customer
	// without a customer: no customer in the context
}
