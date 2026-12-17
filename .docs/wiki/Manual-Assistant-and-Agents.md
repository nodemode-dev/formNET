# Manual: Assistant and Agents

FormNET works with AI in three ways: a terminal panel that runs shells and agent programs such as Claude Code, an Assistant that answers in the panel with the provider you choose and runs FormNET's own commands, and an MCP server that lets an agent elsewhere read the recording. Whatever an agent wants to change, FormNET asks you in its own window first.

## The terminal panel

**Window > Terminal** (Mod+J, or the titlebar's Show Terminal) opens the panel at the bottom of the window; **Window > New Terminal** opens another shell tab.

- Tabs can be a shell or one of the agent programs this computer has: **Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity** and **Ollama**. The panel opens on Claude Code when it is installed.
- A program that is not found is listed under **Not found** with an **Install** button. It runs the maker's installer in a new tab with the command shown at the top; when it ends, FormNET looks again and opens the program. The same installs are commands in the titlebar search ("Install Claude Code" and so on).
- An Ollama tab runs your first local model, or lists them when there is none.
- With Preferences > Agents and Scripts > **Send the traffic of new terminal tabs to Flows** on, every new tab starts with the proxy variables set, so what the agent sends appears in Flows.

The terminal panel is a desktop feature. It is not in the Android app.

## The Assistant

1. Turn it on in Preferences > Assistant and choose a provider, a model and a key ([[Manual-Settings]]).
2. **Window > Assistant** opens the panel on its Assistant tab.
3. Ask in plain words. The Assistant answers and can run FormNET's menu commands for you (for example switch views, filter, export a HAR, open Preferences pages). It cannot use the edit commands, the terminal or the window buttons, and stops after six rounds of commands in one answer.

A command that asks you first (such as Clear Recording) still asks you. Keys stay in the system keychain or FormNET's encrypted key file and are sent only to that provider.

## Outside agents (MCP)

`formnet mcp` is an MCP server on standard input and output for Claude Code, Codex, Cursor and other agents. It reads the FormNET that is already running and starts nothing. Add it to the agent's MCP settings with the command `formnet` and the argument `mcp` (the developer page [[Agents-and-MCP]] has the exact lines).

Its 10 tools read flows, hosts, the machine table, the proxy and the root certificate (`list_flows`, `get_flow`, `list_hosts`, `machine_snapshot`, `proxy_status`, `ca_info`), export a HAR into FormNET's own exports folder (`export_har`), and change three things (`clear_flows`, `set_interception`, `set_passthrough`).

### The question before an agent acts

Before an agent clears the recording, changes the HTTPS choice or the passthrough list, or exports a HAR, FormNET shows a dialog in its window naming the agent and what would change:

- **Deny** (it has the focus; closing the dialog also denies),
- **Allow once**,
- **Always for this tool** (until FormNET stops).

With no answer in 90 seconds, or with no FormNET window open, the request is refused. An agent's HAR export always has secrets taken out. In what an agent reads through the other tools, the Authorization, Proxy-Authorization, Cookie and Set-Cookie values read `[redacted]`.

## Scripts

Preferences > Agents and Scripts shows the API address and this run's token. A script sends it as `Authorization: Bearer [token]` to read `/api/flows`, `/api/hosts`, `/api/machine`, `/api/export/har` and the live stream. Changes need the window: the token can read, not change settings.

## Related

[[User-Manual]] · [[Manual-Settings]] · [[Agents-and-MCP]]
