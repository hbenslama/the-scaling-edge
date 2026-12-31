package pipeline

import (
	"slices"
	"testing"
)

// Solution to the exercise of entry P027. Statement and explanation:
// solutions/, at the root of the repository.

type picture struct{ steps []string }

func step(name string) func(picture) picture {
	return func(p picture) picture { return picture{append(slices.Clone(p.steps), name)} }
}

func TestWatermarkIsOneMoreStage(t *testing.T) {
	src := Source(picture{}, picture{})
	resized := Stage(src, 2, step("resize"))
	marked := Stage(resized, 2, step("watermark")) // the only line added
	n := 0
	for p := range Stage(marked, 1, step("store")) {
		n++
		if !slices.Equal(p.steps, []string{"resize", "watermark", "store"}) {
			t.Fatalf("%v", p.steps)
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}
