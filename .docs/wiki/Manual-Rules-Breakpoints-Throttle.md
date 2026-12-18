# Manual: Rules, Breakpoints and Throttle

FormNET can change what passes through its proxy: rewrite it, send it elsewhere, answer it from a file, block it, pause it so you can edit it, or slow it down. Everything here is in the Tools menu and in Preferences > Rules and Preferences > Throttle. It acts only on traffic that goes through the proxy.

## Rules

Preferences > Rules lists every rule in order. A rule matches requests and then does one thing. Rules apply in list order; use **Move up** and **Move down** to reorder, **Edit...**, **Duplicate** and **Delete...** on each row, and **Show rules of one kind** to filter the list. **Apply rules** turns them all on or off, as does Tools > **Enable Rules** (Alt+Mod+K). Each rule also has its own **Rule on** switch.

To add one: **Add Rule...** in Preferences, one of the Tools items below, or **Make a Rule...** in a flow's detail pane (it starts from that flow).

### What a rule matches

**Match**: Scheme (or Any scheme), Host (globs such as `*.example.com`), Port, Path, Query, and **Methods** (for example `GET,POST`). Empty fields match everything.

### What a rule does

| Type | Tools item | What it does |
| --- | --- | --- |
| Rewrite | Rewrite... | Changes **Request headers** and **Response headers** (add, set, remove a header), **Query parameters**, the **Status**, and the **Request body** or **Response body** with **Find** and **Replace with** (plain text, or a regular expression with **Regex**, where `$1` is the first group) |
| Map Remote | Map Remote... | **Map to another server**: sends the request to another scheme, host, port or path (**Send to**), optionally with **Keep the original Host header** |
| Map Local | Map Local... | **Answer from a local file or folder** on this computer. The path must be absolute and exist. FormNET's own data folder is refused; a path that leads outside the folder is answered with 403, a missing file with 404 |
| Block | Block List... | Answers 403 with a short text naming the rule. With **Close the connection without an answer** the connection is dropped instead |
| Breakpoint | Breakpoint Rules... | **Pause the request**, **Pause the response**, or both |

Flows marks every request a rule changed ("Changed by [rules]"), and the Rules quick filter shows only those.

## Breakpoints

When a breakpoint rule matches, the exchange pauses and waits in the **Breakpoints** panel (Tools > Breakpoints..., Alt+Mod+B). Choose a paused exchange to edit it:

- For a request: **Method**, **URL**, **Headers** (one "Name: value" per line) and **Body**. For a response: **Status**, **Headers** and **Body**.
- **Continue** sends it on with your changes (Ctrl+Enter); only the fields you changed are sent. **Continue unchanged** lets it go as it was. **Abort** stops it.
- The body is shown decoded; if you change it, it is sent without its Content-Encoding.
- **Clear finished** removes the exchanges that are done (Continued, Edited, Aborted, Timed out, Released or Program gone).

So that no program hangs, a forgotten pause goes on by itself after 60 seconds. Preferences > Rules > Breakpoints sets **Goes on by itself after (seconds)** and **Paused at once, at most** (how many exchanges can wait at the same time).

## Throttle

Tools > Throttle... opens Preferences > Throttle.

1. Turn on **Slow the proxy's traffic**.
2. Pick the **Network**: 3G (750 kbit/s down, 250 up, 100 ms), 4G (4000 down, 3000 up, 20 ms), Slow Wi-Fi (1500 down, 750 up, 40 ms), or Custom with your own **Down (kbit/s)**, **Up (kbit/s)** and **Latency (ms)**.
3. Optionally list **Hosts** to slow, one per line (`*.suffix` allowed). Empty means every host.
4. **Apply**.

Flows marks slowed requests, and the Throttled quick filter shows only those.

## Related

[[User-Manual]] · [[Manual-Flows-and-Hosts]] · [[Manual-Settings]]
