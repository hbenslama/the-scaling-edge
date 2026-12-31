// Package canari implémente le pattern P109 Déploiement canari du livre
// The Scaling Edge : la nouvelle version reçoit une part croissante du
// trafic, et chaque palier est jugé contre la version en service.
// Code compagnon testé : go test -race ./...
package canari

import (
	"fmt"
	"hash/fnv"
)

// InCanary place toujours le même utilisateur du même côté.
func InCanary(user string, percent uint32) bool {
	h := fnv.New32a()
	h.Write([]byte(user))
	return h.Sum32()%100 < percent // ① stable d'une requête à l'autre
}

// Stats : mesures d'une version sur la durée du palier.
type Stats struct {
	Requests, Errors int
	P99ms            float64
}

func (s Stats) errRate() float64 {
	return float64(s.Errors) / float64(s.Requests)
}

// Judge compare le canari à la version en service, mesurée en même
// temps : même trafic, même heure.
func Judge(base, can Stats, maxErrDelta, maxLatRatio float64) error {
	if can.Requests < 500 { // ② trop peu de requêtes pour conclure
		return fmt.Errorf("échantillon insuffisant : %d", can.Requests)
	}
	if d := can.errRate() - base.errRate(); d > maxErrDelta { // ③
		return fmt.Errorf("erreurs %.1f %% contre %.1f %%",
			100*can.errRate(), 100*base.errRate())
	}
	if can.P99ms > base.P99ms*maxLatRatio { // ④
		return fmt.Errorf("p99 %.0f ms contre %.0f ms",
			can.P99ms, base.P99ms)
	}
	return nil
}
