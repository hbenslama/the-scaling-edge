package laws

import "math"

// Load: the assumptions of a capacity plan.
type Load struct {
	DailyUsers     float64 // daily active users
	ReqPerUser     float64 // requests per user per day
	PeakFactor     float64 // peak over average, often 3 to 10
	PerInstanceRPS float64 // measured by a load test
	TargetUtil     float64 // 0.6: headroom to absorb spikes
	Zones          int     // survive the loss of one zone
}

// Plan returns the peak in requests per second and the instance count.
func Plan(l Load) (peakRPS float64, instances int) {
	avg := l.DailyUsers * l.ReqPerUser / 86400 // ⑦ per second
	peakRPS = avg * l.PeakFactor
	need := peakRPS / (l.PerInstanceRPS * l.TargetUtil)
	perZone := math.Ceil(need / float64(l.Zones-1)) // ⑧ one zone down
	return peakRPS, int(perZone) * l.Zones
}
