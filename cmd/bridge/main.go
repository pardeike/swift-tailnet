//go:build darwin

package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"encoding/json"
	"github.com/pardeike/swift-tailnet/httpapi"
	"github.com/pardeike/swift-tailnet/tailnet"
	"sync"
	"tailscale.com/tsnet"
	"tailscale.com/types/logger"
	"time"
)

var node *tailnet.Node
var gate sync.Mutex

type result struct {
	Phase string          `json:"phase"`
	Login string          `json:"login,omitempty"`
	Code  int             `json:"code,omitempty"`
	Body  json.RawMessage `json:"body,omitempty"`
}

type identity struct{ dir, hostname, service string }

var active identity

func perform(dir, hostname, service, peer string, port uint16, path, op, body string) result {
	gate.Lock()
	defer gate.Unlock()
	id := identity{dir, hostname, service}
	if dir == "" || hostname == "" || service == "" || peer == "" || port == 0 || (node != nil && active != id) {
		return result{Phase: "failed"}
	}
	store := tailnet.Keychain(service)
	if op == "logout" {
		if node != nil {
			node.Logout()
			node.Close()
			node = nil
		}
		if store.Forget() != nil {
			return result{Phase: "failed"}
		}
		return result{Phase: "off"}
	}
	if node == nil || node.Status().Phase == "failed" {
		if node != nil {
			node.Close()
		}
		active = id
		node = tailnet.Start(&tsnet.Server{Dir: dir, Hostname: hostname, Store: store, UserLogf: logger.Discard, Logf: logger.Discard}, nil, nil)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	state := node.WaitStatus(ctx, "")
	out := result{Phase: state.Phase}
	if state.Phase != "connected" {
		if op == "login" {
			out.Login = state.LoginURL
		}
		return out
	}
	if op == "read" || op == "save" || op == "login" {
		code, data, err := httpapi.Request(node.Server, peer, port, path, []byte(body))
		if err == nil {
			out.Code = code
			if json.Valid(data) {
				out.Body = data
			}
		}
	}
	return out
}

//export TailnetCall
func TailnetCall(dir, hostname, service, peer *C.char, port C.ushort, path, op, body *C.char) *C.char {
	b, _ := json.Marshal(perform(C.GoString(dir), C.GoString(hostname), C.GoString(service), C.GoString(peer), uint16(port), C.GoString(path), C.GoString(op), C.GoString(body)))
	return C.CString(string(b))
}
func main() {}
