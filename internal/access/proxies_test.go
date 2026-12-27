package access

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// TestClient checks whose word is taken for where a request comes from.
func TestClient(t *testing.T) {
	proxies := Proxies{netip.MustParsePrefix("10.42.0.0/16"), netip.MustParsePrefix("127.0.0.1/32")}
	tests := []struct {
		name, peer string
		said       []string
		want       string
	}{
		{"no proxy", "203.0.113.7:5000", nil, "203.0.113.7"},
		{"made up by the client itself", "203.0.113.7:5000", []string{"198.51.100.1"}, "203.0.113.7"},
		{"behind a proxy", "10.42.0.3:5000", []string{"203.0.113.7"}, "203.0.113.7"},
		{"behind two", "127.0.0.1:5000", []string{"203.0.113.7, 10.42.0.3"}, "203.0.113.7"},
		{"two headers", "127.0.0.1:5000", []string{"203.0.113.7", "10.42.0.3"}, "203.0.113.7"},
		{"made up, and passed on by a proxy", "10.42.0.3:5000", []string{"198.51.100.1, 203.0.113.7"}, "203.0.113.7"},
		{"nonsense passed on by a proxy", "10.42.0.3:5000", []string{"198.51.100.1, hello"}, "10.42.0.3"},
		{"a proxy that says nothing", "10.42.0.3:5000", nil, "10.42.0.3"},
		{"with a port", "10.42.0.3:5000", []string{"203.0.113.7:4711"}, "203.0.113.7"},
		{"IPv6", "10.42.0.3:5000", []string{"[2001:db8::7]:4711"}, "2001:db8::7"},
		{"IPv4 written as IPv6", "[::ffff:10.42.0.3]:5000", []string{"::ffff:203.0.113.7"}, "203.0.113.7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.peer
			r.Header["X-Forwarded-For"] = tt.said
			if got := proxies.Client(r).String(); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
