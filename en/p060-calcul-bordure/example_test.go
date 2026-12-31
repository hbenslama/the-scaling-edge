package edge_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p060-calcul-bordure"
)

func Example() {
	fmt.Println(edge.Handle(edge.Request{Path: "/", Country: "CA"}))
	fmt.Println(edge.Handle(edge.Request{Path: "/api/orders"}))
	a := edge.Handle(edge.Request{Path: "/concerts", Visitor: "v-81"})
	b := edge.Handle(edge.Request{Path: "/concerts", Visitor: "v-81"})
	fmt.Println(a.Variant == b.Variant, a.Origin)
	// Output:
	// {302 /ca  false}
	// {401   false}
	// true true
}
