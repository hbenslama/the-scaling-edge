package versioning

import (
	"errors"
	"testing"
)

// Corrigé de l'exercice de la fiche P020. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Upgrade : la rupture vue à l'entrée. Avant la version, on complète ; après, on exige.
func Upgrade(body map[string]any, pinned, defaultCurrency string) error {
	if _, ok := body["currency"]; ok {
		return nil
	}
	if pinned < "2027-02-01" { // date de « currency obligatoire »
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
		t.Fatal("un client récent doit envoyer la devise")
	}
	cad := map[string]any{"amount": 3950, "currency": "CAD"}
	if err := Upgrade(cad, "2026-09-15", "EUR"); err != nil || cad["currency"] != "CAD" {
		t.Fatalf("%v %v", cad, err)
	}
}
