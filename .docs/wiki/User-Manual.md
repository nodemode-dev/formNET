# User Manual

This is the FormNET user manual: how to see what programs on your computer (or your phone) actually send over the network, written for the person using FormNET rather than for a developer. Every label here is checked against the menus and commands in the code for v0.13.0. FormNET has no separate manual file in the repository; these pages are the manual.

On a Mac, read **Mod** as Cmd; on Windows, Linux and Android, as Ctrl.

## What FormNET does, in one minute

FormNET runs a proxy on your computer (`127.0.0.1:8761` unless that port is taken). Any program you point at it is recorded: every request, its headers, its body (up to a limit), the response, the timing and the process that sent it. HTTPS is opened only after you trust FormNET's own root certificate; until then it is counted as a tunnel (host and bytes, no content). Separately, the Machine view lists every connection your computer holds, with the process behind it, without any proxy at all. Nothing leaves your computer: the window and its data answer on loopback only.

## The menus

| Menu | What is in it | Page |
| --- | --- | --- |
| File | Open Session..., Save Session..., Export Session..., Close Session, Import HAR..., Export HAR..., Export HAR with secrets..., Copy All as cURL..., Download Root Certificate..., Clear Recording | [[Manual-Files-and-Export]] |
| Edit | Undo, Redo, Cut, Copy, Paste, Select All, Filter..., Preferences (a submenu: Preferences... and one item per Preferences page) | [[Manual-Flows-and-Hosts]], [[Manual-Settings]] |
| View | Flows, Hosts, Machine, Setup, Home, Live, Zoom In, Zoom Out, Actual Size, Light or Dark, Use the desktop's titlebar (Linux desktop app only) | [[Manual-Window]] |
| Tools | Enable Rules, Rewrite..., Map Local..., Map Remote..., Block List..., Breakpoints..., Breakpoint Rules..., Throttle..., Other Devices... | [[Manual-Rules-Breakpoints-Throttle]] |
| Window | Minimize, Maximize, Terminal, New Terminal, Assistant | [[Manual-Assistant-and-Agents]] |
| Help | Proxy Setup..., Trust the Root Certificate..., FormNET Website, About FormNET | [[Manual-Capture-and-HTTPS]] |

On macOS the desktop app puts these menus only in the menu bar at the top of the screen, after a FormNET menu with About FormNET, Preferences..., Hide and Quit. On Windows and Linux they are in FormNET's own titlebar. In a browser they are in the window's menu bar. On Android they are one row that scrolls sideways.

## Pages of this manual

- [[Manual-Window]]: Home, the four views, the titlebar, the options bar, the status bar, command search, themes and size
- [[Manual-Capture-and-HTTPS]]: pointing programs at the proxy, Setup, the root certificate, HTTPS, passthrough, the system proxy, the upstream proxy, other devices
- [[Manual-Flows-and-Hosts]]: reading flows, filters, the detail pane, bodies, WebSocket messages, resending, Hosts, Machine
- [[Manual-Rules-Breakpoints-Throttle]]: Rewrite, Map Local, Map Remote, Block List, breakpoints, throttling
- [[Manual-Files-and-Export]]: sessions, HAR import and export, secrets, cURL, the root certificate file, where files go
- [[Manual-Settings]]: every Preferences page and every setting on it
- [[Manual-Assistant-and-Agents]]: the terminal panel, Claude Code and the other agent programs, the Assistant, outside agents over MCP and the question FormNET asks before they change anything
- [[Manual-Android-and-Touch]]: the Android app, what works and what does not
- [[Manual-Keyboard-Shortcuts]]: every shortcut

## Common tasks

**See what curl sends**
1. Start FormNET. Home shows while the recording is empty.
2. In a terminal, run `curl -x http://127.0.0.1:8761 http://example.com/`.
3. The request appears in Flows. Click it to read its headers and body.

**See inside HTTPS**
1. Help > Trust the Root Certificate... opens Preferences > Capture.
2. Under Root Certificate, press Copy command and run it in a terminal (it trusts the root for your user only), or follow the steps for your system.
3. Once the state reads Trusted on this computer, and Open HTTPS with the local root is Auto (the default), new HTTPS requests are opened.

**Find one failing request**
1. Press the slash key (or Edit > Filter..., Mod+F) and type `status-code:5xx`.
2. Or turn on the Errors chip in the options bar.
3. Click the flow; the Response tab shows what came back.

**Keep a recording for later**
1. File > Save Session... (Shift+Mod+S), give it a name, Save.
2. Later, File > Open Session... (Mod+O) and pick it.

**Share a recording without your passwords**
1. File > Export HAR... (Mod+S). Credential headers, cookies and secret-looking fields read `[redacted]`.

**Make every request to one host fail**
1. Tools > Block List..., Add Rule..., type the host, Save. FormNET answers 403; tick Close the connection without an answer to drop it instead.
2. Tools > Enable Rules (Alt+Mod+K) turns all rules off and on.

**Slow everything down to 3G**
1. Tools > Throttle..., turn on Slow the proxy's traffic, pick 3G, Apply.
