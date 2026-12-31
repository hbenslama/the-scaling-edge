package iac

import (
	"fmt"
	"strings"
	"testing"
)

// Solution to the exercise of entry P106. Statement and explanation:
// solutions/, at the root of the repository.

// Protect refuses a plan that deletes a database, except with a written, named waiver.
func Protect(plan []string, waivers map[string]string) error {
	for _, line := range plan {
		name, isDelete := strings.CutPrefix(line, "- delete ")
		if isDelete && strings.HasPrefix(name, "db/") && waivers[name] == "" {
			return fmt.Errorf("iac: deletion of %s refused, no waiver", name)
		}
	}
	return nil
}

func TestDatabasesAreProtected(t *testing.T) {
	have := map[string]Resource{"db/tickets": {"size": "small"}, "vm/test": {"size": "large"}}
	plan := Plan(map[string]Resource{}, have) // a rename also gives "delete then create"
	if len(plan) != 2 {
		t.Fatalf("%q", plan)
	}
	if Protect(plan, nil) == nil {
		t.Fatal("the database should have been protected")
	}
	if err := Protect(plan, map[string]string{"db/tickets": "ADR-031, Lea"}); err != nil {
		t.Fatal(err)
	}
	if err := Protect(Plan(map[string]Resource{"db/tickets": have["db/tickets"]}, have), nil); err != nil {
		t.Fatal("the test machine can go:", err)
	}
}
