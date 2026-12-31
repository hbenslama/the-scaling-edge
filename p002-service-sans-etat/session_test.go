package stateless

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)

func codec() Codec {
	return Codec{Key: []byte("clé-de-test-32-octets-minimum!!"), Now: func() time.Time { return now }}
}

func TestAnyInstanceCanReadTheSession(t *testing.T) {
	a, b := codec(), codec() // deux instances, aucune mémoire commune
	v, err := a.Encode(Session{UserID: "u-42", CartID: "c-7", Expiry: now.Add(time.Hour).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	s, err := b.Decode(v)
	if err != nil || s.UserID != "u-42" || s.CartID != "c-7" {
		t.Fatalf("s = %+v, err = %v", s, err)
	}
}

func TestTamperingIsDetected(t *testing.T) {
	c := codec()
	v, _ := c.Encode(Session{UserID: "u-42", Expiry: now.Add(time.Hour).Unix()})
	forged, _ := c.Encode(Session{UserID: "admin", Expiry: now.Add(time.Hour).Unix()})
	mixed := strings.Split(forged, ".")[0] + "." + strings.Split(v, ".")[1]
	for _, bad := range []string{mixed, "sans-point", v + "x", ""} {
		if _, err := c.Decode(bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q : err = %v", bad, err)
		}
	}
}

func TestOtherKeyIsRejected(t *testing.T) {
	v, _ := codec().Encode(Session{UserID: "u-42", Expiry: now.Add(time.Hour).Unix()})
	other := Codec{Key: []byte("une-autre-clé"), Now: codec().Now}
	if _, err := other.Decode(v); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func TestExpiredSession(t *testing.T) {
	c := codec()
	v, _ := c.Encode(Session{UserID: "u-42", Expiry: now.Unix()})
	if _, err := c.Decode(v); !errors.Is(err, ErrExpired) {
		t.Fatalf("err = %v", err)
	}
}

func TestOversizedSessionIsRefused(t *testing.T) {
	c := codec()
	_, err := c.Encode(Session{UserID: strings.Repeat("x", 4000), Expiry: now.Unix() + 60})
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}
