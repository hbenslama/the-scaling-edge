package schema_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p040-registre-schemas"
)

func Example() {
	r := schema.NewRegistry()
	v1 := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"}}
	fmt.Println(r.Register("order.paid", v1))

	// Le Canada arrive : une devise est nécessaire.
	bad := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"},
		"currency": {Type: "string"}}
	fmt.Println(r.Register("order.paid", bad))

	good := schema.Schema{"order": {Type: "string"}, "amount": {Type: "int"},
		"currency": {Type: "string", HasDefault: true}} // défaut : EUR
	fmt.Println(r.Register("order.paid", good))
	// Output:
	// 1 <nil>
	// 0 order.paid v2 refusé : champ "currency" ajouté sans valeur par défaut
	// 2 <nil>
}
