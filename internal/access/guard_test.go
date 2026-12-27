package access

import (
	"net/netip"
	"strconv"
	"testing"
	"time"
)

// clock is a time that only passes when told to.
type clock struct{ time time.Time }

// now returns the time.
func (c *clock) now() time.Time { return c.time }

// newTestGuard returns a Guard that puts up with two wrong keys.
func newTestGuard() (*Guard, *clock) {
	clock := &clock{time: time.Unix(1000, 0)}
	return NewGuard(Limits{WrongKeys: 3, Ban: time.Hour}, clock.now), clock
}

// guess tries a number of different wrong keys and returns whether the last one
// was one too many.
func guess(guard *Guard, from string, keys int) bool {
	banned := false
	for n := range keys {
		banned = guard.WrongKey(netip.MustParseAddr(from), "guess "+strconv.Itoa(n))
	}
	return banned
}

// TestGuessing checks that guessing gets an address shut out, and only that
// address, until the ban is over.
func TestGuessing(t *testing.T) {
	const guesser, other = "203.0.113.7", "203.0.113.8"
	guard, clock := newTestGuard()
	if guess(guard, guesser, 2) || guard.Banned(netip.MustParseAddr(guesser)) != 0 {
		t.Error("shut out too early")
	}
	if !guess(guard, guesser, 3) || guard.Banned(netip.MustParseAddr(guesser)) != time.Hour {
		t.Error("not shut out")
	}
	if guard.Banned(netip.MustParseAddr(other)) != 0 {
		t.Error("someone else is shut out")
	}
	clock.time = clock.time.Add(time.Hour)
	if guard.Banned(netip.MustParseAddr(guesser)) != 0 || guess(guard, guesser, 2) {
		t.Error("still shut out after the ban")
	}
}

// TestNotGuessing checks what never gets an address shut out.
func TestNotGuessing(t *testing.T) {
	from := netip.MustParseAddr("203.0.113.7")
	guard, clock := newTestGuard()
	for range 1000 {
		if guard.WrongKey(from, "typo") {
			t.Fatal("shut out for one wrong key in the settings")
		}
	}
	guess(guard, from.String(), 1)
	guard.RightKey(from)
	if guess(guard, from.String(), 2) {
		t.Error("typos count after the right key")
	}
	clock.time = clock.time.Add(window)
	if guess(guard, from.String(), 2) {
		t.Error("old wrong keys still count")
	}
}

// TestIPv6 checks that a client cannot get around a ban with its many addresses.
func TestIPv6(t *testing.T) {
	guard, _ := newTestGuard()
	guess(guard, "2001:db8:1:2::1", 3)
	if guard.Banned(netip.MustParseAddr("2001:db8:1:2:ffff::9")) == 0 {
		t.Error("another address of the same client gets in")
	}
	if guard.Banned(netip.MustParseAddr("2001:db8:1:3::1")) != 0 {
		t.Error("someone else is shut out")
	}
}

// TestManyVisitors checks that memory stays bounded, and that a flood of
// strangers does not lift a ban.
func TestManyVisitors(t *testing.T) {
	guard, _ := newTestGuard()
	guess(guard, "203.0.113.7", 3)
	address := netip.MustParseAddr("10.0.0.0")
	for range mostVisitors + 100 {
		address = address.Next()
		guard.WrongKey(address, "x")
	}
	if len(guard.visitors) > mostVisitors {
		t.Errorf("remembers %d visitors", len(guard.visitors))
	}
	if guard.Banned(netip.MustParseAddr("203.0.113.7")) == 0 {
		t.Error("the ban was lifted")
	}
}
