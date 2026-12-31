package pipeline

import (
	"sort"
	"strings"
	"testing"
	"time"
)

func TestOrderOfStagesAndParallelism(t *testing.T) {
	items := make([]string, 40)
	for i := range items {
		items[i] = "x"
	}
	start := time.Now()
	slow := Stage(Source(items...), 8, func(s string) string {
		time.Sleep(10 * time.Millisecond)
		return s + "a"
	})
	up := Stage(slow, 1, strings.ToUpper)
	var got []string
	for v := range up {
		got = append(got, v)
	}
	sort.Strings(got)
	if len(got) != 40 || got[0] != "XA" {
		t.Fatal(got)
	}
	if el := time.Since(start); el > 200*time.Millisecond {
		t.Fatalf("étape lente non parallélisée : %v", el)
	}
}
