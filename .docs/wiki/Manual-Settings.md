# Manual: Settings

Preferences (Mod+,, or Edit > Preferences > Preferences...) has a rail of pages on the left and one scrolling pane of cards. Each page is also its own item in Edit > Preferences (General..., Interface..., Capture..., Machine..., Rules..., Throttle..., Other Devices..., Agents and Scripts..., Assistant...). Esc or **Done** closes it. A card folds with its header; the rail can be collapsed to icons.

Choices about the window (theme, size, language, Home) are kept by the window. Choices about capture (HTTPS, passthrough, system proxy, rules, throttle, other devices, upstream proxy, providers) are kept by the server in `settings.json` in the data folder; an environment variable set when the server starts (such as `FORMNET_INTERCEPT`) wins for that run and is not written there. Keys and passwords are never in `settings.json`: they go to the system keychain (macOS Keychain, Windows Credential Manager, a Linux Secret Service), or where there is none to an encrypted file whose key is kept in your config folder, apart from it.

## General

| Card | Settings |
| --- | --- |
| Startup | **Show Home screen at launch** (on), **Show Home screen when the recording is cleared** (off), and on the Linux AppImage **Add to the applications menu (AppImage)** |
| Behavior | **New flows keep the table following when FormNET starts** (on), **Rows drawn in the Flows table** (100 to 5000, 500), **Ask before Clear Recording** (on) |
| Settings Storage | The **Data folder** in use |
| Reset | **Reset All Preferences...**: every preference of this window goes back to how FormNET comes, and the window reloads. The recording, the root certificate and the server's settings are kept |
| About | FormNET's version and **Third-Party Notices...** |

## Interface

| Card | Settings |
| --- | --- |
| Theme | The theme swatches (right-click to favorite), **Match System Appearance** (off), **Light theme** and **Dark theme** (Light and FORM-DARK), **Accent** (a colour), **Accent intensity (%)** (0 to 150, 100). The note says theme and accent are shared with NodeMode on this device (the family-wide `nodemode_ui_settings` key) |
| Language, Text and Scale | **Language**, **Interface Text Size** (Small, Default, Large, Larger), **Interface size** (75%, 90%, 100%, 110%, 125%, 150% or Custom) and **Custom size (%)** (50 to 200) |
| Motion and Notices | **Enable animations** (on), **Notice stays (seconds, 0 is automatic)** (0 to 30), **Show Tool Tips** (on) |
| Titlebar | Linux desktop app only: **Use the desktop's titlebar** ([[Manual-Window]]) |

## Capture

System Proxy, HTTPS, Root Certificate, Passthrough, Proxy (the proxy's address and whether it is Listening) and Upstream Proxy. Each is described on [[Manual-Capture-and-HTTPS]].

## Machine

**Sampling** explains how the connection table is read (every 2 seconds, `FORMNET_MACHINE_INTERVAL` changes it at the server's start). **Display** has **Process list order**: Most connections first, Most bytes first, or By name.

## Rules and Throttle

The rule list, **Apply rules**, and the Breakpoints card; the throttle switch, network and hosts. See [[Manual-Rules-Breakpoints-Throttle]].

## Other Devices

**Let other devices on this network use the proxy**, **Allowed addresses**, **Proxy server**, **Port**, and the **Certificate page** with steps for Android and for another computer. See [[Manual-Capture-and-HTTPS]].

## Agents and Scripts

The **API** card, for scripts that read the recording: the **API address**, the **Token** (Show, Hide, **Copy token**), the **Token file**, an **Example** curl line with **Copy example**, and **Send the traffic of new terminal tabs to Flows**. The token reads; changes need the FormNET window itself ([[Manual-Assistant-and-Agents]]).

## Assistant

The **Providers** card:

1. **Turn on the assistant** (off until you turn it on).
2. **Provider**: OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, or **Add your own provider** (any OpenAI-compatible address; **Remove this provider** removes it).
3. **Address** (fixed for the hosted presets; any address for Ollama, LM Studio and your own), **Model** (type one or press **List models**).
4. **Key**, then **Save key**. **Remove key** deletes it. A local server such as Ollama or LM Studio usually needs none.
5. **Apply**.

A key is sent only to its own provider's address.

## Related

[[User-Manual]] · [[Manual-Window]] · [[Manual-Keyboard-Shortcuts]]
