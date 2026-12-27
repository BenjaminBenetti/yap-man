package access

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// forwardedFor is the header in which each proxy adds who it got a request from.
const forwardedFor = "X-Forwarded-For"

// Proxies are the addresses of the reverse proxies in front of the server. Only
// what they say about a client is believed: anyone can send the header.
type Proxies []netip.Prefix

// Client returns the address a request really comes from. Each proxy adds the
// address it sees to the end of the header, so it is read from the end, for as
// long as a trusted proxy wrote it:
//
//	X-Forwarded-For: made up, client, proxy 1      connection from: proxy 2
//	                          ▲ first one that is not a proxy  ◄──────────┘
func (p Proxies) Client(r *http.Request) netip.Addr {
	client := parseAddress(r.RemoteAddr)
	said := strings.Split(strings.Join(r.Header.Values(forwardedFor), ","), ",")
	for _, entry := range slices.Backward(said) {
		if !p.trusts(client) {
			break
		}
		before := parseAddress(strings.TrimSpace(entry))
		if !before.IsValid() {
			break
		}
		client = before
	}
	return client
}

// ignores reports whether a request names a client in a way that is not
// believed. Either someone made it up, or a proxy is missing from the settings.
func (p Proxies) ignores(r *http.Request) bool {
	return r.Header.Get(forwardedFor) != "" && !p.trusts(parseAddress(r.RemoteAddr))
}

// trusts reports whether address is one of the proxies.
func (p Proxies) trusts(address netip.Addr) bool {
	return slices.ContainsFunc(p, func(proxy netip.Prefix) bool { return proxy.Contains(address) })
}

// parseAddress reads an address with or without a port. It returns the zero
// Addr if text is not an address.
func parseAddress(text string) netip.Addr {
	address, err := netip.ParseAddr(text)
	if err != nil {
		withPort, _ := netip.ParseAddrPort(text)
		address = withPort.Addr()
	}
	return address.Unmap().WithZone("")
}
