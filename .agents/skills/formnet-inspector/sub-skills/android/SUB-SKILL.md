---
name: android
description: "FormNET on Android: what works there (the proxy, Flows, Hosts, HAR and session files, the assistant), what Android does not allow (the machine view, the system proxy switch, terminals), pointing an app or the Wi-Fi proxy at it, trusting the root on a phone or tablet, and starting Claude Code, Codex, OpenCode or Grok Build in Termux. Use when the person runs FormNET on an Android phone, tablet or desktop-mode device."
---

# FormNET on Android

## Purpose

Use FormNET on an Android device the way it can really work there, and say plainly what it cannot do.

## What runs

- The same Go server as the desktop app, inside the APK as `libformnet_server.so`, started by the app on `127.0.0.1` with the proxy on `127.0.0.1:8761` (or a free port, which the window shows in Setup and the status bar).
- The same window in an Android WebView: desktop layout on a wide window with a mouse, a touch-sized variant on tablets, one column on phones. The full menu row is always there and scrolls sideways when narrow.
- Flows, Hosts, rules, breakpoints, throttle, HAR export and import, sessions and the assistant work as on the desktop. Every save goes through Android's save sheet.

## What Android does not allow

| Feature | Why | What to do instead |
| --- | --- | --- |
| Machine view | Since Android 10 an app cannot read the device's connection table, and without root nothing else lists other apps' connections | Use Flows and Hosts for what goes through the proxy |
| System proxy switch | Only the person can set a proxy, per Wi-Fi network | Settings, Network, the Wi-Fi network, Proxy, Manual: host `127.0.0.1`, port from Setup |
| Terminals in the dock | No terminal runs inside the app | The dock's Termux agents tab |
| Packet capture, raw sockets, privileged ports | Need root | Not offered |

## Procedure

1. **Route an app.** Point the app at `127.0.0.1:[port]` if it has a proxy setting, or set the Wi-Fi network's manual proxy. Apps that ignore the Wi-Fi proxy are not recorded.
2. **HTTPS.** Save the root with File, Download Root Certificate, then install it in Settings, Security, More security settings, Encryption and credentials, Install a certificate, CA certificate. Android lets each app decide whether to trust certificates the person installs: Chrome does, most other apps do not, so their HTTPS stays counted as tunnels. Say so; do not promise opened HTTPS for an app that does not trust user certificates.
3. **Files.** A `.har` shared to FormNET is imported; a `.formnet` session opens (FormNET asks first when flows are kept). Only `content:` addresses are taken, at most 20 files and 100 MB at a time.
4. **Agents.** The dock's Termux agents tab lists only the agents Termux reports. If it shows two steps, the person grants Run commands in Termux environment and adds `allow-external-apps=true` to `~/.termux/termux.properties`. Cursor and Antigravity never appear on Android.
5. **Ollama.** The dock's Ollama tab takes a server address (another computer, or Ollama in Termux) and makes one of its models the assistant's.

## Keys

Provider keys and the upstream proxy password live in `[data]/secrets.sealed`, sealed with a data key that the Android Keystore wraps. If the Keystore key is gone or the wrapped key is damaged, the app does not start and says why; it never makes a new key over the old one. Clearing the app's storage starts over.

## Failure modes

- "The machine view is not available": expected on Android; see the table.
- An app's HTTPS stays a tunnel: that app does not trust user certificates; nothing in FormNET changes this.
- The server does not start and names the Keystore: the wrapped key cannot be opened; only clearing the app's storage recovers, and the saved keys are lost.
