// Package httpapi exchanges JSON with a same-owner peer inside tsnet.
package httpapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"
)

const limit = 2 << 20

var shared = netip.MustParsePrefix("100.64.0.0/10")

func serverAddress(status *ipnstate.Status, host string, port uint16) string {
	if status.Self == nil || status.Self.UserID == 0 {
		return ""
	}
	var addr string
	for _, peer := range status.Peer {
		if peer == nil || (peer.Tags != nil && peer.Tags.Len() > 0) || peer.HostName != host || peer.UserID != status.Self.UserID || peer.AltSharerUserID != 0 {
			continue
		}
		for _, ip := range peer.TailscaleIPs {
			if !shared.Contains(ip) {
				continue
			}
			if addr != "" {
				return ""
			}
			addr = net.JoinHostPort(ip.String(), strconv.Itoa(int(port)))
		}
	}
	return addr
}

func Request(server *tsnet.Server, host string, port uint16, path string, body []byte) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	lc, err := server.LocalClient()
	if err != nil {
		return 0, nil, err
	}
	state, err := lc.Status(ctx)
	if err != nil {
		return 0, nil, err
	}
	addr := serverAddress(state, host, port)
	if addr == "" {
		return 0, nil, errors.New("expected one same-owner peer")
	}
	return Exchange(ctx, server.Dial, "http://"+addr, path, body)
}

// HTTP framing runs only inside authenticated tsnet or on a fixed loopback hop.
// One request, no redirect, proxy, cookies, or caller-selected destination.
func Exchange(ctx context.Context, dial func(context.Context, string, string) (net.Conn, error), base, path string, body []byte) (int, []byte, error) {
	if !strings.HasPrefix(path, "/") {
		return 0, nil, errors.New("expected absolute path")
	}
	method := "GET"
	if len(body) > 0 {
		method = "POST"
	}
	r, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", base)
	}
	transport := http.Transport{DialContext: dial, DisableKeepAlives: true, DisableCompression: true}
	res, err := transport.RoundTrip(r)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res.StatusCode, nil, nil
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if len(b) > limit {
		return 0, nil, errors.New("response too large")
	}
	return res.StatusCode, b, err
}
