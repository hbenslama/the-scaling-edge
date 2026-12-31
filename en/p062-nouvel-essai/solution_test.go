package retry

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// Solution to the exercise of entry P062. Statement and explanation:
// solutions/, at the root of the repository.

// RetryAfter reads the header as seconds or as an HTTP date.
func RetryAfter(h http.Header, now time.Time) (time.Duration, bool) {
	v := h.Get("Retry-After")
	if s, err := strconv.Atoi(v); err == nil && s >= 0 {
		return time.Duration(s) * time.Second, true
	}
	if at, err := http.ParseTime(v); err == nil {
		return max(0, at.Sub(now)), true
	}
	return 0, false
}

// Wait takes the longer of the two delays, and gives up if it goes past the deadline.
func Wait(ctx context.Context, backoff time.Duration, h http.Header, now time.Time) (time.Duration, bool) {
	d := backoff
	if ra, ok := RetryAfter(h, now); ok {
		d = max(d, ra)
	}
	dl, ok := ctx.Deadline()
	return d, !ok || now.Add(d).Before(dl)
}

func TestRetryAfterIsRespected(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithDeadline(context.Background(), now.Add(10*time.Second))
	defer cancel()
	for _, c := range []struct {
		header string
		want   time.Duration
		ok     bool
	}{
		{"3", 3 * time.Second, true},
		{"0", 200 * time.Millisecond, true}, // our backoff is longer
		{now.Add(5 * time.Second).Format(http.TimeFormat), 5 * time.Second, true},
		{"60", time.Minute, false}, // past the deadline: no point waiting
		{"soon", 200 * time.Millisecond, true},
	} {
		h := http.Header{"Retry-After": {c.header}}
		if d, ok := Wait(ctx, 200*time.Millisecond, h, now); d != c.want || ok != c.ok {
			t.Errorf("%q: %v %v", c.header, d, ok)
		}
	}
}
