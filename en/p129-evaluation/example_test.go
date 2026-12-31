package evaluation_test

import (
	"fmt"
	"strings"

	"github.com/hbenslama/the-scaling-edge/en/p129-evaluation"
)

func Example() {
	cases := []evaluation.Case{
		{Question: "Show postponed: refund?",
			MustHave: []string{"thirty days", "[1]"},
			MustNot:  []string{"90 days"}, Critical: true},
		{Question: "Door opening time?",
			MustHave: []string{"one hour before"}},
		{Question: "Wheelchair seats?",
			MustHave: []string{"booking"}},
		{Question: "What will the weather be on Saturday?",
			MustHave: []string{"do not know"}},
	}
	v1 := func(q string) string { // prompt in production
		switch {
		case strings.HasPrefix(q, "Show"):
			return "Yes, within thirty days of the announcement [1]."
		case strings.HasPrefix(q, "Door"):
			return "The doors open one hour before the show [1]."
		case strings.HasPrefix(q, "Wheel"):
			return "Yes, to be requested when booking [1]."
		}
		return "I do not know, this is outside my documents."
	}
	v2 := func(q string) string { // "warmer" prompt
		if strings.HasPrefix(q, "Show") {
			return "Of course! You have 90 days to ask."
		}
		return v1(q)
	}
	base, _ := evaluation.Run(cases, v1)
	cand, crit := evaluation.Run(cases, v2)
	fmt.Printf("v1 %.0f%%, v2 %.0f%%\n", 100*base, 100*cand)
	fmt.Println(evaluation.Gate(base, cand, crit, 0.02))
	// Output:
	// v1 100%, v2 75%
	// blocked: critical case failing: "Show postponed: refund?"
}
