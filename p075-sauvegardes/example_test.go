package pitr_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p075-sauvegardes"
)

func Example() {
	at := func(h, m int) time.Time {
		return time.Date(2026, 11, 6, h, m, 0, 0, time.UTC)
	}
	snap := pitr.Snapshot{At: at(3, 0), Data: map[string]string{
		"cmd-1": "payée", "cmd-2": "payée",
	}}
	log := []pitr.Entry{
		{At: at(9, 15), Key: "cmd-3", Val: "payée"},
		{At: at(13, 40), Key: "cmd-4", Val: "payée"},
		// 14 h 02 : un script de nettoyage vise la mauvaise table.
		{At: at(14, 2), Key: "cmd-1", Delete: true},
		{At: at(14, 2), Key: "cmd-2", Delete: true},
		{At: at(14, 2), Key: "cmd-3", Delete: true},
		{At: at(14, 2), Key: "cmd-4", Delete: true},
	}
	now, _ := pitr.RestoreAt(snap, log, at(14, 5))
	before, _ := pitr.RestoreAt(snap, log, at(14, 1))
	fmt.Println("à 14 h 05 :", len(now), "commandes")
	fmt.Println("restauré à 14 h 01 :", len(before), "commandes")
	// Output:
	// à 14 h 05 : 0 commandes
	// restauré à 14 h 01 : 4 commandes
}
