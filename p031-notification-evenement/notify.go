// Package notify implémente le pattern P031 Notification d'événement du
// livre The Scaling Edge : l'événement dit seulement « telle commande a
// changé » ; l'abonné va lire l'état à jour s'il en a besoin.
// Code compagnon testé : go test -race ./...
package notify

import "context"

// Notification : un fait et un identifiant, pas de données métier.
type Notification struct {
	ID       string // identifiant de l'événement, pour les doublons
	Type     string // « order.updated »
	Resource string // « orders/cmd-81 »
}

type Order struct {
	ID      string
	Status  string
	Version int
}

// Fetch lit l'état courant chez le producteur (API, P012).
type Fetch func(ctx context.Context, resource string) (Order, error)

// Handler réagit en lisant l'état le plus récent. Mémoire locale :
// en production, la trace de P030.
func Handler(fetch Fetch, act func(Order)) func(context.Context,
	Notification) error {
	seen := map[string]bool{}
	return func(ctx context.Context, n Notification) error {
		if seen[n.ID] { // ① doublon : déjà traité (P030)
			return nil
		}
		o, err := fetch(ctx, n.Resource) // ② l'état vient du producteur
		if err != nil {
			return err // ③ la file relivrera la notification
		}
		act(o) // ④ toujours sur la version la plus récente
		seen[n.ID] = true
		return nil
	}
}
