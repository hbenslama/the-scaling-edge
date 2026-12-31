// Package serverless implémente le pattern P102 Fonctions serverless du
// livre The Scaling Edge : on paie à la requête et à la milliseconde ;
// le calcul dit à partir de quel volume un serveur permanent revient
// moins cher.
// Code compagnon testé : go test -race ./...
package serverless

// Prices : hypothèses à remplacer par la grille du fournisseur et de la
// région (ordres de grandeur d'une fonction x86 en 2026).
type Prices struct {
	PerMillionRequests float64 // en dollars
	PerGBSecond        float64
	ServerPerMonth     float64 // une instance permanente
	ServersForHA       int     // au moins deux, dans deux zones
}

// Monthly compare les deux modèles pour un mois de trafic.
func Monthly(p Prices, requests, avgMs, memGB float64) (fn, srv float64) {
	gbSeconds := requests * avgMs / 1000 * memGB // ① durée × mémoire
	fn = requests/1e6*p.PerMillionRequests + gbSeconds*p.PerGBSecond
	srv = p.ServerPerMonth * float64(p.ServersForHA) // ② payé même à vide
	return fn, srv
}

// BreakEven : le volume mensuel au-delà duquel le serveur gagne.
func BreakEven(p Prices, avgMs, memGB float64) float64 {
	perReq := p.PerMillionRequests/1e6 + avgMs/1000*memGB*p.PerGBSecond
	return p.ServerPerMonth * float64(p.ServersForHA) / perReq // ③
}
