package rag_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p123-rag"
)

func Example() {
	ix := &rag.Index{Embed: toyEmbed}
	ix.Add(rag.Split("CGV art. 7",
		"En cas de report du spectacle, le billet reste valable pour "+
			"la nouvelle date. Le remboursement est possible sur demande "+
			"dans les trente jours suivant l'annonce du report.", 20, 5)...)
	ix.Add(rag.Split("FAQ accès",
		"Les salles disposent de places réservées aux personnes à "+
			"mobilité réduite, à demander lors de la réservation.", 20, 5)...)
	ix.Add(rag.Split("FAQ horaires",
		"Les portes ouvrent une heure avant le début du spectacle.",
		20, 5)...)

	q := "Puis-je me faire rembourser si le concert est reporté ?"
	hits := ix.Search(q, 2, 0.15)
	for _, h := range hits {
		fmt.Println("extrait :", h.Source, "|", h.Text)
	}
	prompt := rag.BuildPrompt(q, hits, 200)
	fmt.Println("prompt :", len(prompt), "caractères")
	answer := "Oui : sur demande, dans les trente jours après l'annonce [1]."
	fmt.Println("ancrée :", rag.Grounded(answer, len(hits)))
	fmt.Println("ancrée :", rag.Grounded("Oui, sous 90 jours [4].", len(hits)))
	// Output:
	// extrait : CGV art. 7 | remboursement est possible sur demande dans les trente jours suivant l'annonce du report.
	// extrait : CGV art. 7 | En cas de report du spectacle, le billet reste valable pour la nouvelle date. Le remboursement est possible sur demande
	// prompt : 454 caractères
	// ancrée : true
	// ancrée : false
}
