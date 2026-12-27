package local

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// deathNotice is how long to wait, after a request failed, for word that the
// program is no longer running.
const deathNotice = time.Second

// program is something that answers requests until it ends.
type program interface {
	http.RoundTripper
	// Ended is closed once the program is no longer running.
	Ended() <-chan struct{}
	// Stop ends the program and waits until it is gone.
	Stop()
}

// onDemand passes requests to a program that runs only while it is of use.
//
//	request ─► not running? start it ─► wait until it is ready ─► answer
//	                                       idle for long enough ─► stop it
//
// It is safe for concurrent use.
type onDemand struct {
	// start starts the program and returns once it can answer.
	start func() (program, error)
	idle  time.Duration

	mu      sync.Mutex
	current *run
	users   int
	lastUse time.Time
	timer   *time.Timer
}

// run is one time that the program runs.
type run struct {
	// ready is closed once program or err is set.
	ready   chan struct{}
	program program
	err     error
}

// newOnDemand returns an onDemand that stops the program after idle without use.
func newOnDemand(start func() (program, error), idle time.Duration) *onDemand {
	return &onDemand{start: start, idle: idle}
}

// Wake starts the program if it is not running, because it is about to be used.
func (d *onDemand) Wake() {
	d.take()
	d.release()
}

// Close stops the program now.
func (d *onDemand) Close() {
	d.mu.Lock()
	current := d.current
	d.current = nil
	d.mu.Unlock()
	if current != nil {
		current.stop()
	}
}

// RoundTrip passes on one request. If the program ends over it, as it can when
// the computer has slept and the graphics card forgot everything, the request
// goes to a new one.
func (d *onDemand) RoundTrip(request *http.Request) (*http.Response, error) {
	current := d.take()
	reply, err := current.send(request)
	if err != nil && request.Context().Err() == nil && request.GetBody != nil && current.died() {
		d.release()
		again := request.Clone(request.Context())
		if again.Body, err = request.GetBody(); err != nil {
			return nil, err
		}
		reply, err = d.take().send(again)
	}
	if err != nil {
		d.release()
		return nil, err
	}
	reply.Body = &watchedBody{ReadCloser: reply.Body, closed: sync.OnceFunc(d.release)}
	return reply, nil
}

// take returns the program that runs, or starts one. It stays until release.
func (d *onDemand) take() *run {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.users++
	if d.current == nil || d.current.isOver() {
		d.current = &run{ready: make(chan struct{})}
		go d.begin(d.current)
	}
	return d.current
}

// begin starts the program. If that fails, the next request tries again.
func (d *onDemand) begin(next *run) {
	next.program, next.err = d.start()
	close(next.ready)
	if next.err == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.current == next {
		d.current = nil
	}
}

// release says that a request is done. After the last one, the time runs.
func (d *onDemand) release() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.users--
	d.lastUse = time.Now()
	if d.users > 0 {
		return
	}
	if d.timer == nil {
		d.timer = time.AfterFunc(d.idle, func() { d.stopAfter(d.idle) })
	} else {
		d.timer.Reset(d.idle)
	}
}

// Rest stops the program now, unless it is being used.
func (d *onDemand) Rest() {
	d.stopAfter(0)
}

// IsRunning reports whether the program runs, or is about to.
func (d *onDemand) IsRunning() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current != nil
}

// settle waits for the program, if it is being started.
func (d *onDemand) settle() {
	d.mu.Lock()
	current := d.current
	d.mu.Unlock()
	if current != nil {
		<-current.ready
	}
}

// stopAfter stops the program, unless it was used in the last while.
func (d *onDemand) stopAfter(while time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.current == nil || d.users > 0 || time.Since(d.lastUse) < while {
		return
	}
	go d.current.stop()
	d.current = nil
}

// send waits until the program is ready and passes on a request.
func (r *run) send(request *http.Request) (*http.Response, error) {
	select {
	case <-r.ready:
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
	if r.err != nil {
		return nil, r.err
	}
	return r.program.RoundTrip(request)
}

// isOver reports whether the program ran and ended.
func (r *run) isOver() bool {
	select {
	case <-r.ready:
	default:
		return false
	}
	if r.err != nil {
		return true
	}
	select {
	case <-r.program.Ended():
		return true
	default:
		return false
	}
}

// died reports whether the program ended after it had been ready, now that a
// request to it has failed.
func (r *run) died() bool {
	select {
	case <-r.ready:
	default:
		return false
	}
	if r.err != nil {
		return false
	}
	select {
	case <-r.program.Ended():
		return true
	case <-time.After(deathNotice):
		return false
	}
}

// stop ends the program, once it has started.
func (r *run) stop() {
	<-r.ready
	if r.err == nil {
		r.program.Stop()
	}
}

// watchedBody is a reply that tells when it has been read.
type watchedBody struct {
	io.ReadCloser
	closed func()
}

// Close closes the reply.
func (b *watchedBody) Close() error {
	defer b.closed()
	return b.ReadCloser.Close()
}
