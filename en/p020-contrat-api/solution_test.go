package versioning

import (
	"errors"
	"testing"
)

// Solution to the exercise of entry P020. Statement and explanation:
// solutions/, at the root of the repository.

// Upgrade : the break seen on the way in. Before the version, fill in; after, require.
func Upgrade(body map[string]any, pinned, defaultCurrency string) error {
	if _, ok := body["currency"]; ok {
		return nil
	}
	if pinned < "2027-02-01" { // date of "currency required"
		body["currency"] = defaultCurrency
		return nil
	}
	return errors.New("currency: required since 2027-02-01")
}

func TestCurrencyBecomesRequired(t *testing.T) {
	old := map[string]any{"amount": 3950}
	if err := Upgrade(old, "2026-09-15", "EUR"); err != nil || old["currency"] != "EUR" {
		t.Fatalf("%v %v", old, err)
	}
	if err := Upgrade(map[string]any{"amount": 3950}, "2027-02-01", "EUR"); err == nil {
		t.Fatal("a recent client must send the currency")
	}
	cad := map[string]any{"amount": 3950, "currency": "CAD"}
	if err := Upgrade(cad, "2026-09-15", "EUR"); err != nil || cad["currency"] != "CAD" {
		t.Fatalf("%v %v", cad, err)
	}
}
