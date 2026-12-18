# Keys and Providers

Three packages hold what FormNET remembers: `internal/settings` (the choices made in the window, in `settings.json`), `internal/formsecrets` (keys and passwords, never in `settings.json`), and `internal/providers` (the language model providers and the Assistant's turn). `internal/userfile` makes every private file readable by the user only.

## Layout

| Path | What lives there |
| --- | --- |
| `internal/settings/settings.go`, `traffic.go`, `upstream.go`, `providers.go` | `<data>/settings.json`: interception, passthrough, system proxy, breakpoints, throttle, remote capture, upstream (no password), `providers` and `assistant`. An environment variable set for a run wins and is never written back |
| `internal/formsecrets/formsecrets.go` | The family key store (contract C5), the shared form_secrets.py in Go, call for call |
| `cmd/formnet/keys.go` | Opening the key store at start; on Android, reading the data key from stdin under `FORMNET_KEY_PIPE=1` |
| `internal/providers/providers.go`, `chat.go`, `routes.go` | The nine presets and custom entries, model lists, the Assistant's turn, the window-only routes `/api/providers` and `/api/assistant` |
| `internal/userfile/` | Files with mode 0600 on macOS and Linux, a user-only access list on Windows set at creation |
| `internal/config/config.go` | The `FORMNET_*` variables |
| `web/src/ui/panels/providers.ts`, `web/src/api-providers.ts`, `web/src/ui/dock-tabs.ts` | Preferences > Assistant and the Assistant tab |

## How it works

**The key store.** The OS keychain first, through `go-keyring` (macOS Keychain, Windows Credential Manager, a Linux Secret Service). Without one, an AES-GCM file `<data>/secrets.sealed` whose key lives in the user's config folder (`$XDG_CONFIG_HOME/formnet`, or the `formnet-keys` folder under Application Support on macOS and `%APPDATA%` on Windows); it refuses to start when that folder is the data folder. A key file is made only when neither it nor the sealed file exists. A missing key beside a sealed file, a wrong-size key, or a file that does not open is an error naming the file, never "no key", and nothing is written after it. On Android, the app unwraps a 32-byte data key with its Keystore key and writes it as hex on the first line of the server's stdin; it is in no file, environment or log.

**The upstream password** moved into the key store in v0.13.0: at start a plain `password` in `settings.json` is sealed, read back, and only then removed. Every later change writes the key store first.

**Providers.** The presets, in order: OpenCode (`opencode-zen`), OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, then custom entries. A preset's address is fixed except Ollama's and LM Studio's (and OpenCode's older address ending in /zen/v1, kept when stored). Keys are stored as `provider:[id]` and sent only to that entry's base address: `x-api-key` to Anthropic, a bearer elsewhere.

**The Assistant's turn** is one request and one answer, not streamed, so the window can run tool calls between turns. Anthropic uses Messages; OpenCode `gpt-` models use Responses, models its list marks Anthropic-compatible use Messages, the rest chat completions; everything else chat completions. The tools are the window's own commands (`dock-tabs.ts` leaves out edit, terminal and window commands), at most six rounds per answer.

## The contract

1. No key or password is ever written to `settings.json`, a log, an error text or a child's environment. Errors carry the error's type, never its text.
2. A key that cannot be read is reported, never treated as missing.
3. Provider and assistant routes are window-only: neither the session token nor the agents' key reaches them.
4. A key is sent only to its own provider's address.
5. Every private file goes through `internal/userfile`.

## Gotchas

- On a desktop with no keychain and the config folder equal to the data folder (for example `FORMNET_DATA` pointed at the config folder), the store is refused; the server still starts and each call that needs a key says why.
- On Android, a Keystore key that cannot be opened stops the start with the shared file's sentence; clearing the app's storage starts over.
- No live provider call was made in v0.13.0's checks.

## Related

[[Architecture]] · [[Agents-and-MCP]] · [[Android]] · [[Manual-Settings]]
