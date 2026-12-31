package claim

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

type mem map[string][]byte

func (m mem) Put(_ context.Context, k string, d []byte) error { m[k] = d; return nil }
func (m mem) Get(_ context.Context, k string) ([]byte, error) {
	d, ok := m[k]
	if !ok {
		return nil, errors.New("absent")
	}
	return d, nil
}

func TestSmallInline(t *testing.T) {
	s := mem{}
	m, _ := Check(context.Background(), s, []byte("small"), 100)
	if m.Ref != "" || len(s) != 0 {
		t.Fatal(m)
	}
	d, err := Redeem(context.Background(), s, m)
	if err != nil || string(d) != "small" {
		t.Fatal(d, err)
	}
}

func TestLargeClaimed(t *testing.T) {
	s := mem{}
	big := bytes.Repeat([]byte("x"), 5000)
	m, _ := Check(context.Background(), s, big, 1024)
	if m.Body != nil || m.Ref == "" {
		t.Fatal(m)
	}
	d, err := Redeem(context.Background(), s, m)
	if err != nil || !bytes.Equal(d, big) {
		t.Fatal(err)
	}
	s[m.Ref] = []byte("modified")
	if _, err := Redeem(context.Background(), s, m); !errors.Is(err, ErrTampered) {
		t.Fatal(err)
	}
}
