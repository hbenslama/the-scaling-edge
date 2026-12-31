package zerotrust_test

import (
	"fmt"

	zerotrust "github.com/hbenslama/the-scaling-edge/p081-zero-confiance"
)

// Scena : la politique du back-office de remboursement.
func ExampleDecide() {
	rules := []zerotrust.Rule{
		{Method: "POST", Prefix: "/refunds", Role: "support",
			Managed: true, MFA: true},
		{Method: "GET", Prefix: "/orders", Role: "support"},
	}
	agent := zerotrust.Claims{Subject: "agent-42", Roles: []string{"support"}}
	agent.Device = "unmanaged" // ordinateur personnel, sans double facteur

	fmt.Println(zerotrust.Decide(rules, agent, "GET", "/orders/981"))
	fmt.Println(zerotrust.Decide(rules, agent, "POST", "/refunds/981"))
	agent.Device, agent.MFA = "managed", true // poste de l'entreprise
	fmt.Println(zerotrust.Decide(rules, agent, "POST", "/refunds/981"))
	fmt.Println(zerotrust.Decide(rules, agent, "DELETE", "/orders/981"))
	// Output:
	// {true GET /orders}
	// {false appareil non géré}
	// {true POST /refunds}
	// {false aucune règle}
}
