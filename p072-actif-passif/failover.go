// Package activepassive implémente le pattern P072 Actif-passif
// multirégion du livre The Scaling Edge : une région sert, l'autre attend ;
// la bascule se déclenche sur des échecs répétés, jamais sur un seul.
// Code compagnon testé : go test -race ./...
package activepassive

type Failover struct {
	Active, Standby string
	Threshold       int  // échecs consécutifs avant bascule
	Manual          bool // la bascule attend une approbation humaine
	fails           int
	Pending         bool
}

// Observe reçoit le résultat d'une sonde de la région active.
func (f *Failover) Observe(ok bool) (switched bool) {
	if ok {
		f.fails = 0 // ① un succès remet le compteur à zéro
		return false
	}
	f.fails++
	if f.fails < f.Threshold {
		return false
	}
	if f.Manual {
		f.Pending = true // ② on prévient l'astreinte, on ne bascule pas seul
		return false
	}
	return f.Promote()
}

// Promote bascule : la région de secours devient active.
func (f *Failover) Promote() bool {
	f.Active, f.Standby = f.Standby, f.Active // ③ DNS, base promue, quotas
	f.fails, f.Pending = 0, false
	return true
}
