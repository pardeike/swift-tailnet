package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/netip"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/types/key"
	"testing"
)

func TestDiscovery(t *testing.T) {
	peer := &ipnstate.PeerStatus{UserID: 1, HostName: "server", TailscaleIPs: []netip.Addr{netip.MustParseAddr("100.80.1.2")}}
	state := &ipnstate.Status{Self: &ipnstate.PeerStatus{UserID: 1}, Peer: map[key.NodePublic]*ipnstate.PeerStatus{{}: peer}}
	if serverAddress(state, "server", 8080) != "100.80.1.2:8080" {
		t.Fatal("owner peer missing")
	}
	peer.UserID = 2
	if serverAddress(state, "server", 8080) != "" {
		t.Fatal("other owner")
	}
	peer.UserID = 1
	peer.TailscaleIPs[0] = netip.MustParseAddr("192.168.1.2")
	if serverAddress(state, "server", 8080) != "" {
		t.Fatal("LAN address accepted")
	}
	peer.TailscaleIPs = []netip.Addr{netip.MustParseAddr("100.80.1.2"), netip.MustParseAddr("100.80.1.3")}
	if serverAddress(state, "server", 8080) != "" {
		t.Fatal("ambiguous address accepted")
	}
}

func TestRedirectAndOversize(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/large", 307)
			return
		}
		w.Write(make([]byte, limit+1))
	}))
	defer server.Close()
	if code, _, err := Exchange(t.Context(), nil, server.URL, "/redirect", nil); code != 307 || err != nil || hits != 1 {
		t.Fatal("followed redirect")
	}
	if _, _, err := Exchange(t.Context(), nil, server.URL, "/large", nil); err == nil {
		t.Fatal("accepted oversized response")
	}
}
