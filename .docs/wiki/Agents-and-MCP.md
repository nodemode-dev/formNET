# Agents and MCP

FormNET serves agents in three ways: `formnet mcp`, an MCP server on stdio with 10 tools; the `formnet-inspector` skill pack; and the terminal dock in the window, which starts agent programs with the proxy already set. Every change an agent asks for is held by the server until the person answers in the window.

## Layout

| Path | What lives there |
| --- | --- |
| `cmd/formnet/mcp.go`, `internal/mcp/` | The MCP server: `server.go` (protocol 2026-07-28, and the `initialize` handshake of 2025-11-25, 2025-06-18 and 2025-03-26), `tools.go`, `tools_read.go`, `tools_write.go`, `schema.go`, `client.go` (reads `<data>/endpoints.json` and `<data>/agent-token` on every call), `approve.go` |
| `internal/server/agent_gate.go`, `internal/approval/` | The routes the agent key reaches, and the hold on its changes |
| `cmd/formnet/agents.go`, `internal/agents/agents.go` | `formnet agents sync` and `formnet agents check` |
| `agents/manifest.json`, `agents/tools.json` | The generated manifest (command, transports, tools by kind, skills) and tool table |
| `.claude/skills/formnet-inspector/` | The skill pack: `SKILL.md`, a references folder (API and files, connecting agents, MCP tools), a sub-skills folder (android, export-har, find-formnet, machine-table, menus, pinned-programs, providers, read-flows, route-traffic, trust-root) and evals |
| `.agents/skills/` | The mirror of `.claude/skills`, written by `formnet agents sync` |
| `internal/agentlookup/` | The family finder for Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama; `guard.go` refuses real programs inside test binaries |
| `internal/terminal/` | The dock's engine: a PTY or ConPTY per tab, the agent tabs' environment, installs |
| `web/src/dock/`, `web/src/ui/dock-adapter.ts`, `web/src/ui/dock-tabs.ts` | The family dock module 2.4.0 and FormNET's adapter and own tabs |

## The tools

| Kind | Tools |
| --- | --- |
| Read only | `list_flows`, `get_flow`, `list_hosts`, `machine_snapshot`, `proxy_status`, `ca_info` |
| Writes confined to `<data>/exports` | `export_har` (always redacted; marked destructive since it writes a file) |
| Asked in the window first | `clear_flows`, `set_interception`, `set_passthrough` |

Every tool declares all four MCP hints. In what agents read, Authorization, Proxy-Authorization, Cookie and Set-Cookie values read `[redacted]`.

## Transports and connecting clients

stdio only. The command is `formnet run mcp`, the same words in every Form app (`mcp` and `--mcp` mean the same); in a checkout `./formnet run mcp` builds the server the first time, and the installed app's own program is `formnet-server run mcp`. `--check` prints the app, its version and the number of tools, then stops. It starts nothing; FormNET must already be running (the app or `formnet serve`). Give the full path to `formnet` when it is not on the client's PATH, and set `FORMNET_DATA` in the server's environment only for a non-default data folder.

| Client | Where | Entry |
| --- | --- | --- |
| Claude Code (and any client reading `.mcp.json`) | `.mcp.json` in the project | `{"mcpServers": {"formnet": {"command": "formnet", "args": ["mcp"]}}}` |
| Codex | `~/.codex/config.toml` | `[mcp_servers.formnet]` with `command = "formnet"` and `args = ["mcp"]` |
| Cursor | mcp.json in the project's .cursor folder, or the user-level file | the same JSON as `.mcp.json` |
| OpenCode, Grok Build, Antigravity | their own MCP settings | a stdio server with the command `formnet` and the argument `mcp`. The repository documents no exact file for these three, and none was tried |

These lines come from `.claude/skills/formnet-inspector/references/connecting-agents.md`. Check a connection by asking the client to call `proxy_status`.

## The approval flow

The agent key reaches only the MCP routes. A change made with it (clear, interception, passthrough, HAR export) waits on the server while the window shows the question: Deny, Allow once, or Always for this tool until FormNET stops. With no answer in 90 seconds, or no window open, it is refused. The agent cannot answer or skip the question; only the window key can.

## The dock

Window > Terminal opens the family dock. It lists the agent programs found on this computer (missing ones under Not found, with an Install button that runs the maker's installer in a tab), and FormNET's own Assistant tab ([[Keys-and-Providers]]). With **Send the traffic of new terminal tabs to Flows** on, `internal/terminal/agents.go` sets `HTTP_PROXY`, `HTTPS_PROXY` (and the lower-case forms) and `NODE_USE_ENV_PROXY` for new tabs. The dock does not register `formnet mcp` with the programs it starts. On Android no terminal runs; the dock offers the Assistant, Ollama by its address, and Claude Code, Codex, OpenCode and Grok Build in Termux when Termux reports them.

## The contract

1. `formnet agents check` must pass: the manifest, tool table and `.agents/skills` mirror must equal what `formnet agents sync` writes, and every skill must meet the family's format contract. `make check` and CI run it.
2. A new tool is added in `internal/mcp`, declared with all four hints, put on the agent gate's list if it needs a route, and approval-gated if it changes anything; then `formnet agents sync`.
3. No test starts a real agent program (`claude`, `codex`, `cursor-agent`, `agy`, `grok` and the rest): `agentlookup.Guard` refuses them unless they live under `FORMNET_AGENT_STAND_INS`.
4. Never edit `web/src/dock/`.

## Related

[[Server-and-API]] · [[Manual-Assistant-and-Agents]] · [[Keys-and-Providers]]
