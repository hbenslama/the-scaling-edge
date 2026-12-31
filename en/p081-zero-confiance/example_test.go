package zerotrust_test

import (
	"fmt"

	zerotrust "github.com/hbenslama/the-scaling-edge/en/p081-zero-confiance"
)

// Scena: the refund back office policy.
func ExampleDecide() {
	rules := []zerotrust.Rule{
		{Method: "POST", Prefix: "/refunds", Role: "support",
			Managed: true, MFA: true},
		{Method: "GET", Prefix: "/orders", Role: "support"},
	}
	agent := zerotrust.Claims{Subject: "agent-42", Roles: []string{"support"}}
	agent.Device = "unmanaged" // personal computer, no MFA

	fmt.Println(zerotrust.Decide(rules, agent, "GET", "/orders/981"))
	fmt.Println(zerotrust.Decide(rules, agent, "POST", "/refunds/981"))
	agent.Device, agent.MFA = "managed", true // company workstation
	fmt.Println(zerotrust.Decide(rules, agent, "POST", "/refunds/981"))
	fmt.Println(zerotrust.Decide(rules, agent, "DELETE", "/orders/981"))
	// Output:
	// {true GET /orders}
	// {false unmanaged device}
	// {true POST /refunds}
	// {false no rule}
}
