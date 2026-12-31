// Package vertical implémente le pattern P044 Partitionnement vertical du
// livre The Scaling Edge : les colonnes lues à chaque page et les colonnes
// lourdes et rares vivent dans deux tables, lues séparément.
// Code compagnon testé : go test -race ./...
package vertical

import "sync"

// Hot : ce que la liste des concerts affiche, lu des milliers de fois.
type Hot struct {
	ID, Title, Date string
	SeatsLeft       int
}

// Cold : ce que seule la page détaillée affiche.
type Cold struct {
	Description, Program, Legal string
}

type Store struct {
	mu   sync.RWMutex
	hot  map[string]Hot
	cold map[string]Cold
}

func New() *Store {
	return &Store{hot: map[string]Hot{}, cold: map[string]Cold{}}
}

// Save écrit les deux parties ; en base, dans une même transaction.
func (s *Store) Save(h Hot, c Cold) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hot[h.ID], s.cold[h.ID] = h, c // ① même clé, deux tables
}

// List ne lit que la partie chaude : pages et cache restent petits.
func (s *Store) List() []Hot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Hot, 0, len(s.hot))
	for _, h := range s.hot {
		out = append(out, h) // ② aucune colonne lourde chargée
	}
	return out
}

// Detail assemble les deux parties, pour une seule page.
func (s *Store) Detail(id string) (Hot, Cold, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hot[id]
	return h, s.cold[id], ok // ③ la jointure ne sert qu'ici
}

// Bytes estime le volume lu par une liste, avec ou sans découpage.
func (s *Store) Bytes() (hotOnly, all int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for id, h := range s.hot {
		n := len(h.ID) + len(h.Title) + len(h.Date) + 8
		c := s.cold[id]
		hotOnly += n
		all += n + len(c.Description) + len(c.Program) + len(c.Legal)
	}
	return
}
