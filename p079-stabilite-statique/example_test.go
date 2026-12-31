package static_test

import (
	"errors"
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p079-stabilite-statique"
)

func Example() {
	var a static.Agent
	now := time.Unix(0, 0)
	ok := func() (static.Config, error) {
		v7 := static.Config{Version: 7, Backends: []string{"a", "b", "c"}}
		return v7, nil
	}
	down := func() (static.Config, error) {
		return static.Config{}, errors.New("plan de contrôle indisponible")
	}
	empty := func() (static.Config, error) {
		return static.Config{Version: 8}, nil
	}

	a.Refresh(ok, now)
	fmt.Println(a.Refresh(down, now.Add(time.Minute)))
	a.Refresh(empty, now.Add(2*time.Minute))
	c := a.Serve()
	fmt.Println("sert la version", c.Version, "avec",
		len(c.Backends), "serveurs")
	// Output:
	// plan de contrôle indisponible
	// sert la version 7 avec 3 serveurs
}
