package configuration

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestPoll(t *testing.T) {
	var l Live
	_ = l.Apply(Config{Version: 1, TimeoutMs: 100})
	var n atomic.Int32
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		l.Poll(func() (Config, error) {
			return Config{Version: int(n.Add(1)) + 1, TimeoutMs: 200}, nil
		}, time.Millisecond, stop, func(string) {})
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	close(stop)
	<-done
	if l.Get().TimeoutMs != 200 {
		t.Fatalf("pas appliqué : %+v", l.Get())
	}
}
