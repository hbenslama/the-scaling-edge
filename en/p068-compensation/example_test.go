package compensation_test

import (
	"errors"
	"fmt"

	c "github.com/hbenslama/the-scaling-edge/en/p068-compensation"
)

func Example() {
	step := func(name, undo string, fail bool) c.Step {
		return c.Step{
			Name: name,
			Do: func() error {
				if fail {
					return errors.New("unavailable")
				}
				fmt.Println("done:", name)
				return nil
			},
			Undo: func() error {
				fmt.Println("compensated:", undo)
				return nil
			},
		}
	}
	err := c.Run([]c.Step{
		step("reserve 2 seats", "release the seats", false),
		step("charge €90", "refund €90", false),
		step("issue the tickets", "", true),
	})
	fmt.Println(err)
	// Output:
	// done: reserve 2 seats
	// done: charge €90
	// compensated: refund €90
	// compensated: release the seats
	// issue the tickets: unavailable, steps compensated
}
