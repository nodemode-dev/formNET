# Proxy

The proxy is what FormNET records through: an HTTP forward proxy with CONNECT tunnels and TLS interception from a local root, plus the hooks that change traffic (rules, breakpoints, throttle) and the two optional network edges (capture from other devices, an upstream proxy). Every exchange becomes a `Flow` in the Store ([[Flow-Store-and-Files]]).

## Layout

| Path | What lives there |
| --- | --- |
| `internal/proxy/proxy.go` | The listener, the guard against FormNET's own addresses and loopback reached by name, the per-connection dispatch |
| `internal/proxy/http.go`, `tunnel.go`, `connect.go`, `h2.go` | Plain forwarding, opaque tunnels, TLS interception, HTTP/2 to clients |
| `internal/proxy/capture.go`, `session.go`, `status.go` | Body capture up to the limit (gzip, deflate, br and zstd decoded for display), byte and time accounting, proxy status |
| `internal/proxy/websocket.go`, `wsframes.go` | WebSocket upgrade and per-message capture (64 KB per message kept) |
| `internal/proxy/resend.go` | Resend a captured or edited request as a new flow |
| `internal/proxy/rules_hook.go`, `breakpoints.go`, `traffic.go` | Rules, breakpoints (60 seconds by default, a cap on how many wait) and the throttle hook |
| `internal/proxy/remote.go` | Capture from other devices: the extra listeners, the allow list, `http://formnet.cert/` |
| `internal/proxy/upstream.go` | HTTP, HTTPS or SOCKS5 upstream with a bypass list |
| `internal/proxy/guard.go` | Address checks shared by the paths above |
| `internal/ca/` | The root (made on first run in the data folder, key mode 0600), per-host leaves, trust checks and trust commands per platform |
| `internal/rules/` | `rules.go` (the rule model and validation, kept in `<data>/rules.json`), `match.go` (the one matcher), `local.go` (Map Local) |
| `internal/throttle/throttle.go` | Token buckets and the presets: 3G 750/250 kbit/s and 100 ms, 4G 4000/3000 and 20 ms, Slow Wi-Fi 1500/750 and 40 ms |
| `internal/sysproxy/` | The system proxy switch for macOS (`networksetup`) and Windows (registry), with `<data>/sysproxy.json` to restore |

## How it works

1. A client connects to the proxy. Remote clients are accepted only on the remote listeners and only from the allow list; any other client is closed before anything is read.
2. **Plain HTTP:** the request is read, rules may rewrite, map or block it, a request breakpoint may pause it, then it is sent (directly or through the upstream) and the response comes back through the response hooks.
3. **CONNECT:** with interception off, not trusted (in Auto), or a passthrough host, the tunnel is spliced and only host and bytes are counted. Otherwise TLS is terminated with a leaf for the host, ALPN offers h2 and HTTP/1.1, and each inner request goes through step 2. A client that refuses the leaf becomes a flow of kind refused.
4. **Interception mode** is Auto (open HTTPS while the root is trusted, stop when it no longer is), On or Off, from `FORMNET_INTERCEPT` or `<data>/settings.json`. The UI wording follows the same rule.
5. **Throttle** wraps the client side of matching connections in token buckets; latency is added per exchange.

## The contract

1. The proxy never connects to FormNET's own addresses, and never to a loopback address reached through a host name. Private ranges stay reachable.
2. HTTPS is opened only when the root is trusted or interception is On. Keep the behaviour and the window's wording in step.
3. Flows are values: build a new `Flow` for every change and hand it to the Store; never edit a stored one.
4. Capture from other devices opens the proxy only, needs at least one allow entry, and is off by default.
5. The upstream proxy never receives loopback or localhost traffic, and FormNET reads none of `HTTP_PROXY`, `HTTPS_PROXY` or `NO_PROXY` itself.
6. A breakpoint always ends: continued, aborted, timed out or released when its program goes away.

## Gotchas

- Rules change HTTPS only where it is opened; a tunnelled host passes untouched.
- Map Local refuses FormNET's data folder and anything inside it, and answers 403 for a path that leaves the chosen folder.
- Programs that pin certificates fail under interception; the passthrough list is the fix, and the detail pane offers it.
- On Android the proxy binds `127.0.0.1:8761` on the device, and only apps that follow the Wi-Fi or their own proxy setting are recorded.

## Related

[[Architecture]] · [[Flow-Store-and-Files]] · [[Manual-Capture-and-HTTPS]] · [[Manual-Rules-Breakpoints-Throttle]]
