package compensation_test

import (
	"errors"
	"fmt"

	c "github.com/hbenslama/the-scaling-edge/p068-compensation"
)

func Example() {
	step := func(name, undo string, fail bool) c.Step {
		return c.Step{
			Name: name,
			Do: func() error {
				if fail {
					return errors.New("indisponible")
				}
				fmt.Println("fait :", name)
				return nil
			},
			Undo: func() error {
				fmt.Println("compensé :", undo)
				return nil
			},
		}
	}
	err := c.Run([]c.Step{
		step("réserver 2 places", "libérer les places", false),
		step("débiter 90 €", "rembourser 90 €", false),
		step("émettre les billets", "", true),
	})
	fmt.Println(err)
	// Output:
	// fait : réserver 2 places
	// fait : débiter 90 €
	// compensé : rembourser 90 €
	// compensé : libérer les places
	// émettre les billets : indisponible, étapes compensées
}
