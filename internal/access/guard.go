package access

import (
	"crypto/sha256"
	"net/netip"
	"sync"
	"time"
)

const (
	// window is how long a wrong key counts.
	window = 10 * time.Minute
	// mostVisitors bounds the memory that strangers can take up.
	mostVisitors = 10000
	// homeNetwork is the part of an IPv6 address that stays the same for one
	// client, which has all of the addresses below it.
	homeNetwork = 64
)

// Limits are how much guessing is put up with.
type Limits struct {
	// WrongKeys is how many different wrong keys an address may try in ten minutes.
	WrongKeys int
	// Ban is how long the address is shut out after that.
	Ban time.Duration
}

// Guard remembers who tries wrong keys. Only different ones count: a client that
// keeps sending one wrong key has a typo in its settings, and is not guessing.
// It is safe for concurrent use.
type Guard struct {
	limits Limits
	now    func() time.Time

	mu       sync.Mutex
	visitors map[netip.Prefix]*visitor
}

// visitor is an address that tried a wrong key.
type visitor struct {
	wrong map[[sha256.Size]byte]struct{}
	// until is when this can be forgotten: the end of the window, or of the ban.
	until  time.Time
	banned bool
}

// NewGuard returns a Guard that goes by the time that now returns.
func NewGuard(limits Limits, now func() time.Time) *Guard {
	return &Guard{limits: limits, now: now, visitors: map[netip.Prefix]*visitor{}}
}

// Banned returns how much longer an address is shut out, or 0 if it is not.
func (g *Guard) Banned(from netip.Addr) time.Duration {
	g.mu.Lock()
	defer g.mu.Unlock()
	if known := g.known(network(from)); known != nil && known.banned {
		return known.until.Sub(g.now())
	}
	return 0
}

// WrongKey notes that an address tried a wrong key, and reports whether that
// was one too many.
func (g *Guard) WrongKey(from netip.Addr, key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	who := network(from)
	known := g.known(who)
	if known == nil {
		g.makeRoom()
		known = &visitor{wrong: map[[sha256.Size]byte]struct{}{}, until: g.now().Add(window)}
		g.visitors[who] = known
	}
	if known.banned {
		return true
	}
	known.wrong[sha256.Sum256([]byte(key))] = struct{}{}
	if len(known.wrong) < g.limits.WrongKeys {
		return false
	}
	known.banned = true
	known.wrong = nil
	known.until = g.now().Add(g.limits.Ban)
	return true
}

// RightKey forgets the wrong keys of an address: it was a typo.
func (g *Guard) RightKey(from netip.Addr) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.visitors, network(from))
}

// known returns what is remembered about a network, if that still counts.
func (g *Guard) known(who netip.Prefix) *visitor {
	known := g.visitors[who]
	if known != nil && !g.now().Before(known.until) {
		delete(g.visitors, who)
		return nil
	}
	return known
}

// makeRoom keeps the number of visitors bounded. It forgets those that no
// longer count, and otherwise one that is not banned, if there is one.
func (g *Guard) makeRoom() {
	if len(g.visitors) < mostVisitors {
		return
	}
	var forget netip.Prefix
	for who, known := range g.visitors {
		if !g.now().Before(known.until) {
			delete(g.visitors, who)
		} else if !known.banned || !forget.IsValid() {
			forget = who
		}
	}
	if len(g.visitors) >= mostVisitors {
		delete(g.visitors, forget)
	}
}

// network returns what counts as one visitor.
func network(address netip.Addr) netip.Prefix {
	bits := address.BitLen()
	if address.Is6() {
		bits = homeNetwork
	}
	who, _ := address.Prefix(bits)
	return who
}
