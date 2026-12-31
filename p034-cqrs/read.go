package cqrs

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrGap   = errors.New("cqrs: événement manquant, projection à reprendre")
	ErrStale = errors.New("cqrs: la vue n'a pas encore rattrapé l'écriture")
)

// Availability est une ligne de la vue de lecture, prête à afficher.
type Availability struct {
	Stream    string
	Remaining int
	Version   int64
}

// ReadModel est la vue dénormalisée servie aux lectures.
type ReadModel struct {
	mu    sync.Mutex
	rows  map[string]Availability
	moved chan struct{} // fermé puis remplacé à chaque mise à jour
}

func NewReadModel() *ReadModel {
	return &ReadModel{
		rows:  map[string]Availability{},
		moved: make(chan struct{}),
	}
}

// Apply projette un événement : idempotente, et sans saut de version.
func (r *ReadModel) Apply(e Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	row := r.rows[e.Stream]
	switch {
	case e.Version <= row.Version:
		return nil // ④ doublon d'une livraison au moins une fois : ignoré
	case e.Version > row.Version+1:
		return ErrGap // ⑤ un événement manque : on s'arrête
	}
	r.rows[e.Stream] = Availability{e.Stream, e.Remaining, e.Version}
	close(r.moved)
	r.moved = make(chan struct{})
	return nil
}

// Get lit la vue. minVersion > 0 permet de lire sa propre écriture.
func (r *ReadModel) Get(
	ctx context.Context, stream string, minVersion int64,
) (Availability, error) {
	for {
		r.mu.Lock()
		row, moved := r.rows[stream], r.moved
		r.mu.Unlock()
		if row.Version >= minVersion {
			return row, nil
		}
		select {
		case <-moved: // ⑥ la vue a avancé : on relit
		case <-ctx.Done():
			return row, ErrStale // ⑦ dernière valeur, marquée périmée
		}
	}
}

// Project applique la boîte d'envoi depuis pos et renvoie la nouvelle position.
func Project(w *WriteModel, r *ReadModel, pos int) (int, error) {
	for _, e := range w.Outbox(pos) {
		if err := r.Apply(e); err != nil {
			return pos, err
		}
		pos++
	}
	return pos, nil
}
