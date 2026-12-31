package iac

import (
	"fmt"
	"strings"
	"testing"
)

// Corrigé de l'exercice de la fiche P106. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Protect refuse un plan qui supprime une base, sauf dérogation écrite et nominative.
func Protect(plan []string, waivers map[string]string) error {
	for _, line := range plan {
		name, isDelete := strings.CutPrefix(line, "- supprimer ")
		if isDelete && strings.HasPrefix(name, "db/") && waivers[name] == "" {
			return fmt.Errorf("iac: suppression de %s refusée, aucune dérogation", name)
		}
	}
	return nil
}

func TestDatabasesAreProtected(t *testing.T) {
	have := map[string]Resource{"db/tickets": {"size": "small"}, "vm/test": {"size": "large"}}
	plan := Plan(map[string]Resource{}, have) // un renommage donne aussi « supprimer puis créer »
	if len(plan) != 2 {
		t.Fatalf("%q", plan)
	}
	if Protect(plan, nil) == nil {
		t.Fatal("la base devait être protégée")
	}
	if err := Protect(plan, map[string]string{"db/tickets": "ADR-031, Lea"}); err != nil {
		t.Fatal(err)
	}
	if err := Protect(Plan(map[string]Resource{"db/tickets": have["db/tickets"]}, have), nil); err != nil {
		t.Fatal("la machine de test, elle, peut partir:", err)
	}
}
