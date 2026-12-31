package schema_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p040-registre-schemas"
)

func Example() {
	r := schema.NewRegistry()
	v1 := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"}}
	fmt.Println(r.Register("order.paid", v1))

	// Canada is coming: a currency is needed.
	bad := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"},
		"currency": {Type: "string"}}
	fmt.Println(r.Register("order.paid", bad))

	good := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"},
		"currency": {Type: "string", HasDefault: true}} // default: EUR
	fmt.Println(r.Register("order.paid", good))
	// Output:
	// 1 <nil>
	// 0 order.paid v2 rejected: field "currency" added without a default
	// 2 <nil>
}
