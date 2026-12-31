// Package tracing implements the P112 Distributed Tracing pattern from the
// book The Scaling Edge: each call forms a span attached to a common
// trace, propagated by the W3C traceparent header; the critical path is
// then read from it.
// Tested companion code: go test -race ./...
package tracing

import (
	"fmt"
	"strings"
	"time"
)

// Traceparent formats the W3C header: version, trace, parent, flags.
func Traceparent(traceID, spanID string, sampled bool) string {
	flags := "00"
	if sampled {
		flags = "01"
	}
	return fmt.Sprintf("00-%s-%s-%s", traceID, spanID, flags) // ①
}

// Parse reads the header received by the next service.
func Parse(h string) (traceID, parentID string, err error) {
	p := strings.Split(h, "-")
	if len(p) != 4 || len(p[1]) != 32 || len(p[2]) != 16 {
		return "", "", fmt.Errorf("invalid traceparent: %q", h)
	}
	return p[1], p[2], nil
}

// Span: one segment of the trace.
type Span struct {
	ID, Parent, Name string
	Start, End       time.Duration // since the start of the trace
}

// Critical goes down from the root to the longest child, at each
// level: that is where the time goes.
func Critical(spans []Span, root string) []string {
	var path []string
	for cur := root; cur != ""; {
		var next Span
		for _, s := range spans {
			if s.ID == cur {
				path = append(path, fmt.Sprintf("%s %d ms", s.Name,
					(s.End-s.Start).Milliseconds()))
			}
			if s.Parent == cur && s.End-s.Start > next.End-next.Start {
				next = s // ② the longest child
			}
		}
		cur = next.ID
	}
	return path
}
