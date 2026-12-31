package onboarding

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
)

// Solution to the exercise of entry P098. Statement and explanation:
// solutions/, at the root of the repository.

// Offboard deletes a customer in the reverse order of its creation, resumable,
// then rereads every store before issuing the certificate.
func Offboard(tenant string, steps []Step, j Journal, left func(tenant string) []string) (string, error) {
	if err := Run(tenant, steps, j); err != nil {
		return "", err
	}
	if rest := left(tenant); len(rest) > 0 {
		return "", fmt.Errorf("%s: still there: %v", tenant, rest)
	}
	return "deleted: " + tenant, nil
}

func TestOffboarding(t *testing.T) {
	stores := map[string]bool{"access": true, "files": true, "rows": true, "backup": true}
	drop := func(name string) Step {
		return Step{Name: name, Do: func(string) error {
			if !stores[name] {
				return errors.New("deleted twice: " + name)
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
		t.Fatal("the failure must surface")
	}
	if _, err := Offboard("lyon", steps, j, left); err == nil {
		t.Fatal("the backup remains: no certificate")
	}
	if cert, err := Offboard("lyon", append(steps, drop("backup")), j, left); err != nil || cert == "" {
		t.Fatal(cert, err)
	}
}
