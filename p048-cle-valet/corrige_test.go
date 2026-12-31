package valet

import (
	"crypto/hmac"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Corrigé de l'exercice de la fiche P048. Énoncé et explication :
// corriges/, à la racine du dépôt.

// GrantUpload signe aussi la taille maximale : le client ne peut pas la changer.
func (s *Signer) GrantUpload(path string, maxBytes int64, ttl time.Duration, now time.Time) string {
	exp := now.Add(ttl).Unix()
	q := url.Values{}
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("max", strconv.FormatInt(maxBytes, 10))
	q.Set("sig", s.mac(fmt.Sprintf("PUT max=%d", maxBytes), path, exp))
	return path + "?" + q.Encode()
}

var ErrTooBig = errors.New("valet: envoi trop gros")

func (s *Signer) CheckUpload(rawURL string, size int64, now time.Time) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	exp, err1 := strconv.ParseInt(u.Query().Get("exp"), 10, 64)
	limit, err2 := strconv.ParseInt(u.Query().Get("max"), 10, 64)
	want := s.mac(fmt.Sprintf("PUT max=%d", limit), u.Path, exp)
	switch {
	case err1 != nil || err2 != nil || !hmac.Equal([]byte(want), []byte(u.Query().Get("sig"))):
		return ErrSignature // ① la signature d'abord : le reste n'est fiable qu'après
	case now.Unix() > exp:
		return ErrExpired
	case size < 0 || size > limit: // ② taille inconnue : refusée
		return ErrTooBig
	}
	return nil
}

func TestSignedMaximumSize(t *testing.T) {
	now := time.Unix(1_000, 0)
	s := NewSigner([]byte("secret"))
	u := s.GrantUpload("/posters/e42.jpg", 5_000_000, time.Minute, now)
	for _, c := range []struct {
		url  string
		size int64
		at   time.Time
		want error
	}{
		{u, 4_000_000, now, nil},
		{u, 6_000_000, now, ErrTooBig},
		{u, -1, now, ErrTooBig},
		{strings.Replace(u, "max=5000000", "max=9000000", 1), 6_000_000, now, ErrSignature},
		{u, 1, now.Add(2 * time.Minute), ErrExpired},
	} {
		if err := s.CheckUpload(c.url, c.size, c.at); !errors.Is(err, c.want) {
			t.Errorf("%s %d: %v", c.url, c.size, err)
		}
	}
}
