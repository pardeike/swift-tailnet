// Package tailnet manages the lifetime and status of an embedded tsnet server.
package tailnet

import (
	"context"
	"net/url"
	"sync"
	"time"

	"net/netip"
	"tailscale.com/ipn"
	"tailscale.com/tsnet"
)

// Status can contain a sensitive sign-in URL. Never log it.
type Status struct {
	Phase    string `json:"phase"`
	Address  string `json:"address,omitempty"`
	LoginURL string `json:"loginURL,omitempty"`
}

type Node struct {
	Server  *tsnet.Server
	listen  Listener
	notify  func()
	cancel  context.CancelFunc
	done    chan struct{}
	mu      sync.Mutex
	status  Status
	changed chan struct{}
}

// Listener starts an application listener and returns its shutdown function.
type Listener func(context.Context, *tsnet.Server, netip.Addr) (func(), error)

// Start takes ownership of server until Close. Optional callbacks run on the
// status goroutine and must not wait for Close.
func Start(server *tsnet.Server, listen Listener, notify func()) *Node {
	ctx, cancel := context.WithCancel(context.Background())
	n := &Node{Server: server, listen: listen, notify: notify, cancel: cancel, done: make(chan struct{}), changed: make(chan struct{}), status: Status{Phase: "starting"}}
	go n.run(ctx)
	return n
}

func (n *Node) run(ctx context.Context) {
	defer close(n.done)
	if err := n.Server.Start(); err != nil {
		n.set(Status{Phase: "failed"})
		return
	}
	defer n.Server.Close()
	lc, err := n.Server.LocalClient()
	if err != nil {
		n.set(Status{Phase: "failed"})
		return
	}
	watch, err := lc.WatchIPNBus(ctx, ipn.NotifyInitialState)
	if err != nil {
		n.set(Status{Phase: "failed"})
		return
	}
	defer watch.Close()
	var stopListening func()
	defer func() {
		if stopListening != nil {
			stopListening()
		}
	}()
	var status Status
	for {
		event, err := watch.Next()
		if err != nil {
			n.set(Status{Phase: "failed"})
			return
		}
		if event.State == nil && event.BrowseToURL == nil {
			continue
		}
		if event.State != nil {
			if *event.State != ipn.Running && stopListening != nil {
				stopListening()
				stopListening = nil
			}
			switch *event.State {
			case ipn.Running:
				ip, _ := n.Server.TailscaleIPs()
				if !ip.Is4() {
					status = Status{Phase: "starting"}
					break
				}
				if n.listen != nil && stopListening == nil {
					stopListening, err = n.listen(ctx, n.Server, ip)
					if err != nil {
						n.set(Status{Phase: "failed"})
						return
					}
				}
				status = Status{Phase: "connected", Address: ip.String()}
			case ipn.NeedsMachineAuth:
				status = Status{Phase: "approval"}
			case ipn.NeedsLogin:
				status = Status{Phase: "signIn", LoginURL: status.LoginURL}
			default:
				status = Status{Phase: "starting"}
			}
		}
		if event.BrowseToURL != nil && status.Phase != "connected" {
			u, err := url.Parse(*event.BrowseToURL)
			if err == nil && u.Scheme == "https" && u.Host == "login.tailscale.com" && u.User == nil {
				status = Status{Phase: "signIn", LoginURL: u.String()}
			}
		}
		n.set(status)
	}
}

func (n *Node) set(s Status) {
	n.mu.Lock()
	if n.status == s {
		n.mu.Unlock()
		return
	}
	n.status = s
	close(n.changed)
	n.changed = make(chan struct{})
	n.mu.Unlock()
	if n.notify != nil {
		n.notify()
	}
}

func (n *Node) Status() Status {
	if n == nil {
		return Status{Phase: "off"}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.status
}

// WaitStatus serves a user-initiated login or a change to the visible setup screen.
func (n *Node) WaitStatus(ctx context.Context, previousPhase string) Status {
	for {
		n.mu.Lock()
		s, changed := n.status, n.changed
		n.mu.Unlock()
		loginReady := s.LoginURL != "" || s.Phase == "connected" || s.Phase == "approval" || s.Phase == "failed"
		if (previousPhase == "" && loginReady) || (previousPhase != "" && s.Phase != previousPhase) {
			return s
		}
		select {
		case <-changed:
		case <-n.done:
			return Status{Phase: "off"}
		case <-ctx.Done():
			return s
		}
	}
}

func (n *Node) Logout() {
	if n.Status().Phase != "connected" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if lc, err := n.Server.LocalClient(); err == nil {
		_ = lc.Logout(ctx)
	}
}

func (n *Node) Close() { n.cancel(); <-n.done }
