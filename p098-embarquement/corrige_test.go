package onboarding

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// Corrigé de l'exercice de la fiche P098. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Offboard supprime un client dans l'ordre inverse de sa création, reprise comprise,
// puis relit chaque magasin avant de délivrer le certificat.
func Offboard(tenant string, steps []Step, j Journal, left func(tenant string) []string) (string, error) {
	if err := Run(tenant, steps, j); err != nil {
		return "", err
	}
	if rest := left(tenant); len(rest) > 0 {
		return "", fmt.Errorf("%s: il reste: %v", tenant, rest)
	}
	return "supprimé: " + tenant, nil
}

func TestOffboarding(t *testing.T) {
	stores := map[string]bool{"access": true, "files": true, "rows": true, "backup": true}
	drop := func(name string) Step {
		return Step{Name: name, Do: func(string) error {
			if !stores[name] {
				return errors.New("supprimé deux fois: " + name)
			}
			delete(stores, name)
			return nil
		}}
	}
	broken := true
	steps := []Step{drop("access"), drop("files"), {Name: "rows", Do: func(string) error {
		if broken {
			broken = false
			return errors.New("timeout")
		}
		delete(stores, "rows")
		return nil
	}}}
	left := func(string) []string { return slices.Sorted(maps.Keys(stores)) }
	j := Journal{}
	if _, err := Offboard("lyon", steps, j, left); err == nil {
		t.Fatal("l'échec doit remonter")
	}
	if _, err := Offboard("lyon", steps, j, left); err == nil {
		t.Fatal("la sauvegarde reste : pas de certificat")
	}
	if cert, err := Offboard("lyon", append(steps, drop("backup")), j, left); err != nil || cert == "" {
		t.Fatal(cert, err)
	}
}
