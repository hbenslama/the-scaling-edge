package scaleout

import (
	"errors"
	"math"
	"testing"
)

func TestOneInstanceIsTheUnit(t *testing.T) {
	if c := Capacity(1, 0.1, 0.01); c != 1 {
		t.Fatalf("Capacity(1) = %v", c)
	}
}

func TestLinearWithoutContention(t *testing.T) {
	if c := Capacity(40, 0, 0); c != 40 {
		t.Fatalf("Capacity(40) = %v, attendu 40", c)
	}
}

func TestContentionFlattensTheCurve(t *testing.T) {
	// Amdahl : avec 5 % de sérialisation, le gain plafonne à 1/0,05 = 20
	if c := Capacity(1000, 0.05, 0); c >= 20 || c < 19 {
		t.Fatalf("Capacity(1000, σ=0,05) = %v", c)
	}
}

func TestPeakAndRetrograde(t *testing.T) {
	p := Peak(0.03, 0.0005)
	if p != 44 {
		t.Fatalf("Peak = %d, attendu 44", p)
	}
	if Capacity(2*p, 0.03, 0.0005) >= Capacity(p, 0.03, 0.0005) {
		t.Fatal("au-delà du pic, le débit doit baisser")
	}
}

func TestPlanAddsHeadroomAndSpare(t *testing.T) {
	n, err := Plan(4000, 800, 0, 0, 0.2, 1)
	if err != nil || n != 8 { // 4000 / (800 x 0,8) = 6,25 donc 7, plus 1 de secours
		t.Fatalf("n = %d, err = %v", n, err)
	}
}

func TestPlanReportsUnreachableTarget(t *testing.T) {
	max := 800 * Capacity(Peak(0.03, 0.0005), 0.03, 0.0005)
	if _, err := Plan(math.Ceil(max)+1, 800, 0.03, 0.0005, 0, 0); !errors.Is(err, ErrUnreachable) {
		t.Fatalf("err = %v", err)
	}
}
