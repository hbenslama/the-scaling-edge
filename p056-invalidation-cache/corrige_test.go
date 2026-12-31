package invalidation

import (
	"errors"
	"testing"
)

// Corrigé de l'exercice de la fiche P056. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Chain efface du cache interne vers le bord : dans l'autre sens, le CDN rechargerait
// l'ancienne valeur encore présente derrière lui.
type Chain struct {
	App   *Cache
	Purge func(tag string) error // appel à l'API du CDN
}

func (c Chain) OnChanged(tag string) error {
	c.App.OnChanged(tag)
	return c.Purge(tag) // en erreur : ne pas acquitter l'événement, il sera relivré
}

func TestPurgeRunsAfterTheAppCache(t *testing.T) {
	app := New()
	app.Set("page:e42", "old", "event:e42")
	fail := true
	c := Chain{App: app, Purge: func(tag string) error {
		if _, ok := app.Get("page:e42"); ok || tag != "event:e42" {
			t.Fatal("le cache interne doit être vidé avant le CDN")
		}
		if fail {
			fail = false
			return errors.New("503")
		}
		return nil
	}}
	if c.OnChanged("event:e42") == nil {
		t.Fatal("l'échec de la purge doit remonter")
	}
	if err := c.OnChanged("event:e42"); err != nil {
		t.Fatal("nouvelle livraison:", err)
	}
}
