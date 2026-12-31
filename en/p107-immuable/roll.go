// Package immutable implements the P107 Immutable Infrastructure pattern
// from the book The Scaling Edge: a server is never modified in place; a
// new image is built and the instances are replaced.
// Tested companion code: go test -race ./...
package immutable

import "fmt"

// Instance: a machine launched from an image; Sum is the hash of its
// system disk, measured at startup and then periodically.
type Instance struct {
	Name, Image, Sum string
}

// Drift reports the instances modified since they were launched.
func Drift(fleet []Instance, golden map[string]string) []string {
	var out []string
	for _, in := range fleet {
		if in.Sum != golden[in.Image] { // ① someone modified it in place
			out = append(out, in.Name)
		}
	}
	return out
}

// Roll replaces the fleet in batches: launch the new, then retire the
// old.
func Roll(fleet []Instance, image string, batch int) []string {
	var steps []string
	for i := 0; i < len(fleet); i += batch {
		end := min(i+batch, len(fleet))
		for _, old := range fleet[i:end] {
			steps = append(steps, fmt.Sprintf("launch %s-%s from %s",
				old.Name, image, image)) // ② new, not an update
		}
		steps = append(steps, "wait for health probes") // ③
		for _, old := range fleet[i:end] {
			steps = append(steps, "retire "+old.Name)
		}
	}
	return steps
}
