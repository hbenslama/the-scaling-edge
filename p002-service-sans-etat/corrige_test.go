package stateless

import (
	"errors"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P002. Énoncé et explication :
// corriges/, à la racine du dépôt.

// Rotation : la clé courante signe, l'ancienne reste acceptée jusqu'à Until.
type Rotation struct {
	Current, Previous Codec
	Until             time.Time
}

func (r Rotation) Decode(v string) (Session, error) {
	s, err := r.Current.Decode(v)
	if errors.Is(err, ErrInvalid) && r.Current.Now().Before(r.Until) {
		return r.Previous.Decode(v) // ① seulement si la signature courante échoue
	}
	return s, err
}

func TestRotationKeepsOldKeyFor24Hours(t *testing.T) {
	start := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	now := start
	clock := func() time.Time { return now }
	old := Codec{Key: []byte("old-key-old-key-old-key-old-key!"), Now: clock}
	cur := Codec{Key: []byte("new-key-new-key-new-key-new-key!"), Now: clock}
	cookie, err := old.Encode(Session{UserID: "u1", Expiry: start.Add(72 * time.Hour).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	r := Rotation{Current: cur, Previous: old, Until: start.Add(24 * time.Hour)}
	now = start.Add(23 * time.Hour)
	if s, err := r.Decode(cookie); err != nil || s.UserID != "u1" {
		t.Fatalf("H+23 : l'ancienne clé doit passer: %v", err)
	}
	now = start.Add(25 * time.Hour)
	if _, err := r.Decode(cookie); !errors.Is(err, ErrInvalid) {
		t.Fatalf("H+25 : l'ancienne clé doit être refusée: %v", err)
	}
}
