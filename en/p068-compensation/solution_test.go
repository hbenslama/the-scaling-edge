package compensation

import (
	"errors"
	"fmt"
	"testing"
)

// Solution to the exercise of entry P068. Statement and explanation:
// solutions/, at the root of the repository.

// Resume runs the saga recording each step; after a restart, it starts from the last one.
// A step may have been done without being recorded: Do must be idempotent.
func Resume(steps []Step, load func() int, save func(done int) error) error {
	for i := load(); i < len(steps); i++ {
		if err := steps[i].Do(); err != nil {
			return fmt.Errorf("%s: %w", steps[i].Name, err)
		}
		if err := save(i + 1); err != nil {
			return err
		}
	}
	return nil
}

func TestResumeAfterACrash(t *testing.T) {
	saved := 0
	ran := map[string]int{}
	crash := true
	step := func(name string) Step {
		return Step{Name: name, Do: func() error { ran[name]++; return nil }}
	}
	steps := []Step{step("reserve"), step("charge"), step("issue")}
	save := func(done int) error {
		if done == 2 && crash { // crash right after the charge, before recording it
			crash = false
			return errors.New("crash")
		}
		saved = done
		return nil
	}
	if Resume(steps, func() int { return saved }, save) == nil || saved != 1 {
		t.Fatal(saved)
	}
	if err := Resume(steps, func() int { return saved }, save); err != nil || saved != 3 {
		t.Fatal(err, saved)
	}
	if ran["reserve"] != 1 || ran["charge"] != 2 || ran["issue"] != 1 {
		t.Fatalf("%v", ran) // the charge is replayed: hence the idempotency key (P069)
	}
}
