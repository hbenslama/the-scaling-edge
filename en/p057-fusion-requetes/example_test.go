package flight_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hbenslama/the-scaling-edge/en/p057-fusion-requetes"
)

func Example() {
	var g flight.Group
	var loads atomic.Int32
	load := func() (string, error) {
		for g.Waiting("event:e42") < 999 { // the rush arrives
			time.Sleep(time.Millisecond)
		}
		loads.Add(1)
		return "Jazz à Vienne", nil
	}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() { defer wg.Done(); g.Do("event:e42", load) }()
	}
	wg.Wait()
	fmt.Println("1000 simultaneous reads,", loads.Load(), "load")
	// Output:
	// 1000 simultaneous reads, 1 load
}
