package hybride_test

import (
	"fmt"

	"github.com/hbenslama/the-scaling-edge/p124-recherche-hybride"
)

func Example() {
	docs := []hybride.Doc{
		{"cgv-7", "Remboursement possible dans les trente jours " +
			"suivant l'annonce du report."},
		{"faq-annulation", "Si le spectacle est annulé, le " +
			"remboursement est automatique."},
		{"commande-SC-48213", "Commande SC-48213 : deux places, " +
			"concert du 14 décembre, statut payé."},
		{"faq-acces", "Places réservées aux personnes à mobilité réduite."},
	}
	q := "remboursement de la commande SC-48213"
	lex := hybride.BM25(docs, q)
	// Classement vectoriel donné par un modèle d'embedding : il saisit
	// le sens, mais un numéro de commande ne lui dit presque rien.
	vec := []string{"faq-annulation", "cgv-7", "faq-acces",
		"commande-SC-48213"}
	fmt.Println("lexical   :", lex)
	fmt.Println("vectoriel :", vec)
	fmt.Println("hybride   :", hybride.RRF(60, lex, vec))
	// Output:
	// lexical   : [commande-SC-48213 faq-annulation cgv-7]
	// vectoriel : [faq-annulation cgv-7 faq-acces commande-SC-48213]
	// hybride   : [faq-annulation commande-SC-48213 cgv-7 faq-acces]
}
