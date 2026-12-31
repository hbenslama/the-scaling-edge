package lois

import "math"

// Load : les hypothèses d'un calcul de capacité.
type Load struct {
	DailyUsers     float64 // utilisateurs actifs par jour
	ReqPerUser     float64 // requêtes par utilisateur et par jour
	PeakFactor     float64 // pic sur moyenne, souvent 3 à 10
	PerInstanceRPS float64 // mesuré par un test de charge
	TargetUtil     float64 // 0,6 : marge pour absorber
	Zones          int     // survivre à la perte d'une zone
}

// Plan renvoie le pic en requêtes par seconde et le nombre d'instances.
func Plan(l Load) (peakRPS float64, instances int) {
	avg := l.DailyUsers * l.ReqPerUser / 86400 // ⑦ par seconde
	peakRPS = avg * l.PeakFactor
	need := peakRPS / (l.PerInstanceRPS * l.TargetUtil)
	perZone := math.Ceil(need / float64(l.Zones-1)) // ⑧ une zone en moins
	return peakRPS, int(perZone) * l.Zones
}
