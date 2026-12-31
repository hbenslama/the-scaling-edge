package drplan_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p076-rpo-rto"
)

func Example() {
	services := []struct {
		name     string
		rpo, rto time.Duration
	}{
		{"commandes", time.Minute, 15 * time.Minute},
		{"catalogue", time.Hour, 2 * time.Hour},
		{"recommandations", 24 * time.Hour, 24 * time.Hour},
	}
	for _, s := range services {
		st, _ := drplan.Choose(s.rpo, s.rto)
		fmt.Println(s.name, ":", st.Name)
	}
	fmt.Println("exercice commandes tenu :",
		drplan.Drill(15*time.Minute, 23*time.Minute))
	// Output:
	// commandes : secours tiède
	// catalogue : veilleuse
	// recommandations : sauvegarde et restauration
	// exercice commandes tenu : false
}
