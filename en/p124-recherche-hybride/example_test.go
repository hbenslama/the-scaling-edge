package hybrid_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p124-recherche-hybride"
)

func Example() {
	docs := []hybrid.Doc{
		{"tc-7", "Refund available within thirty days " +
			"of the postponement announcement."},
		{"faq-cancellation", "If the show is canceled, the " +
			"refund is automatic."},
		{"order-SC-48213", "Order SC-48213: two seats, " +
			"concert of December 14, status paid."},
		{"faq-access", "Seats reserved for people with reduced mobility."},
	}
	q := "refund order SC-48213"
	lex := hybrid.BM25(docs, q)
	// Vector ranking given by an embedding model: it grasps the
	// meaning, but an order number tells it almost nothing.
	vec := []string{"faq-cancellation", "tc-7", "faq-access",
		"order-SC-48213"}
	fmt.Println("lexical   :", lex)
	fmt.Println("vector    :", vec)
	fmt.Println("hybrid    :", hybrid.RRF(60, lex, vec))
	// Output:
	// lexical   : [order-SC-48213 faq-cancellation tc-7]
	// vector    : [faq-cancellation tc-7 faq-access order-SC-48213]
	// hybrid    : [faq-cancellation order-SC-48213 tc-7 faq-access]
}
