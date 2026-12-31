// Package silo implémente le pattern P091 Isolation en silo du livre
// The Scaling Edge : un client reçoit sa propre pile, dans son propre
// compte, avec sa propre clé ; rien n'est partagé avec les autres.
// Code compagnon testé : go test -race ./...
package silo

import (
	"fmt"
	"regexp"
)

var slug = regexp.MustCompile(`^[a-z0-9-]{3,30}$`)

type Stack struct {
	Account, Network, Database, Cluster, Key string
	MonthlyFixed                             int // euros, avant usage
}

// Provision décrit la pile dédiée d'un client ; l'outil d'infrastructure
// (Terraform, CDK) la crée à partir de ce plan.
func Provision(tenant, region string) (Stack, error) {
	if !slug.MatchString(tenant) {
		return Stack{}, fmt.Errorf("identifiant invalide : %q", tenant)
	}
	p := "scena-" + tenant // ① tout porte le nom du client
	return Stack{
		Account:      p,                // ② un compte cloud par client
		Network:      p + "-vpc",       // réseau isolé
		Database:     p + "-db",        // base dédiée
		Cluster:      p + "-" + region, // calcul dédié
		Key:          "alias/" + p,     // ③ sa propre clé de chiffrement
		MonthlyFixed: 1800,             // ④ payé même sans trafic
	}, nil
}
