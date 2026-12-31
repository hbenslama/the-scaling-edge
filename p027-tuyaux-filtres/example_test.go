package pipeline_test

import (
	"fmt"
	"sort"

	p "github.com/hbenslama/the-scaling-edge/p027-tuyaux-filtres"
)

type ticket struct{ Order, PDF, URL string }

func Example() {
	orders := p.Source("cmd-81", "cmd-82", "cmd-83")
	valid := p.Stage(orders, 1, func(o string) ticket {
		return ticket{Order: o}
	})
	rendered := p.Stage(valid, 4, func(t ticket) ticket { // lent : 4
		t.PDF = t.Order + ".pdf"
		return t
	})
	stored := p.Stage(rendered, 2, func(t ticket) ticket {
		t.URL = "s3://billets/" + t.PDF
		return t
	})
	var urls []string
	for t := range stored {
		urls = append(urls, t.URL)
	}
	sort.Strings(urls) // les étapes parallèles ne gardent pas l'ordre
	for _, u := range urls {
		fmt.Println(u)
	}
	// Output:
	// s3://billets/cmd-81.pdf
	// s3://billets/cmd-82.pdf
	// s3://billets/cmd-83.pdf
}
