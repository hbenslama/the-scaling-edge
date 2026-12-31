package pipeline_test

import (
	"fmt"
	"sort"

	p "github.com/hbenslama/the-scaling-edge/en/p027-tuyaux-filtres"
)

type ticket struct{ Order, PDF, URL string }

func Example() {
	orders := p.Source("ord-81", "ord-82", "ord-83")
	valid := p.Stage(orders, 1, func(o string) ticket {
		return ticket{Order: o}
	})
	rendered := p.Stage(valid, 4, func(t ticket) ticket { // slow: 4
		t.PDF = t.Order + ".pdf"
		return t
	})
	stored := p.Stage(rendered, 2, func(t ticket) ticket {
		t.URL = "s3://tickets/" + t.PDF
		return t
	})
	var urls []string
	for t := range stored {
		urls = append(urls, t.URL)
	}
	sort.Strings(urls) // parallel stages do not keep order
	for _, u := range urls {
		fmt.Println(u)
	}
	// Output:
	// s3://tickets/ord-81.pdf
	// s3://tickets/ord-82.pdf
	// s3://tickets/ord-83.pdf
}
