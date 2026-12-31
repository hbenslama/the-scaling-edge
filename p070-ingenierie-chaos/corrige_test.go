package chaos

import (
	"strings"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P070. Énoncé et explication :
// corriges/, à la racine du dépôt.

func TestPaymentLatencyExperiment(t *testing.T) {
	latency := 100 * time.Millisecond
	order := func(timeout time.Duration) float64 { // part des commandes servies en moins de 3 s
		if min(latency, timeout)+500*time.Millisecond < 3*time.Second {
			return 0.999
		}
		return 0.40
	}
	run := func(timeout time.Duration) string {
		return Experiment{
			Name:    "2 s de latence sur le paiement",
			Measure: func() float64 { return order(timeout) },
			Expect:  0.995, AbortAt: 0.98, Rounds: 5,
			Inject:   func() { latency += 2 * time.Second },
			Rollback: func() { latency -= 2 * time.Second },
		}.Run()
	}
	with2s := run(4 * time.Second)
	latency = 900 * time.Millisecond // jour chargé : 0,9 s avant l'expérience
	busy := run(4 * time.Second)
	t.Log(with2s, "/", busy)
	if !strings.Contains(with2s, "99") || strings.Contains(busy, "99") {
		t.Fatalf("%q / %q", with2s, busy)
	}
	if latency != 900*time.Millisecond {
		t.Fatal("la panne doit être retirée", latency)
	}
}
