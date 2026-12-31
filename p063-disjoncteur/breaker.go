// Package breaker implémente le pattern P063 Disjoncteur (Circuit Breaker)
// du livre The Scaling Edge. Code compagnon testé : go test -race ./...
package breaker

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrOpen est renvoyée sans appeler la dépendance quand le circuit est ouvert.
var ErrOpen = errors.New("breaker: circuit ouvert")

// State est l'état du disjoncteur.
type State int

const (
	Closed   State = iota // le courant passe : les appels atteignent la dépendance
	Open                  // le circuit est coupé : échec immédiat
	HalfOpen              // quelques appels d'essai testent la reprise
)

func (s State) String() string {
	return [...]string{"fermé", "ouvert", "semi-ouvert"}[s]
}

// Config règle le disjoncteur.
type Config struct {
	FailureThreshold int                  // échecs consécutifs avant ouverture
	OpenTimeout      time.Duration        // durée d'ouverture avant les essais
	HalfOpenProbes   int                  // essais réussis requis pour refermer
	IsFailure        func(error) bool     // quelles erreurs comptent
	OnStateChange    func(from, to State) // journal et métriques
	Now              func() time.Time     // horloge injectable pour les tests
}

// Breaker protège les appels vers une dépendance.
type Breaker struct {
	mu         sync.Mutex
	cfg        Config
	state      State
	failures   int       // échecs consécutifs en état fermé
	successes  int       // essais réussis en état semi-ouvert
	probes     int       // essais en cours en état semi-ouvert
	openedAt   time.Time // instant de la dernière ouverture
	generation uint64    // change à chaque transition
}

// New crée un disjoncteur fermé, avec des valeurs par défaut prudentes.
func New(cfg Config) *Breaker {
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = 30 * time.Second
	}
	if cfg.HalfOpenProbes <= 0 {
		cfg.HalfOpenProbes = 1
	}
	if cfg.IsFailure == nil {
		cfg.IsFailure = DefaultIsFailure
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Breaker{cfg: cfg}
}

// DefaultIsFailure compte toute erreur, sauf l'annulation par l'appelant.
func DefaultIsFailure(err error) bool {
	return err != nil && !errors.Is(err, context.Canceled)
}

// State renvoie l'état courant, en tenant compte du délai d'ouverture écoulé.
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open && b.cfg.Now().Sub(b.openedAt) >= b.cfg.OpenTimeout {
		return HalfOpen
	}
	return b.state
}

// Do exécute fn si le circuit le permet, puis enregistre le résultat.
func (b *Breaker) Do(fn func() error) error {
	gen, err := b.before()
	if err != nil {
		return err // ① échec immédiat, la dépendance n'est pas appelée
	}
	err = fn()
	b.after(gen, err)
	return err
}

func (b *Breaker) before() (uint64, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open {
		if b.cfg.Now().Sub(b.openedAt) < b.cfg.OpenTimeout {
			return 0, ErrOpen
		}
		b.setState(HalfOpen) // ② le délai est écoulé : on autorise des essais
	}
	if b.state == HalfOpen {
		if b.probes >= b.cfg.HalfOpenProbes {
			return 0, ErrOpen // ③ les essais sont limités, le reste attend
		}
		b.probes++
	}
	return b.generation, nil
}

func (b *Breaker) after(gen uint64, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if gen != b.generation {
		return // ④ résultat d'un appel lancé avant une transition : ignoré
	}
	failed := b.cfg.IsFailure(err)
	switch b.state {
	case Closed:
		if !failed {
			b.failures = 0
			return
		}
		b.failures++
		if b.failures >= b.cfg.FailureThreshold {
			b.setState(Open) // ⑤ seuil atteint : on coupe
		}
	case HalfOpen:
		if failed {
			b.setState(Open) // ⑥ un essai échoue : on recoupe
			return
		}
		b.successes++
		if b.successes >= b.cfg.HalfOpenProbes {
			b.setState(Closed) // ⑦ la dépendance répond : on referme
		}
	}
}

func (b *Breaker) setState(to State) {
	from := b.state
	b.state = to
	b.generation++
	b.failures, b.successes, b.probes = 0, 0, 0
	if to == Open {
		b.openedAt = b.cfg.Now()
	}
	if b.cfg.OnStateChange != nil && from != to {
		b.cfg.OnStateChange(from, to)
	}
}
