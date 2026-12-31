// Package silo implements the P091 Silo Isolation pattern from the book
// The Scaling Edge: a customer gets its own stack, in its own account,
// with its own key; nothing is shared with the others.
// Tested companion code: go test -race ./...
package silo

import (
	"fmt"
	"regexp"
)

var slug = regexp.MustCompile(`^[a-z0-9-]{3,30}$`)

type Stack struct {
	Account, Network, Database, Cluster, Key string
	MonthlyFixed                             int // euros, before usage
}

// Provision describes a client's dedicated stack; the infrastructure tool
// (Terraform, CDK) creates it from this plan.
func Provision(tenant, region string) (Stack, error) {
	if !slug.MatchString(tenant) {
		return Stack{}, fmt.Errorf("invalid identifier: %q", tenant)
	}
	p := "scena-" + tenant // ① everything carries the client's name
	return Stack{
		Account:      p,                // ② one cloud account per client
		Network:      p + "-vpc",       // isolated network
		Database:     p + "-db",        // dedicated database
		Cluster:      p + "-" + region, // dedicated compute
		Key:          "alias/" + p,     // ③ its own encryption key
		MonthlyFixed: 1800,             // ④ paid even with no traffic
	}, nil
}
