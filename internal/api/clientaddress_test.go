package api

import (
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientAddressTrustsOnlyKnownProxies(t *testing.T) {
	s := &Server{TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}}
	for _, c := range []struct{ peer, forwarded, want string }{
		{"203.0.113.9:5000", "1.1.1.1", "203.0.113.9"},   // a stranger's claim is ignored
		{"10.1.2.3:5000", "1.1.1.1", "1.1.1.1"},          // our proxy is believed
		{"10.1.2.3:5000", "6.6.6.6, 1.1.1.1", "1.1.1.1"}, // only what it added
		{"10.1.2.3:5000", "", "10.1.2.3"},
		{"10.1.2.3:5000", "nonsense", "10.1.2.3"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.peer
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := s.clientAddress(r); got != c.want {
			t.Errorf("%+v: got %s", c, got)
		}
	}
}

// Google's external load balancer appends TWO entries: the caller, then its own
// address. With its address trusted, the caller must be found, not the balancer.
func TestClientAddressSkipsProxiesInTheChain(t *testing.T) {
	s := &Server{TrustedProxies: []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),      // the last hop
		netip.MustParsePrefix("198.51.100.7/32"), // the load balancer's address
	}}
	for _, c := range []struct{ forwarded, want string }{
		{"203.0.113.9, 198.51.100.7", "203.0.113.9"},
		{"6.6.6.6, 203.0.113.9, 198.51.100.7", "203.0.113.9"}, // a forged entry stays ignored
		{"nonsense, 198.51.100.7", "10.1.2.3"},                // do not read past what we cannot parse
		{"198.51.100.7", "10.1.2.3"},                          // proxies only: nobody else is named
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "10.1.2.3:5000"
		r.Header.Set("X-Forwarded-For", c.forwarded)
		if got := s.clientAddress(r); got != c.want {
			t.Errorf("%q: got %s, want %s", c.forwarded, got, c.want)
		}
	}
}
