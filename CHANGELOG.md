# Changelog

Versions follow `v*.*.*` with dots. Dates are US Eastern.

## 0.14.2 · 2026-12-25

- Fixed: quitting FormNET no longer leaves the system proxy pointing at it when an earlier run had ended abruptly (macOS, Windows).
- Fixed: on macOS, a network service you turned off while FormNET ran gets its own proxy settings back too. For one you unplugged, FormNET keeps the saved settings and puts them back the next time it stops or starts with the service there.
- Fixed: when FormNET cannot read the saved proxy settings, it keeps that file as `sysproxy.json.unreadable` and tells you to check the proxy. Before, it deleted the file and said nothing in the window.
- Fixed: closing the terminal that runs `formnet serve` puts the system proxy back, as Ctrl+C does.
- Fixed: uninstalling on Windows puts the previous system proxy back.
- Fixed: a Map Local rule whose folder is missing no longer empties the Rules list. The rule stays, is marked, and works again when the folder is back.
- Fixed: a rules file FormNET cannot read is kept as `rules.json.unreadable` before anything new is written, and Rules says so.
- Fixed: FormNET starts again when `ca.pem` or `ca-key.pem` is missing. It keeps the file that is left, makes a new root certificate and tells you to trust it.
- Added: the status bar and Preferences > Capture > Root Certificate say when the root certificate is about to expire, from 30 days before, and when it has expired, with the way to a new one. FormNET never replaces the certificate by itself.
- Fixed: a rule or breakpoint on the response body no longer stops event streams. A stream passes through unchanged, and so does any other body that has not finished after 5 seconds; the flow has a note that says so.
- Fixed: a request a program sends without a User-Agent no longer gains one on the way.
- Fixed: Map to another server keeps `%2F` in a path, so scoped npm packages reach a local registry.
- Changed: Copy All as cURL without secrets now leaves out what Export HAR leaves out: secrets in addresses, in more headers and in form and JSON bodies, not only the four credential headers. The script names what was replaced.
- Fixed: a HAR export names each status by its own words, such as Created or Not Found.
- Not tried for this version: Windows, macOS, Android and the packaged app.

## 0.14.1 · 2026-12-23

- Fixed: right-clicking the window no longer opens the browser's menu (Back, Refresh, Save as, Print). Text fields and the terminal keep Cut, Copy and Paste, and a right-click on a theme in Preferences still marks it as a favourite.
- Not tried for this version: Windows, macOS, Android and the packaged app.

## 0.14.0 · 2026-12-21

- Added: drag the edge of Home's side panel to make it wider or narrower, double-click it to put it back, or use the arrow on the edge to fold it away. The width is remembered.
- Added: all 26 of the Form family's themes are in Preferences > Interface: Graphite, Dusk, Fjord, Aurora and Cocoa are new, and Ember, Violet Haze, Slate, Mono Ink, Deep Ocean, Rose Noir, Terminal Green and High Contrast are offered again. FormNET's 13 other looks follow under More looks.
- Added: the terminal panel shows a short tour the first time you open it, and not again. Preferences > Agents and Scripts > Show agent dock tour again brings it back.
- Added: `formnet run mcp`, the same words in every Form app; `formnet mcp` still works. `--check` prints the app, its version and the number of tools. In a clone of the repository, `./formnet` runs any command and builds the server the first time.
- Changed: Up, Down, Home and End move between the sections of Preferences, and in a narrow window its tabs show as icons.
- Fixed: the repository's `.mcp.json` starts the server from the clone; before, it named a program that a fresh clone does not have on its path.
- Fixed: the theme, the widths and the other settings of the window are kept when the app starts on another port.
- Every new word in the window is in all of FormNET's languages.
- Not tried for this version: Windows, macOS, Android and the packaged app.

## 0.13.0 · 2026-12-15

FormNET for Android, an assistant with the provider you choose, OpenCode and Ollama in the terminal panel, and the window's own titlebar.

- Added: FormNET for Android 14 and newer (arm64). The same server and window run on the phone, tablet or desktop-mode device: the proxy on `127.0.0.1:8761`, Flows, Hosts, rules, breakpoints, throttle, HAR and session files. Point an app or the Wi-Fi network's proxy setting at it. A `.har` or `.formnet` file shared to FormNET opens in it, and every export goes through Android's save sheet. The window uses the desktop layout on a wide screen with a mouse, a touch-sized one on tablets and one column on phones, with every menu in one row.
- Not available on Android, and FormNET says so where each would be: the machine view (Android does not let apps read the connection table), the system proxy switch (set the Wi-Fi proxy yourself), terminals inside the app, and anything that needs root, such as packet capture. Android lets each app decide whether to trust the root certificate you install: Chrome does, most other apps do not, so their HTTPS stays counted as tunnels.
- Added: the assistant, off until you turn it on in Preferences > Assistant. Choose OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio or your own OpenAI-compatible address, a model and a key; Window > Assistant opens it in the terminal panel, where it answers and runs FormNET's own menu commands for you. A command that asks first still asks you.
- Added: OpenCode and Ollama in the terminal panel beside Claude Code, Codex, Cursor and Antigravity; Grok is now named Grok Build. Programs that are not on this computer are listed under Not found with their Install button. On Android the panel offers the assistant, an Ollama server by its address, and Claude Code, Codex, OpenCode and Grok Build in Termux when Termux has them.
- Changed: on Linux and Windows FormNET draws its own titlebar with its menus, the title and the window buttons, with resize edges on every side. On Linux, Preferences > Interface > Use the desktop's titlebar brings back the desktop's, with the menus in a row under it. On macOS the menus are only in the menu bar at the top of the screen. View > Menus in Window and View > Custom Title Bar are gone.
- Added: a Window menu with Minimize, Maximize, Terminal, New Terminal and Assistant.
- Changed: keys are kept in the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service), or where there is none in an encrypted file only you can read, its key kept in your config folder apart from it. The upstream proxy's password moves there from the settings file the first time FormNET starts; a key that cannot be read is reported, never treated as missing.
- Every new word in the window is in all of FormNET's languages.

## 0.12.1 · 2026-12-11

- Fixed: the window smoke (`web/tests/window`) passes when HTTP_PROXY, HTTPS_PROXY or NO_PROXY are set in the shell that runs it. Its request through FormNET's proxy had gone straight to the test server whenever NO_PROXY named 127.0.0.1, so no flow appeared; it now always goes to the proxy port, and the smoke starts FormNET without the caller's proxy variables. FormNET itself was not changed: it reads none of those variables, never sends loopback or localhost to an upstream proxy, and records flows whether or not it chains to one.

## 0.12.0 · 2026-12-10

Grok in the terminal panel, one-click installs, 26 themes, an interface size, and only the FormNET window answers an agent.

- `formnet mcp` now uses its own key, `agent-token` in the data folder, instead of the window's session token. That key reaches only what the MCP tools need, and FormNET itself holds every change made with it until you answer in the window; the agent can no longer answer or skip the question.
- The question offers Deny, Allow once, and Always for this tool (until FormNET stops). An unanswered question is denied after 90 seconds.
- Only the window can answer a question, change a setting or open a terminal. It holds a key that is never written to disk. In a browser, only the page opened from the address `formnet serve` prints becomes the window; a page opened with `formnet open`, or a second page, can read but says it cannot change anything. Scripts that used the session token to change settings now need the window.
- A change sent without the page's Origin is refused.
- Every MCP tool declares all four hints; `export_har` is marked destructive, since it writes a file.
- Added: Grok (xAI's `grok` program, Grok Build) is the fifth agent program in the terminal panel, beside Claude Code, Codex, Cursor and Antigravity. FormNET looks for it on the PATH and in `~/.grok/bin` (on Windows `%USERPROFILE%\.grok\bin` and `%LOCALAPPDATA%\Programs\grok`); `FORMNET_GROK_BIN` points at another copy.
- Added: a program that is not on this computer has an Install button in the terminal panel's More agents menu, and Claude Code's note has one too. One click runs the maker's installer in a new terminal tab with the command shown at the top; when it ends, FormNET looks again and opens the program. Install Claude Code, Codex, Cursor, Antigravity and Grok are also commands in the title bar's search.
- Changed: the terminal panel opens on Claude Code when it is installed (the shared dock 2.3.0).
- Added: 26 themes. FORM-DARK, Paper, Mist, Sage and Blossom are new, and new users start in FORM-DARK with FormNET's accent `#8681dd`. If you chose a theme or an accent, you keep it, and you can switch at any time. Ember, Violet Haze, Slate, Mono Ink, Deep Ocean, Rose Noir, Terminal Green and High Contrast leave the theme picker but stay as they were for anyone who chose one. AMOLED Black is now true black. Text on the accent colour turns black or white, whichever reads better.
- Changed: Interface size replaces Interface Scale: 75, 90, 100, 110, 125 or 150%, or a custom size from 50 to 200%, in Preferences > Interface; View > Zoom In, Zoom Out and Actual Size and Ctrl or Cmd with +, - and 0 change it too. A size you chose before carries over, and Auto becomes the size it picked for your display. In the desktop app the size is the window's own zoom, kept between starts and applied before the page shows.
- Added: the Linux AppImage adds itself to your applications menu with its icon the first time it starts. A notice says so and offers Remove, and Preferences > General has "Add to the applications menu (AppImage)" to turn it off at any time.
- Fixed: Linux AppImage no longer crashes at start on Wayland desktops; it uses the system's Wayland libraries when present; FORMNET_BUNDLED_WAYLAND=1 keeps the AppImage's own copies; deb, rpm and Flatpak are not affected.
- Fixed: the Windows installer stops a running FormNET server before it replaces or removes the files, so an update or uninstall no longer stops on a file in use.
- Fixed: on Windows, a first prompt the command interpreter would refuse reaches Claude Code typed into its tab once the tab is ready, instead of an error; a program under a folder with a space starts by its short name; a terminal tab whose COMSPEC is unusable starts cmd.exe or PowerShell instead of failing.
- Fixed: a prompt sent to the Claude Code tab already running arrives as one paste, line breaks included, instead of being sent at its first line break.
- Fixed: the dock's Install buttons have the full button shape.
- Changed: the development client (`npm run dev`) serves on 5186, was 5176, so FormNET and FormSurface can run at the same time. The server (8760) and the proxy (8761) keep their ports.
- Changed: Help > FormNET Website opens formai.tools. Preferences > General > About shows FormNET's version. View > Light or Dark and the title bar's theme button switch between the light and dark themes chosen in Preferences.

## 0.11.0 · 2026-11-30

Menus that fit the window, and an agent that asks you first.

- A menu from the menu bar always opens just under its name and never covers the menu bar. It is at most three quarters of the window tall; the rest scrolls. Before, a long menu in a short window (View at 1000 by 480, for example) opened at the window's top, over File, Edit, View and the rest of the bar. Edit > Preferences, the submenu, keeps under the bar and to the same height too.
- A menu that is cut off says so: its last rows fade out and a small pill with a down arrow sits at its bottom while there are rows below. Both go when you reach the last row and come back when you scroll up. With reduced motion turned on they appear and go without fading.
- An agent using `formnet mcp` now needs your yes in FormNET's own window, besides its app's approval, before it clears the recording, changes the HTTPS choice or the passthrough list, or exports a HAR. The dialog names the agent and what would change; Deny has the focus, closing the dialog denies, and an unanswered question is denied after two minutes. With no FormNET window open the agent is told to ask you to open one.
- `export_har` always takes secrets out. Its `include_secrets` option is gone, and a call that still sends it is refused.
- HAR exports take out more: besides the Authorization, Proxy-Authorization, Cookie and Set-Cookie values, the values of headers named like a token, key, secret, password or session, every cookie (each one listed in the cookies lists), query fields, the user names and passwords in URLs, and form and JSON body fields with such names now read `[redacted]`, in requests, responses, redirect addresses and error notes. The file's comment lists every header, cookie, query field and body field that was redacted, and each entry's comment names its own. Binary bodies and multipart form data are not inspected. "Export HAR with secrets..." still writes everything as captured.
- In a HAR export with secrets taken out, the whole user part of an address reads `[redacted]`, a user name alone included, also when the address is written without a scheme (`//user@host`), with backslashes for its slashes (`https:\\user@host`) or is not a well-formed address. A query part with no name (`?abc123`, `?=abc123`, or a name that is only spaces) reads `[redacted]` too and is listed as "(no name)", as is a cookie with an empty name. Error notes have the address's user part, its user name and password, and each secret query value taken out both as written and decoded, and field names written with escapes (`access%5Ftoken` in a query, an escaped letter in a JSON name) are recognised by the name they spell.
- An address's user part is also found, and reads `[redacted]`, when it holds a `?` or `#` before its `@` (`https://abc?x@host/`), so a user part that could be read as a query or a fragment is not kept. Only a real scheme (a letter, then letters, digits, `+`, `-` or `.`) starts an address with a user part: text such as `1x://` is not read as one. An address is read as a browser reads it, so spaces or control characters before it, and tabs or line breaks inside its scheme or between its slashes, do not keep its user part. A query or form field's name is listed without the spaces around it, and a name that is only spaces once decoded counts as no name.

## 0.10.3 · 2026-11-25

The first public version. It is 0.10.2 with nothing added: 0.10.2 was numbered before its licence work was finished and was never built or published, so everything listed under it below is released here.

## 0.10.2 · 2026-11-25

Ready to go public: the licences travel with the app, the macOS build names its app correctly, and the README shows FormNET as it is.

- The desktop app now carries the licence texts of everything it ships that was only listed before: the Inter and JetBrains Mono typefaces (OFL-1.1), the terminal's xterm.js and its fit addon (MIT), the window bridge @tauri-apps/api (Apache-2.0 or MIT) and the Go standard library and runtime inside every `formnet` binary (BSD-3-Clause). They are in `licenses/`, and `NOTICES.md` names each file.
- The desktop app also carries the licence text of every Rust crate it links, in `licenses/rust/` (303 crates). Where a crate's package holds no licence file, its upstream licence text (vendored in `tools/licence_texts/` with a `SOURCE.txt`) is copied in instead, and THIRD-PARTY-NOTICES.txt carries the same text with a line naming its source. `tools/collect_licenses.py` refreshes the folder when `src-tauri/Cargo.lock` changes, with cargo-about where it is installed.
- The standalone server binaries are released with `formnet_<version>_licenses.tar.gz`: `NOTICES.md`, `LICENSE` and the licence texts that apply to the server. `make release` and `./build_app --all` (and `build_app.bat --all`) write it, and `SHA256SUMS` lists it.
- `./build_app` on a Mac names the app it makes `FormNET.app`, as the bundle is called, and its "open it" line points there.
- The README's three pictures are retaken from this version: Flows with a request in the detail pane, a failed request's response, and Hosts.

## 0.10.1 · 2026-11-25

The community files the family's public repositories carry.

- `CONTRIBUTING.md`: where to start, how to set up, the checks to run before a pull request, what will not be accepted (anything that breaks FormNET's promises: this computer only, the root key never served, no cookie or telemetry, no updater), how changes land and who makes a release.
- `CODE_OF_CONDUCT.md`: how people here treat each other, and how to report it when they do not. It names sharing someone else's recording, with their passwords and tokens in it, as publishing private information.
- The README points to both.

## 0.10.0 · 2026-11-22

The documents match the app.

- Help > FormNET Website opens FormNET's page on formai.studio. The old item, FormNET on GitHub, opened a repository only its members can see.
- `SECURITY.md`: how to report a problem privately, what FormNET keeps in its data folder and who can read each file, why the root key and the upstream proxy's password are files only you can read rather than entries in the system's password store, and what FormNET listens on.
- The README lists what FormNET does now (rules, breakpoints, throttling, the system proxy, filters, sessions, the MCP server and its 10 tools), says that updates come through FormPortal only, and names the maintainers: nodemode-ai (Mackin) as Owner, gbarnai (Greg) as Co-Owner.
- `CLAUDE.md` and `AGENTS.md` describe every package, command and rule as they are, with the one exception to loopback and how agents use `formnet mcp`.

## 0.9.0 · 2026-11-22

A tool for every day: find any request, read any body, keep a recording.

- Filters above Flows: status, errors, method and type at one click; More filters for size, duration, process, the hosts to focus on and the hosts to leave out. Or type them as browser developer tools take them: `status-code:404`, `method:POST`, `domain:*.example.com`, `mime-type:image/`, `larger-than:100k`, `process:curl`, with a `-` in front to leave those out. The Body switch searches inside the recorded bodies.
- Bodies read properly: indented, coloured JSON, HTML and XML with folding, Raw, Hex, images and forms, and find. A body of several megabytes shows its first lines at once and the rest within a second.
- WebSocket messages, sent and received, live in a Messages tab.
- HTTP/2: browsers and gRPC programs speak HTTP/2 to FormNET where it opens HTTPS, and Flows shows what each side spoke.
- Sessions: File > Save Session keeps a recording as a `.formnet` file (it holds the passwords and tokens the requests carried, and the dialog says so), Open Session brings one back, Import HAR reads a HAR from a browser or another tool.
- Copy All as cURL: one script for sh, PowerShell or cmd that sends every listed request again.
- Upstream proxy: FormNET can send its traffic on through your company's proxy (HTTP, HTTPS or SOCKS5, with a list of hosts reached directly), in Preferences > Capture.
- The Process column names the program behind a short request, such as one curl call, on macOS and Linux. Windows still names programs every 2 seconds, so very short requests there may show none.
- Every label added in 0.7.0, 0.8.0 and 0.9.0 is translated in all the family's languages.

## 0.8.0 · 2026-11-22

Change what passes through FormNET, and capture a phone.

- Rules, in Preferences and the new Tools menu: rewrite headers, the address, the status or the body; map a request to another server (Map Remote) or answer it from a file or folder on this computer (Map Local); block a host with a 403 or by dropping the connection. Each rule has its own switch, and Enable Rules (Cmd+Option+K, Ctrl+Alt+K) turns them all off and on. Flows marks every request a rule changed. Make a Rule turns a flow into a rule.
- Breakpoints: pause a request or its response, change it, then let it go on or abort it. A forgotten breakpoint lets the request go on by itself after a minute, so no program hangs.
- Throttling: 3G, 4G, slow Wi-Fi or your own speeds and delay, for everything or a list of hosts.
- Capture from other devices: a phone or another computer on your network can use FormNET's proxy, for the addresses you allow. It is off until you turn it on, and FormNET's own window and data stay reachable from this computer only. The phone installs FormNET's certificate from http://formnet.cert/.
- Fixed: Esc closes Preferences after you use the System Proxy switch.
- The new labels read in English in the other languages until a later version translates them.

## 0.7.0 · 2026-11-22

No setup by hand, and any request can be sent again.

- On macOS and Windows FormNET can point the computer's proxy at itself while it runs (Preferences > Capture > System Proxy, off by default), so browsers and most apps show up in Flows with nothing to configure. Your previous proxy settings come back when FormNET quits, and at the next start if it ever crashed; `formnet sysproxy restore` puts them back by hand.
- Resend any captured request, or edit its method, address, headers and body first. The new request is recorded as its own flow and links back to the original.
- Setup shows ready-to-copy lines that send curl, Node.js, Python, Java, Go and git through FormNET, for sh and PowerShell, with this run's real address and certificate.
- The new labels read in English in the other languages until a later version translates them.

## 0.6.0 · 2026-11-22

Agents can use FormNET, and FormNET has the family's terminal panel.

- `formnet mcp`: an MCP server for agents such as Claude Code. It reads the running FormNET and starts nothing. Ten tools: six read flows, hosts, the machine table, the proxy and the root certificate; one exports a HAR into FormNET's own exports folder; three change things (clear the recording, the HTTPS choice, the passthrough list) and are marked so an agent asks you first. Passwords, tokens and cookies read `[redacted]` in everything an agent sees.
- A skill pack, `formnet-inspector`, teaches agents to point programs at the proxy, trust the root, read flows and export HAR.
- The terminal panel (View > Terminal, Cmd+J or Ctrl+J), shared with FormVis and FormDeck. It finds Claude Code, Codex, Cursor and Antigravity if you have them.
- Preferences > Agents and Scripts can send the traffic of new terminal tabs to Flows, so an agent you start there shows every request it makes.
- For the people who build FormNET: three Go modules (coder/websocket, creack/pty, golang.org/x/sys) and two web packages (xterm), all permissive, listed in `NOTICES.md`. `make check` also runs `formnet agents check`.

## 0.5.0 · 2026-11-22

FormNET looks and starts like the rest of the family, in its own colour, and speaks every language the family speaks.

- FormNET's own accent, a soft violet, in place of the family's orange. If you never chose an accent you get the new one from the first frame; an accent you chose is kept. The logo and the splash are unchanged.
- The 29 family themes, AMOLED Black included.
- The desktop app opens with no white or unpainted frame on macOS and Linux: the window stays unseen until its page has painted, then appears as the splash goes. On Windows the window may show briefly in the theme's colour behind the splash, never white. The window's address no longer carries the session token.
- Home has four pages, Start, Hosts, Processes and Setup, with live counts beside each, and stays open while traffic arrives if you opened it.
- Setup shows where things stand and what to copy; every setting is in Preferences, and each block on Setup has a button that opens the right panel. Preferences > Capture now holds the root certificate's state, its trust command and its download.
- Preferences has the family's floating tab rail and the line from the chosen tab to the dialog. The session token in Agents and Scripts is hidden until you choose Show.
- Buttons, tabs and segmented controls are the family's, in every view.
- Every language the family ships: 30 in all, switched in Preferences without a reload. Arabic reads right to left, while paths, addresses and sizes still read left to right. Dates, times and numbers follow the language.
- Flows past 500 rows no longer moves under you: rows you are reading stay put, and a note says how many newer flows are waiting.
- The name you read is FormNET everywhere: menus, About, dialogs, the trust help and the installer.

## 0.4.0 · 2026-11-22

Nothing in the window flashes, jumps or loses what you typed, and the window has the choices 0.3.0's server made possible.

- Setup keeps what you type. The Passthrough box used to be emptied every ten seconds while you were typing in it.
- The Machine and Hosts views hold still. Rows update in place, keep their order between samples, and keep your scroll position and focus; the Machine view re-sorts when you press a sort button.
- A flow's detail no longer jumps while a slow request completes.
- HTTPS is a choice of Auto, On or Off, in Setup and in Preferences.
- File has "Export HAR with secrets...", which asks first. "Export HAR..." leaves passwords, tokens and cookies out.
- A refused flow shows in red, with the reason and a button that adds the host to the passthrough list.
- A body says how it was sent and whether FormNET decoded it.

## 0.3.0 · 2026-11-22

What FormNET records is honest, and what it exports is safe to share. This version carries the server's side; the window's new choices for it arrive in 0.4.0.

- A program that refuses FormNET's certificate no longer vanishes. It leaves a flow marked refused, with the host, the program and the reason, so you can see that a pinned app tried to connect and add its host to the passthrough list.
- HAR exports leave out passwords, tokens and cookies: the values of Authorization, Proxy-Authorization, Cookie and Set-Cookie read `[redacted]`, and the file says so. `GET /api/export/har?secrets=1` writes everything.
- Bodies sent as Brotli or zstd show as text, as gzip bodies already did.
- The HTTPS choice and the passthrough list are kept when FormNET restarts. In Auto, trusting the root while FormNET runs opens HTTPS within about ten seconds, with no restart.
- The trust help is current: Firefox 120 and later read the system store, and on Linux the Chromium line names the folder Chromium uses today.
- When the desktop app is killed, its server no longer leaves `endpoints.json` behind.
- For the people who build FormNET: two Go modules are new, for Brotli and zstd, both permissive, with rows in `NOTICES.md` and their licence texts in `licenses/`.

## 0.2.0 · 2026-11-22

The desktop app opens every time, leaves nothing running, and other apps can find FormNET.

- A FormNET left running from before is replaced when you start it again. When another program holds port 8760 or 8761, FormNET says which program in one plain line, starts on free ports and shows the new address in the status bar.
- When the server cannot start, the app says so in a dialog with the server's last lines, in place of "stopped before it was ready".
- On Windows, ending the app from Task Manager also ends its server, no console windows flash while the Machine view runs, and the trust command works when your user folder has a space in its name.
- On Windows the root key, the session token and the address file can be read by your account only, as on macOS and Linux. FormNET refuses a key other users can read and prints the line that fixes it.
- The Machine view reads `netstat` on a Windows set to any language.
- For other apps and scripts: `<data>/endpoints.json` carries the address, the proxy address and the root's path; `formnet ca --json` prints the root as JSON; `/healthz` says where the proxy listens. `AGENTS.md` has a "For other apps" section.
- The desktop window may call the app's commands from FormNET's own page only, on this run's port.

## 0.1.3 · 2026-11-22

The desktop build can run on every system the family builds for, and the bundle says whose it is and what it carries.

- For the people who build FormNET: the desktop build no longer stops on a missing `src-tauri/Cargo.lock`. The lock is tracked, on the Tauri 2.12 line, and the page's Tauri package is on the same line.
- `build_app.bat` makes the same checks and takes the same options as `./build_app`, and `web/oc_install.bat` exists beside `web/oc_install`.
- Both build scripts stop, naming both values, when the `Makefile` and `web/package.json` carry different versions.
- Go is pinned to 1.26.9.
- The app carries `NOTICES.md` beside `LICENSE`: the fonts, the Tauri package and every Rust crate in the desktop shell, each with its licence.
- The app's copyright line and About name NodeAgentc, Inc.
- The test samples name no person.
