# Flow Store and Files

`internal/flow` is FormNET's record: the `Flow` value, the bounded in-memory `Store`, per-host summaries, the known-host labels, and every file format FormNET reads or writes (HAR 1.2, `.formnet` sessions, cURL scripts) with the redaction that keeps secrets out of exports.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/flow/flow.go` | The `Flow` value: kind (http, tunnel, websocket, refused), request and response, sizes, timings, TLS, client process, rule and throttle marks, `from_session` |
| `internal/flow/store.go` | The `Store`: newest flows in arrival order, bounded by a flow count (`FORMNET_FLOW_LIMIT`, 5000) and a byte budget for captured bodies; counted subscriptions and an epoch |
| `internal/flow/search.go` | The server-side filters and the body search behind `/api/flows` and the exports |
| `internal/flow/classify.go` | Known-host labels (reading aids, never verdicts) |
| `internal/flow/messages.go` | WebSocket messages per flow, bounded; evicted messages keep their counts |
| `internal/flow/har.go`, `harimport.go` | Streaming HAR 1.2 export, HAR import (entries become flows marked imported) |
| `internal/flow/redact.go`, `redact_har.go`, `redact_json.go` | Secret redaction for HAR and cURL exports and for what agents read |
| `internal/flow/session.go` | `.formnet` session files: every flow with bodies and messages, gzip |
| `internal/flow/owner.go` | Naming the program behind a client address on kept flows, as new values, once the machine view answers |
| `internal/server/data_routes.go`, `curl_export.go` | The routes that save, list, open, import and export |

## How it works

- **The Store** keeps values. A change to an exchange is a new `Flow` with the same id, handed to `Store` which replaces, notifies subscribers (the event stream) and evicts the oldest flows past either bound. The Store's epoch names its lifetime, so a window that sees a new epoch (a restarted server) reloads instead of mixing two recordings.
- **Bodies** are captured up to `FORMNET_BODY_LIMIT` (262144 bytes) each and marked when cut. The body search reads at most a fixed amount per request and says when it was cut.
- **HAR export** streams the matching flows. By default the values of credential headers (Authorization, Proxy-Authorization, Cookie, Set-Cookie, and headers named like a token, key, secret, password or session), every cookie, query, form and JSON body fields with such names, URL user parts and nameless query parts read `[redacted]`; the log comment and the `X-Formnet-Redacted` trailer list what was. `secrets=1` keeps everything; agents can never ask for it.
- **Sessions** are saved by the server into `<data>/sessions/<name>.formnet` (never replacing a file), listed with their flow count, size and app version, and opened by name or from an uploaded file. Opening replaces the Store's flows with the file's, marked `from_session`. `/api/session/export` streams the same format as a download.
- **cURL export** writes one command per matching HTTP flow for sh, PowerShell or cmd, secrets out unless asked.

## The contract

1. Never edit a stored `Flow` in place; build a new value.
2. Every export that leaves FormNET without the person's explicit "with secrets" choice is redacted, and an agent's export always is.
3. Labels from `classify.go` are reading aids. Never present them as a judgement about a host.
4. A save never replaces a file, and a session name must stay inside the sessions folder.
5. New fields on `Flow` must survive a session round trip and appear in HAR where HAR has a place for them.

## Gotchas

- Binary bodies and multipart form data are not inspected by the redactor; it says so in the file's comment.
- A session holds the secrets the requests carried, by design; the window warns before saving or exporting one.
- On Android `<data>` is the app's private storage, so Save Session's files are not visible to other apps; Export Session goes through the save sheet ([[Android]]).

## Related

[[Server-and-API]] · [[Proxy]] · [[Manual-Files-and-Export]]
