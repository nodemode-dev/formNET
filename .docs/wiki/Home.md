# FormNET

FormNET is the Form family's local network inspector: "the network tab for your whole computer". One Go binary runs an intercepting HTTP and HTTPS proxy with a local root certificate, a machine-wide view of every open connection with the process behind it, and a loopback API that serves an embedded TypeScript window. The desktop app wraps the same binary in a Tauri 2 window; the Android app runs it as a native program behind a WebView. Agents read the recording through `formnet mcp`, an MCP server with 10 tools, and every change an agent asks for is held until the person answers in FormNET's window. Nothing listens beyond loopback unless the owner turns on capture from other devices, and recordings stay in memory until saved.

**Current version:** v0.13.0 (from the `Makefile`'s `VERSION`, also `src-tauri/tauri.conf.json`) · **Stack:** Go 1.26 (server, proxy, MCP), TypeScript and Vite with no UI framework (window), Rust and Tauri 2 (desktop shell), Kotlin (Android shell) · **Platforms:** macOS, Windows, Linux (desktop app and standalone server), web (any browser against `formnet serve`), Android 14 or later on arm64 (in testing)

## Status at a glance

| Area | State |
| --- | --- |
| Proxy, TLS interception, HTTP/2, WebSocket messages, passthrough | Stable, released since v0.10.3 |
| Flows, Hosts, filters, bodies, sessions, HAR import and export, Copy All as cURL | Stable |
| Rules, breakpoints, throttle, capture from other devices, upstream proxy | Stable since v0.8.0 and v0.9.0 |
| Machine view | Stable on macOS, Linux and Windows; on Windows very short requests may have no process name. Not available on Android |
| System proxy switch | macOS and Windows only; not supported on Linux |
| MCP server (`formnet mcp`, 10 tools) and the window's question before agent changes | Stable since v0.12.0 |
| Terminal panel (shells, Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity, Ollama) | Working; CI uses stand-in programs only, so real agent programs are not exercised there |
| Providers and the Assistant (v0.13.0) | **In testing.** No live provider call was made in the v0.13.0 checks |
| Own titlebar on Linux and Windows, macOS menu bar (v0.13.0) | **In testing.** Not tried on a real Linux, Windows or macOS display for v0.13.0 |
| Key store (keychain or sealed file) | Working; smoke-tested on the built server for v0.13.0 |
| Android (v0.13.0) | **In testing.** The Kotlin compiles and the server cross-compiles; no APK was run on a device for the release ([[Android]]) |
| Shortcut rebinding | **Not built.** The command registry can rebind, but no window control offers it |

## Where to go

**User manual** (for people using FormNET): [[User-Manual]], then [[Manual-Window]], [[Manual-Capture-and-HTTPS]], [[Manual-Flows-and-Hosts]], [[Manual-Rules-Breakpoints-Throttle]], [[Manual-Files-and-Export]], [[Manual-Settings]], [[Manual-Assistant-and-Agents]], [[Manual-Android-and-Touch]], [[Manual-Keyboard-Shortcuts]].

**Developer pages:**

| Page | What it covers |
| --- | --- |
| [[Getting-Started]] | Install, run in development, build, the desktop download and the APK |
| [[Architecture]] | How the server, proxy, window, desktop shell and Android shell fit, the top-level folders, a request's path |
| [[Server-and-API]] | `internal/server`: routes, the session token, the window key, the agent gate, the event stream |
| [[Proxy]] | `internal/proxy`, `internal/ca`, `internal/rules`, `internal/throttle`: capture, TLS, rules, breakpoints, throttle, other devices, upstream |
| [[Flow-Store-and-Files]] | `internal/flow`: the Store, HAR, sessions, redaction, search |
| [[Machine-View]] | `internal/machine`: the connection table per platform |
| [[Window]] | `web/`: the client, commands and menus, Preferences, the dock, languages |
| [[Desktop-Shell]] | `src-tauri/`: the splash, the server sidecar, the titlebar, downloads |
| [[Keys-and-Providers]] | `internal/formsecrets`, `internal/providers`, `internal/settings` |
| [[Agents-and-MCP]] | `formnet mcp`, the skill pack, the terminal dock, connecting Claude Code, Codex, OpenCode, Grok Build, Cursor and Antigravity |
| [[Android]] | `android/` and `setup/build_android`: how the APK is built, what works, saving through `ACTION_CREATE_DOCUMENT` |
| [[Development-Workflow]] | Conventions, CI, pull requests |
| [[Releasing]] | Version sites, the CHANGELOG, formcompiler and `formai-build` |
| [[Troubleshooting]] | Known failures and their fixes |

The branch model is in `.docs/BRANCHING.md`. Agent instructions are in `CLAUDE.md` and `AGENTS.md`; the reasons behind decisions are in the HASHOUT logs (`internal/HASHOUT_LOG.md`, `web/HASHOUT_LOG.md`, `src-tauri/HASHOUT_LOG.md`, `android/HASHOUT_LOG.md`) and `BUILD_NOTES.md`.

## Editing this wiki

The source of truth is `.docs/wiki/` in this repository. Edit pages there on a `docs/*` branch and merge them through a pull request like any other change. The `wiki` workflow (`.github/workflows/wiki.yml`) publishes the folder to the GitHub wiki on every push to main that touches `.docs/wiki/`, and can be run by hand. Direct edits in the GitHub wiki UI are overwritten at the next publish, so keep changes in the repository. The GitHub wiki must have one page created by hand once before the first publish; until then the workflow stops and says so.

Changing a subsystem's contract, a menu, a command or a setting means updating its page in the same pull request.

Formatting rules for every page: no emoji anywhere, no em dash (use an interpunct `·`, a comma, a colon or parentheses), versions written `v1.2.3` with dots, times in US Eastern.
