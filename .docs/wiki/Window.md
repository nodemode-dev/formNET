# Window

`web/` is FormNET's window: vanilla TypeScript and Vite, no UI framework, in the Form family's shell (titlebar with menus, view tabs, options bar, status bar, Home, Preferences with its rail and wire, the shared tokens and themes). It is built into `web/dist` and embedded into the Go binary, so the same page runs in the desktop app, in a browser against `formnet serve`, and in the Android WebView.

## Layout

| Path | What lives there |
| --- | --- |
| `web/src/main.ts`, `web/src/ui/app.ts` | Start-up; the window built once: menus, views, dock, status bar, global keys |
| `web/src/ui/app-commands.ts` | Every command, its label, its keys and its enabled and checked state (one registry for menus, keys, Home, the titlebar search and the Assistant) |
| `web/src/ui/app-menus.ts` | The six menus as lists of command ids |
| `web/src/ui/menu.ts`, `native-menu.ts` | The in-window menu bar; the macOS menu bar built from the same list (always on macOS in the desktop app) |
| `web/src/ui/caption-buttons.ts`, `titlebar-tools.ts` | Window buttons and the Linux desktop-titlebar switch; the theme toggle, command search and Show Terminal |
| `web/src/ui/flows-view.ts`, `flow-detail.ts`, `flow-filters.ts`, `options-bar.ts`, `body-viewer.ts`, `ws-messages.ts` | Flows, the detail pane, the filters, bodies, WebSocket messages |
| `web/src/ui/hosts-view.ts`, `machine-view.ts`, `setup-view.ts`, `home.ts`, `status.ts` | The other views, Home, the status bar |
| `web/src/ui/settings-dialog.ts`, `web/src/ui/panels/` | Preferences and its sections (capture, devices, rules, throttle, upstream, system proxy, agents, providers, storage, about) |
| `web/src/ui/session-dialog.ts`, `curl-dialog.ts`, `resend-dialog.ts`, `rule-dialog.ts`, `breakpoint-dialog.ts`, `approval-dialog.ts` | The dialogs |
| `web/src/ui/dock-adapter.ts`, `dock-tabs.ts`, `web/src/dock/` | The terminal panel: FormNET's adapter and own tabs (Assistant, Android's Ollama and Termux tabs); `web/src/dock/` is the family's module 2.4.0, copied byte for byte |
| `web/src/api.ts`, `api-data.ts`, `api-traffic.ts`, `api-approvals.ts`, `api-providers.ts`, `live.ts`, `session.ts` | API clients, the event stream, the token and window key in `sessionStorage` |
| `web/src/filters.ts`, `state.ts` | The filter model (typed filters such as `status-code:404`) and the window's store |
| `web/src/android.ts` | The Android bridge: form factor, Termux calls, files handed over |
| `web/src/ui/i18n/`, `web/src/ui/i18n.ts` | Every family language; `t()` and the page translator |
| `web/src/styles/` | `tokens.css` (colours, sizes, every `z-index`), `shell.css`, `views.css` and the rest |
| `web/public/theme-boot.js` | Theme and titlebar mode before the first paint (the server's CSP allows no inline script) |
| `web/tests/window/test_window.py` | The Playwright smoke CI runs |
| `web/HASHOUT_LOG.md` | What was ported from FormVis and why each change was made |

## How it works

`app.ts` builds every element once and subscribes views to the store; updates patch in place with the helpers in `web/src/ui/dom.ts`. Commands are registered once in `app-commands.ts`; the menu bar, the macOS menu bar, the keydown handler (`commands.forEvent`), Home's buttons (`data-cmd`), the titlebar search and the Assistant's tool list all run them by id. Preferences runs a command through the `formnet:run` document event. The page reads the token from the `?token=` query once, stores it in `sessionStorage`, and removes it from the address; the window key comes from the desktop or Android shell, or from the `#claim=` code in a browser.

## The contract

1. Zero DOM flash: build once, patch in place. Colours and `z-index` only from `web/src/styles/tokens.css`; icons only from `web/src/ui/icons.ts`.
2. A new command goes into `app-commands.ts` with its label; it appears in a menu only through `app-menus.ts`. Then update [[User-Manual]], [[Manual-Keyboard-Shortcuts]] and this page.
3. Every visible string goes through `t()` and into every table in `web/src/ui/i18n/`.
4. Every `localStorage` key starts with `formnet.` (Reset All Preferences removes them), except the family-shared `nodemode_ui_settings`.
5. Never edit `web/src/dock/`; FormNET's side is `dock-adapter.ts` and `dock-tabs.ts`.
6. Every chooser is the family dropdown (`web/src/ui/dropdown.ts`).

## Gotchas

- The macOS desktop app draws no menu bar in the window; shortcuts are owned by the system menu bar, so a key never runs twice.
- Edit commands (Undo to Select All) are left to the browser in text fields; on macOS the menu sends them to the shell's `text_edit`.
- `npm run dev` serves on 5186 with `strictPort`, so another app on that port stops it.
- Downloads are plain links to token-bearing server addresses; each shell decides where they land ([[Desktop-Shell]], [[Android]]).

## Related

[[Architecture]] · [[Server-and-API]] · [[Desktop-Shell]] · [[User-Manual]]
