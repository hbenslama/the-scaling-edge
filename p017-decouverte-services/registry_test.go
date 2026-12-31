package discovery

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestTTL(t *testing.T) {
	now := time.Unix(0, 0)
	r := NewRegistry(30 * time.Second)
	r.now = func() time.Time { return now }
	r.Heartbeat("orders", "10.0.0.2:80")
	r.Heartbeat("orders", "10.0.0.1:80")
	now = now.Add(20 * time.Second)
	r.Heartbeat("orders", "10.0.0.1:80")
	if got := r.Lookup("orders"); len(got) != 2 {
		t.Fatal(got)
	}
	now = now.Add(15 * time.Second)
	if got := r.Lookup("orders"); !reflect.DeepEqual(got, []string{"10.0.0.1:80"}) {
		t.Fatal(got)
	}
	r.Deregister("orders", "10.0.0.1:80")
	if got := r.Lookup("orders"); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestClientCache(t *testing.T) {
	down := false
	c := &Client{Lookup: func(string) ([]string, error) {
		if down {
			return nil, errors.New("registre injoignable")
		}
		return []string{"a"}, nil
	}}
	c.Instances("orders")
	down = true
	if got, err := c.Instances("orders"); err != nil || got[0] != "a" {
		t.Fatal(got, err)
	}
	if _, err := c.Instances("payments"); !errors.Is(err, ErrUnknown) {
		t.Fatal(err)
	}
}
