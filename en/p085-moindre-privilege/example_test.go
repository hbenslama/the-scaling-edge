package leastpriv_test

import (
	"fmt"

	lp "github.com/hbenslama/the-scaling-edge/en/p085-moindre-privilege"
)

func Example() {
	refunds := []lp.Statement{
		{Allow: true, Actions: []string{"s3:GetObject"},
			Resources: []string{"tickets/*"}},
		{Allow: false, Actions: []string{"s3:*"},
			Resources: []string{"tickets/archives-*"}},
	}
	fmt.Println(lp.Allowed(refunds, "s3:GetObject", "tickets/ord-81.pdf"))
	fmt.Println(lp.Allowed(refunds, "s3:ListBucket", "tickets"))
	fmt.Println(lp.Allowed(refunds, "s3:GetObject", "tickets/archives-2025"))
	fmt.Println(lp.Unused(
		[]string{"s3:GetObject", "s3:PutObject", "sqs:SendMessage"},
		map[string]bool{"s3:GetObject": true}))
	// Output:
	// true
	// false
	// false
	// [s3:PutObject sqs:SendMessage]
}
