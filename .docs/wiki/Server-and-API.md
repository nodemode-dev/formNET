# Server and API

`internal/server` is FormNET's loopback API and the host of its embedded window. It is the only way anything outside the proxy (the window, the desktop shell, the Android shell, scripts, `formnet mcp`) reads or changes FormNET. Its route list and the session rules live in the package comment at the top of `internal/server/server.go`, which is the reference; this page explains the shape.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/server/server.go` | The mux, the route list, the Host and Origin guards, the token check, the event stream, the embedded client |
| `internal/server/window_key.go` | The window key: printed to stdout for the desktop and Android shells, claimed once per run by a browser page |
| `internal/server/agent_gate.go` | The routes `formnet mcp`'s key may reach, and the hold on every change it asks for |
| `internal/server/approval_routes.go`, `internal/approval/desk.go` | The questions the window answers: deny, once, always, 90 seconds |
| `internal/server/data_routes.go` | Sessions, HAR import, the cURL export |
| `internal/server/rules_routes.go`, `protocol_routes.go`, `recipes.go`, `notices.go`, `curl_export.go` | Rules and breakpoints, upstream and protocol state, Setup's recipes, the third-party notices, cURL scripts |
| `cmd/formnet/ports.go` | Preferred ports 8760 and 8761, the takeover of a leftover FormNET, `<data>/endpoints.json` |
| `embed.go` | `web/dist` embedded into the binary |

## How it works

- **Loopback only.** Both listeners bind loopback; `internal/config` refuses anything else. Every request must carry a Host header for the loopback address (a DNS rebinding guard), and cross-site browser requests are refused on every route but the page itself.
- **Three keys.** The *session token* (`FORMNET_TOKEN`, or a new one written to `<data>/token` with mode 0600) reads: the page opens at the root address with `?token=` and the token, keeps it in `sessionStorage` (`web/src/session.ts`) and sends it as a bearer header; the stream and downloads pass it as a `token` query parameter. The *window key* is never written to disk; the desktop and Android shells read it from the server's stdout, and a browser page claims it once with the `#claim=` code in the address `formnet serve` logs. Every write, the questions and the terminal need it. The *agent key* (`<data>/agent-token`) reaches only the routes the MCP tools use, and each change made with it waits for the window.
- **No cookie, ever.** A cookie for 127.0.0.1 would reach every other local port.
- **Events.** `/api/stream` sends `flow.added`, `flow.updated`, `flow.cleared`, `flow.message` (at most 10 a second per flow), `machine.snapshot`, `breakpoint.paused`, `breakpoint.resumed`, `approval.asked`, `approval.done` and `ping`.
- **Filters.** `/api/flows`, the HAR, session and cURL exports share one filter set (status, method, type, sizes, durations, error, rules, throttled, from_session, process, focus, ignore, body), with a leading `!` to invert.
- **Ports.** `serve` asks for 8760 and 8761, asks an older FormNET on them to quit (`/api/quit` needs the token), and falls back to free ports. `<data>/endpoints.json` records the real ones for `formnet url`, `formnet mcp` and other apps.

## The contract

1. Never listen on a non-loopback address. The one exception is capture from other devices, which opens the proxy only, never this API.
2. Every route that serves recordings needs the session token. Never add one without it.
3. Only the window answers. A route that changes something needs the window key; a route `formnet mcp` needs goes on the agent gate's list, and a change there is asked in the window by the server, never by the agent.
4. The root certificate's private key is never served by any route; only the certificate, at /ca.pem.
5. A new route is added to the package comment's list in the same change, and to this page if it changes the shape.

## Gotchas

- A page opened with `formnet open` (or a second page) has the token but not the window key: it reads, and says it cannot change anything.
- A change sent without the page's Origin is refused, so scripts that used to change settings with the session token need the window since v0.12.0.
- The /healthz route needs no token and answers only product, version and proxy state.

## Related

[[Architecture]] · [[Agents-and-MCP]] · [[Flow-Store-and-Files]] · [[Window]]
