package edge

import "testing"

func TestBothVariants(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		seen[Handle(Request{Path: "/x", Visitor: v}).Variant] = true
	}
	if !seen["A"] || !seen["B"] {
		t.Fatalf("variantes vues : %v", seen)
	}
}
