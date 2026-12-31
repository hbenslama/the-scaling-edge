package cursor

import "testing"

func TestLastPage(t *testing.T) {
	all := []Event{{"a", "1"}, {"b", "2"}}
	_, next, _ := After(all, "", 2)
	if next != "" {
		t.Fatalf("pas de page suivante attendue, obtenu %q", next)
	}
}

func TestBadCursor(t *testing.T) {
	if _, _, err := After(nil, "!!", 2); err == nil {
		t.Fatal("erreur attendue")
	}
}
