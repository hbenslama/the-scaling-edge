package rag_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p123-rag"
)

func Example() {
	ix := &rag.Index{Embed: toyEmbed}
	ix.Add(rag.Split("T&C art. 7",
		"If the show is postponed, the ticket remains valid for "+
			"the new date. A refund is available on request "+
			"within thirty days of the postponement announcement.", 20, 5)...)
	ix.Add(rag.Split("Access FAQ",
		"The venues have seats reserved for people with "+
			"reduced mobility, to be requested when booking.", 20, 5)...)
	ix.Add(rag.Split("FAQ opening hours",
		"The doors open one hour before the start of the show.",
		20, 5)...)

	q := "Can I get a refund if the show is postponed?"
	hits := ix.Search(q, 2, 0.15)
	for _, h := range hits {
		fmt.Println("passage:", h.Source, "|", h.Text)
	}
	prompt := rag.BuildPrompt(q, hits, 200)
	fmt.Println("prompt:", len(prompt), "characters")
	answer := "Yes: on request, within thirty days of the announcement [1]."
	fmt.Println("grounded:", rag.Grounded(answer, len(hits)))
	fmt.Println("grounded:", rag.Grounded("Yes, within 90 days [4].", len(hits)))
	// Output:
	// passage: T&C art. 7 | If the show is postponed, the ticket remains valid for the new date. A refund is available on request within
	// passage: T&C art. 7 | is available on request within thirty days of the postponement announcement.
	// prompt: 394 characters
	// grounded: true
	// grounded: false
}
