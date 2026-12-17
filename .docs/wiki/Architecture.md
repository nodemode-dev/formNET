# Architecture

FormNET is one Go program with three faces: an HTTP and HTTPS proxy, a machine-wide connection reader, and a loopback API that serves the window. Everything else is a shell around that program: the Tauri desktop window, the Android WebView, a browser tab, or an agent talking MCP.

```
                   programs on this computer (and, if allowed, other devices)
                                       |
                                       v  127.0.0.1:8761
 internal/machine  ---->  +-----------------------------+  <----  internal/ca (root, leaves)
 (lsof, /proc,            |  internal/proxy             |  <----  internal/rules, internal/throttle
  netstat, nettop)        |  -> internal/flow Store     |  ---->  upstream proxy (optional)
                          +-----------------------------+
                                       |
                                       v  127.0.0.1:8760 (token, window key, agent key)
                          +-----------------------------+
                          |  internal/server (API, SSE, |  <----  formnet mcp (internal/mcp, stdio)
                          |  embedded web/dist)         |  <----  scripts (session token, read only)
                          +-----------------------------+
                             |            |           |
                  src-tauri window   browser tab   Android WebView (android/)
```

## The parts

| Part | Where | Role |
| --- | --- | --- |
| Command | `cmd/formnet/` | `serve` (default), `url`, `open`, `ca`, `snapshot`, `sysproxy`, `mcp`, `agents sync` and `agents check`, `version`, `help`; `ports.go` picks ports, takes over a leftover FormNET and writes `<data>/endpoints.json`; `keys.go` opens the key store |
| Proxy | `internal/proxy/`, `internal/ca/`, `internal/rules/`, `internal/throttle/` | Forwarding, CONNECT, TLS interception, HTTP/2, WebSocket frames, rules, breakpoints, throttle, other devices, upstream ([[Proxy]]) |
| Record | `internal/flow/` | The bounded Store, host summaries, HAR, sessions, redaction, search ([[Flow-Store-and-Files]]) |
| Machine | `internal/machine/` | The connection table and owning processes per platform ([[Machine-View]]) |
| API | `internal/server/`, `internal/approval/` | Routes, tokens, the agent gate, the event stream, the embedded client ([[Server-and-API]]) |
| Settings and keys | `internal/settings/`, `internal/formsecrets/`, `internal/providers/`, `internal/userfile/`, `internal/config/` | `settings.json`, the key store, providers, user-only files, `FORMNET_*` ([[Keys-and-Providers]]) |
| System proxy | `internal/sysproxy/` | Points macOS or Windows at FormNET and restores it |
| Agents | `internal/mcp/`, `internal/agents/`, `internal/agentlookup/`, `internal/terminal/` | MCP server, the skill generator, the agent finder, the terminal engine ([[Agents-and-MCP]]) |
| Window | `web/` | Vanilla TypeScript and Vite client, embedded through `embed.go` ([[Window]]) |
| Desktop shell | `src-tauri/` | Splash, server sidecar, window, titlebar, downloads ([[Desktop-Shell]]) |
| Android shell | `android/`, `setup/build_android` | The server as `libformnet_server.so` behind a WebView ([[Android]]) |
| Skills | `.claude/skills/formnet-inspector/`, `.agents/skills/`, `agents/` | The skill pack, its mirror, the manifest and tool table |

## Top-level folders

| Path | What it is |
| --- | --- |
| `cmd/` | The `formnet` command |
| `internal/` | Every Go package, and `internal/HASHOUT_LOG.md` |
| `web/` | The window: `web/src/`, `web/public/`, `web/tests/window/`, `web/dist/` (built, embedded) |
| `src-tauri/` | The desktop shell |
| `android/` | The Android shell (Gradle project) |
| `setup/` | `build_android` |
| `tools/` | `build_desktop`, `notices.py` and its tests, `collect_licenses.py`, the licence texts |
| `agents/` | `manifest.json` and `tools.json`, written by `formnet agents sync` |
| `licenses/` | Licence texts shipped with the app, including `licenses/rust/` |
| `assets/`, `docs/images/` | The app icon and the README pictures |
| `embed.go`, `notices_test.go` | The embedded client and the notices check |
| `Makefile`, `build_app`, `build_app.bat` | Builds |

## How a request flows

1. A program sends a request to `127.0.0.1:8761`. The proxy (`internal/proxy/proxy.go`) refuses connections to FormNET's own addresses and to loopback reached through a host name.
2. Plain HTTP is forwarded (`http.go`). A CONNECT is tunnelled (`tunnel.go`) unless the root is trusted (or interception is On) and the host is not in the passthrough list; then `connect.go` terminates TLS with a leaf from `internal/ca` and speaks HTTP/2 or HTTP/1.1 to the client (`h2.go`).
3. Rules (`rules_hook.go`), breakpoints (`breakpoints.go`) and the throttle (`traffic.go`) act on the exchange. The upstream proxy (`upstream.go`) carries the outgoing connection when it is on.
4. Each change makes a new `Flow` value handed to the Store (`internal/flow/store.go`), which notifies subscribers.
5. `internal/server` turns Store events into server-sent events on `/api/stream`; the window (`web/src/live.ts`) patches its tables in place.
6. The process behind the client port is named by `internal/machine` (`attribute.go`).

## How a change from an agent flows

1. The agent calls an MCP tool on `formnet mcp`, which reads `<data>/endpoints.json` and uses `<data>/agent-token`.
2. The server's agent gate (`internal/server/agent_gate.go`) lets reads through and holds any change.
3. `internal/approval` posts the question; the window shows `web/src/ui/approval-dialog.ts`.
4. Only the window key can answer (Deny, Allow once, Always for this tool). No answer in 90 seconds is a denial.

## Related

[[Server-and-API]] · [[Proxy]] · [[Window]] · [[Desktop-Shell]] · [[Android]]
