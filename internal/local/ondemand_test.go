package local

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// fakeProgram answers each request with its own body.
type fakeProgram struct {
	ended chan struct{}
	// dies makes it end over the next request.
	dies atomic.Bool
}

// RoundTrip answers, or dies.
func (f *fakeProgram) RoundTrip(request *http.Request) (*http.Response, error) {
	if f.dies.Load() {
		close(f.ended)
		return nil, errors.New("connection reset")
	}
	return &http.Response{StatusCode: http.StatusOK, Body: request.Body}, nil
}

// Ended is closed when it has ended.
func (f *fakeProgram) Ended() <-chan struct{} { return f.ended }

// Stop ends it.
func (f *fakeProgram) Stop() { close(f.ended) }

// starter starts fake programs, which takes 2 seconds.
type starter struct {
	started []*fakeProgram
	fails   bool
}

// start starts one.
func (s *starter) start() (program, error) {
	time.Sleep(2 * time.Second)
	if s.fails {
		return nil, errors.New("no memory")
	}
	next := &fakeProgram{ended: make(chan struct{})}
	s.started = append(s.started, next)
	return next, nil
}

// isRunning reports whether the last program that was started still runs.
func (s *starter) isRunning() bool {
	synctest.Wait()
	if len(s.started) == 0 {
		return false
	}
	select {
	case <-s.started[len(s.started)-1].ended:
		return false
	default:
		return true
	}
}

// ask sends "hello", and returns what comes back.
func ask(t *testing.T, through http.RoundTripper) (string, error) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://local/", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	reply, err := through.RoundTrip(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = reply.Body.Close() }()
	body, err := io.ReadAll(reply.Body)
	return string(body), err
}

// TestOnDemand runs the program from the first use until 15 minutes after the last.
func TestOnDemand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		from := &starter{}
		d := newOnDemand(from.start, 15*time.Minute)
		if from.isRunning() {
			t.Error("it runs before it is of use")
		}
		for range 3 {
			if got, err := ask(t, d); got != "hello" || err != nil {
				t.Errorf("got %q, %v", got, err)
			}
			time.Sleep(14 * time.Minute)
		}
		if !from.isRunning() || len(from.started) != 1 {
			t.Errorf("running: %v, started %d times", from.isRunning(), len(from.started))
		}
		time.Sleep(2 * time.Minute)
		if from.isRunning() {
			t.Error("it still runs after 16 minutes without use")
		}
		d.Wake()
		time.Sleep(3 * time.Second)
		if !from.isRunning() || len(from.started) != 2 {
			t.Error("it does not run again after a wake")
		}
		time.Sleep(16 * time.Minute)
		if from.isRunning() {
			t.Error("it still runs after a wake that nothing followed")
		}
	})
}

// TestOnDemandLongRequest keeps the program while a reply is being read.
func TestOnDemandLongRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		from := &starter{}
		d := newOnDemand(from.start, time.Minute)
		request, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://local/", strings.NewReader("hello"))
		reply, err := d.RoundTrip(request)
		if err != nil {
			t.Fatal(err)
		}
		d.Wake()
		time.Sleep(10 * time.Minute)
		if !from.isRunning() {
			t.Error("it was stopped in the middle of a reply")
		}
		_ = reply.Body.Close()
		_ = reply.Body.Close()
		time.Sleep(2 * time.Minute)
		if from.isRunning() {
			t.Error("it still runs")
		}
	})
}

// TestOnDemandTrouble recovers when the program dies or does not start.
func TestOnDemandTrouble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		from := &starter{fails: true}
		d := newOnDemand(from.start, time.Minute)
		if _, err := ask(t, d); err == nil || err.Error() != "no memory" {
			t.Errorf("when it does not start: %v", err)
		}
		from.fails = false
		if got, err := ask(t, d); got != "hello" || err != nil {
			t.Errorf("the next time: %q, %v", got, err)
		}
		from.started[0].dies.Store(true)
		if got, err := ask(t, d); got != "hello" || err != nil || len(from.started) != 2 {
			t.Errorf("when it dies: %q, %v, started %d times", got, err, len(from.started))
		}
		d.Close()
		if from.isRunning() {
			t.Error("it still runs after Close")
		}
	})
}

// TestRest stops the program at once, but not while it is being used.
func TestRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		from := &starter{}
		d := newOnDemand(from.start, 15*time.Minute)
		d.take()
		d.settle()
		if d.Rest(); !d.IsRunning() || !from.isRunning() {
			t.Error("it was stopped while it was used")
		}
		d.release()
		if d.Rest(); d.IsRunning() || from.isRunning() {
			t.Error("it still runs")
		}
		if _, err := ask(t, d); err != nil || len(from.started) != 2 {
			t.Errorf("the next time: %v, started %d times", err, len(from.started))
		}
		d.Close()
	})
}
