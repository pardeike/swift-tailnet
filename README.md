# SwiftTailnet

Connect a Swift app to a JSON service on your tailnet. Each app signs in as its own Tailscale node. The device VPN stays available.

The Swift package supports arm64 on iOS 18+, iOS Simulator and macOS 15+. It embeds [tsnet](https://pkg.go.dev/tailscale.com/tsnet) through a static XCFramework. This is an independent project.

## Install

Add `https://github.com/pardeike/swift-tailnet.git` in Xcode and select **SwiftTailnet**. In Package.swift, use these entries in the package and target dependencies.

```swift
.package(url: "https://github.com/pardeike/swift-tailnet.git", exact: "0.1.0")
.product(name: "SwiftTailnet", package: "swift-tailnet")
```

Use a signed app with Keychain access. Add a local network usage description. A sandboxed Mac app needs network access.

## Connect

```swift
import SwiftTailnet

struct Reading: Decodable, Sendable {
    let value: Double
}

let client = TailnetClient(
    hostname: "meter-phone",
    service: "org.example.meter.tailnet",
    peer: "meter-server",
    port: 8080,
    path: "/reading"
)
let response = try await client.send(.login, as: Reading.self)
```

If `response.login` contains a URL, open it in the browser after the user requests sign-in. Keep the URL out of logs. When the app returns to the foreground, call `.get`. If the node was already connected, `.login` includes the first GET.

- Check `phase` for sign-in or device approval. A connected node can still have an unreachable peer.
- Check `code` for the HTTP status. A missing code means there was no usable response. Successful JSON responses up to 2 MiB decode into `body`.
- Use `.post(try JSONEncoder().encode(value))` to submit JSON. The client never follows redirects.
- Use `.logout` to stop the node and delete its local credentials. Reserve a separate Keychain service for it.

The Swift bridge serializes requests on one node per process. All clients in that process must share the same hostname and Keychain service. Avoid linking a second Go runtime into the app.

## Serve requests

The client selects one untagged peer by hostname and owner from the tailnet map. It connects over IPv4 through tsnet. Hostnames alone do not authenticate an application. Enforce access on the server and in the tailnet policy.

Go applications can import [tailnet](tailnet) for node startup, status changes, listener lifetime and Apple Keychain storage. Pass a configured `*tsnet.Server` to `tailnet.Start`. The optional listener callback receives the server and its tailnet address. Return a cleanup function that closes the listener. Call `Close` on the node when done.

## Build from source

On an Apple silicon Mac with Xcode and Go 1.27.4 or newer, run `./run`. It tests the Go code, builds the three slices and runs Swift tests against the local archive. See [third-party notices](THIRD_PARTY_NOTICES.txt) for bundled dependencies.
