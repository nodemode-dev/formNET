# Desktop Shell

`src-tauri/` is FormNET's desktop app: a Tauri 2 program that shows a splash, starts the `formnet` server as a sidecar, opens the main window on the server's address once it is ready, and stops the server when the window closes. The menus and the whole interface are the page's ([[Window]]); the shell owns the window, the titlebar mode, the interface zoom, downloads and the platform details.

## Layout

| Path | What lives there |
| --- | --- |
| `src-tauri/src/main.rs` | The app: single instance, splash, sidecar start, the main window (90% of the monitor, never under 980 by 640), loopback-only navigation (everything else opens in the system browser), downloads, stop sequence |
| `src-tauri/src/engine_start.rs` | Waiting for `formnet desktop ready http://127.0.0.1:PORT/` (90 seconds at most), reading the window key from stdout, the last 12 lines for the failure dialog (lines holding the token are never kept) |
| `src-tauri/src/reveal.rs` | The main window shown whole once the page has painted and the splash has had its time, without a white frame |
| `src-tauri/src/titlebar.rs` | Contract C4: no system frame on Linux and Windows (the page draws the titlebar), the Linux "Use the desktop's titlebar" choice in titlebar.json (the app's config folder) read before the window is built, the mode handed to `web/public/theme-boot.js` |
| `src-tauri/src/traffic_lights.rs` | The macOS overlay titlebar's traffic lights |
| `src-tauri/src/text_edit.rs`, `ui_scale.rs` | Edit actions from the macOS menu into a focused field; the family's interface size as the web view's own zoom, kept in ui-scale.json in the app's config folder |
| `src-tauri/src/win_job.rs` | Windows: the server in a kill-on-close job object |
| `src-tauri/src/system_wayland.rs`, `desktop_entry.rs` | Linux AppImage: the system's Wayland libraries (`FORMNET_BUNDLED_WAYLAND=1` keeps the bundled ones), and the applications-menu entry |
| `src-tauri/tauri.conf.json` | Product FormNET, identifier `ai.nodemode.formnet`, version, the sidecar (`externalBin`), resources (licences and notices), bundles |
| `src-tauri/windows/` | The NSIS hook that stops a running `formnet-server.exe` before install or uninstall, and on uninstall puts the system proxy back |
| `src-tauri/capabilities/default.json`, `Info.plist`, `entitlements.plist` | Permissions; macOS network client and server entitlements |
| `src-tauri/splash/`, `src-tauri/icons/` | The splash card and icons |
| `tools/build_desktop`, `build_app`, `build_app.bat` | Building and bundling ([[Getting-Started]]) |
| `src-tauri/HASHOUT_LOG.md` | Every decision since the port from form.md |

## How it works

1. The shell makes a per-launch session token and starts the sidecar with `FORMNET_DESKTOP=1`, `FORMNET_TOKEN`, `FORMNET_DATA` (the user's value or `~/formnet`) and `FORMNET_ADDR=127.0.0.1:8760`.
2. The server prints `formnet window key [hex]`, then the ready line with the real port (it moves aside when 8760 is taken). The shell takes the port only from that line.
3. The main window opens `http://127.0.0.1:PORT/`; an initialization script, run only for that exact origin, writes the token and the window key into `sessionStorage`. A run-time capability allows the page and nothing else.
4. Downloads from the server's own addresses go to the Downloads folder under a free name and are revealed when done; any other download is cancelled.
5. On close, the shell drops the sidecar handle (closing its stdin); the server stops itself. On Windows the job object ends it even if the shell is killed.
6. If the server exits before the ready line, or 90 seconds pass, the shell stops it and shows one native error dialog with the reason and the last lines.

## The contract

1. The shell never writes the token or the window key to disk or to the address bar.
2. Navigation stays on the server's loopback origin; everything else opens outside.
3. Menus are built by the page from `app-menus.ts`; the shell builds none of its own (macOS's menu bar is built by `native-menu.ts` through Tauri's menu API).
4. `cargo check --locked` must pass for macOS, Windows and Linux; `Cargo.lock` is committed.

## Gotchas

- The window's titlebar on Linux and Windows is drawn by the page; v0.13.0 has not been seen on a real Linux or Windows display.
- A leftover `formnet-server` from a crash is asked to quit by the next start through `/api/quit`.
- The Linux AppImage used to crash on Wayland desktops with the bundled Wayland libraries; v0.12.0 uses the system's.

## Related

[[Architecture]] · [[Window]] · [[Releasing]] · [[Troubleshooting]]
