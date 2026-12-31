package shard_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/en/p043-partitionnement-horizontal"
)

func Example() {
	hosts := make([]string, 32)
	for i := range hosts {
		hosts[i] = fmt.Sprintf("pg-%02d", i)
	}
	m := shard.New(480, hosts) // 15 logical partitions per database
	org := "festival-nord"
	fmt.Println(org, "-> partition", m.ShardOf(org), "on", m.HostOf(org))

	moves := m.Rebalance([]string{"pg-32", "pg-33", "pg-34", "pg-35",
		"pg-36", "pg-37", "pg-38", "pg-39"}) // 32 -> 40 databases
	fmt.Println(len(moves), "partitions moved out of 480")
	fmt.Println(org, "-> partition", m.ShardOf(org), "on", m.HostOf(org))
	// Output:
	// festival-nord -> partition 305 on pg-20
	// 96 partitions moved out of 480
	// festival-nord -> partition 305 on pg-20
}
