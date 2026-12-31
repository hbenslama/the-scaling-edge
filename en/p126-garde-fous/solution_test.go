package guardrails

import (
	"regexp"
	"testing"
)

// Solution to the exercise of entry P126. Statement and explanation:
// solutions/, at the root of the repository.

// An international "+", or the national zero followed by nine digits, separators included.
var phone = regexp.MustCompile(`(?:\+\d{1,3}[ .-]?(?:\(0\))?|\b0)(?:[ .-]?\d){8,10}\b`)

func MaskPhones(s string) string { return phone.ReplaceAllString(s, "[phone]") }

func TestPhones(t *testing.T) {
	const m = "[phone]"
	for in, want := range map[string]string{
		"06 12 34 56 78":         m,
		"06.12.34.56.78":         m,
		"0612345678":             m,
		"+33 6 12 34 56 78":      m,
		"+33 (0)6 12 34 56 78":   m,
		"+1 415-555-0132":        m,
		"ord-81, 2 x 39.50":      "ord-81, 2 x 39.50", // neither order nor price
		"SC-48213, 14/12/2027":   "SC-48213, 14/12/2027",
		"ISBN 978-2-489834-01-7": "ISBN 978-2-489834-01-7",
	} {
		if got := MaskPhones(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
