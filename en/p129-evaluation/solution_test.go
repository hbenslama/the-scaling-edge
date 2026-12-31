package evaluation

import "testing"

// Solution to the exercise of entry P129. Statement and explanation:
// solutions/, at the root of the repository.

func TestComplaintsBecomeCases(t *testing.T) {
	cases := []Case{
		// 1. "I was promised 90 days": commits the company, hence critical.
		{Question: "refund?", MustHave: []string{"30 days"}, MustNot: []string{"90 days"}, Critical: true},
		// 2. "The assistant made up a car park".
		{Question: "parking?", MustHave: []string{"don't know"}, MustNot: []string{"free parking"}},
		// 3. "It gave me the time of another evening".
		{Question: "doors on the 14th?", MustHave: []string{"7 pm", "14"}},
	}
	before := map[string]string{"refund?": "You have 90 days.", "parking?": "Free parking on site!", "doors on the 14th?": "At 6 pm."}
	after := map[string]string{"refund?": "Within 30 days [1].", "parking?": "I don't know.", "doors on the 14th?": "At 7 pm on the 14th [2]."}
	ask := func(m map[string]string) func(string) string { return func(q string) string { return m[q] } }
	old, crit := Run(cases, ask(before))
	if old != 0 || len(crit) != 1 {
		t.Fatalf("the three complaints must be reproduced: %v %v", old, crit)
	}
	fixed, crit := Run(cases, ask(after))
	if err := Gate(old, fixed, crit, 0.02); err != nil || fixed != 1 {
		t.Fatal(fixed, err)
	}
}
