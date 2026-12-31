package activeactive_test

import (
	"fmt"

	aa "github.com/hbenslama/the-scaling-edge/p073-actif-actif"
)

func Example() {
	r := aa.New("eu-west-3", "ca-central-1", "us-east-1")
	r.Attach("alice", "eu-west-3")
	r.Attach("bruno", "eu-west-3")
	r.Attach("chloe", "ca-central-1")

	read, _ := r.Route("alice", "ca-central-1", false)
	write, _ := r.Route("alice", "ca-central-1", true)
	fmt.Println("alice à Montréal : lit", read, "| écrit", write)

	moved := r.Evacuate("eu-west-3")
	a, _ := r.Route("alice", "ca-central-1", true)
	b, _ := r.Route("bruno", "ca-central-1", true)
	fmt.Println("évacués :", moved, "| alice :", a, "| bruno :", b)
	// Output:
	// alice à Montréal : lit ca-central-1 | écrit eu-west-3
	// évacués : 2 | alice : ca-central-1 | bruno : us-east-1
}
