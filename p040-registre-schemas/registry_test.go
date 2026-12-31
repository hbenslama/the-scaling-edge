package schema

import "testing"

var v1 = Schema{"order": {Type: "string"}, "amount": {Type: "int"}}

func TestBackward(t *testing.T) {
	cases := []struct {
		name string
		next Schema
		ok   bool
	}{
		{"champ facultatif ajouté", Schema{"order": {Type: "string"}, "amount": {Type: "int"}, "currency": {Type: "string", HasDefault: true}}, true},
		{"champ obligatoire ajouté", Schema{"order": {Type: "string"}, "amount": {Type: "int"}, "currency": {Type: "string"}}, false},
		{"type changé", Schema{"order": {Type: "string"}, "amount": {Type: "string"}}, false},
		{"champ retiré", Schema{"order": {Type: "string"}}, true},
	}
	for _, c := range cases {
		if err := Backward(v1, c.next); (err == nil) != c.ok {
			t.Errorf("%s : %v", c.name, err)
		}
	}
}

func TestRegisterVersions(t *testing.T) {
	r := NewRegistry()
	if v, err := r.Register("order.paid", v1); v != 1 || err != nil {
		t.Fatal(v, err)
	}
	if _, err := r.Register("order.paid", Schema{"order": {Type: "int"}}); err == nil {
		t.Fatal("rupture acceptée")
	}
	if v, _ := r.Register("order.paid", Schema{"order": {Type: "string"}}); v != 2 {
		t.Fatal(v)
	}
}
