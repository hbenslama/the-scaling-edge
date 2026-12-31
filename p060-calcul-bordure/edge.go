// Package edge implémente le pattern P060 Calcul en bordure du livre
// The Scaling Edge : redirection par pays, refus des appels sans jeton et
// tirage du test A/B se font au point de présence, sans l'origine.
// Code compagnon testé : go test -race ./...
package edge

import (
	"hash/fnv"
	"strings"
)

type Request struct {
	Path, Country, Visitor, Token string
}

type Response struct {
	Status   int
	Location string
	Variant  string
	Origin   bool // la requête a-t-elle dû aller à l'origine ?
}

// Handle tourne dans chaque point de présence, en quelques millisecondes.
func Handle(r Request) Response {
	if r.Path == "/" { // ① décision locale, sans aller-retour
		loc := "/fr"
		if r.Country == "CA" {
			loc = "/ca"
		}
		return Response{Status: 302, Location: loc}
	}
	if strings.HasPrefix(r.Path, "/api/") && r.Token == "" {
		return Response{Status: 401} // ② refusé avant l'océan
	}
	h := fnv.New32a()
	h.Write([]byte(r.Visitor))
	v := "A"
	if h.Sum32()%2 == 1 { // ③ même visiteur, même variante, partout
		v = "B"
	}
	return Response{Status: 200, Variant: v, Origin: true}
}
