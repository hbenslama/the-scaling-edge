package cachesem_test

import (
	"fmt"
	"time"

	"github.com/hbenslama/the-scaling-edge/p122-cache-semantique"
)

func Example() {
	// Vecteurs d'un modèle d'embedding, réduits à 4 dimensions et figés
	// pour l'exemple.
	vec := map[string][]float64{
		"À quelle heure ouvrent les portes samedi ?": {0.81, 0.52, 0.10, 0.02},
		"Les portes ouvrent quand, samedi soir ?":    {0.78, 0.57, 0.12, 0.05},
		"Puis-je me faire rembourser mon billet ?":   {0.05, 0.12, 0.90, 0.40},
	}
	c := &cachesem.Cache{Threshold: 0.95, TTL: time.Hour}
	now := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	c.Put("client-42", vec["À quelle heure ouvrent les portes samedi ?"],
		"Ouverture des portes à 19 h.", now)

	for _, q := range []string{"Les portes ouvrent quand, samedi soir ?",
		"Puis-je me faire rembourser mon billet ?"} {
		ans, sim, ok := c.Get("client-42", vec[q], now.Add(time.Minute))
		if ok {
			fmt.Printf("cache (%.3f) : %s\n", sim, ans)
		} else {
			fmt.Printf("modèle (meilleure similarité %.3f)\n", sim)
		}
	}
	_, _, ok := c.Get("client-7", vec["Les portes ouvrent quand, samedi soir ?"], now)
	fmt.Println("autre client, même question, en cache :", ok)
	// Output:
	// cache (0.998) : Ouverture des portes à 19 h.
	// modèle (meilleure similarité 0.209)
	// autre client, même question, en cache : false
}
