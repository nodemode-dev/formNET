---
name: menus
description: "Explains FormNET's menus and titlebar per platform: one command list feeding the menus, shortcuts, the assistant and Android's menu row; the own titlebar on Linux and Windows, the Linux setting for the desktop's titlebar, macOS menus only in the global menu bar, and the agent dock's entries. Use when the person cannot find a menu or command, asks about the titlebar, or asks which agents the dock offers."
---

# Menus, titlebar and the dock

## Purpose

Point the person at the right place for a command on their platform.

## One command list

Every command (File, Edit, View, Tools, Window, Help) is defined once in `web/src/ui/app-commands.ts` and placed in menus by `web/src/ui/app-menus.ts`. The menus, the keyboard shortcuts, the assistant's tools and Android's menu row all read that list, so a command has the same name and shortcut everywhere.

## By platform

| Platform | Titlebar | Menus |
| --- | --- | --- |
| Linux | FormNET's own: icon area, menus, centred title, minimise, maximise, close; drag on empty space, double-click maximises, resize on every edge | in the titlebar |
| Linux, Preferences, Interface, Use the desktop's titlebar | the desktop's | in a row of their own under it; applies at once and when the window is next built |
| Windows | FormNET's own, as on Linux | in the titlebar |
| macOS | the system's, with the traffic lights | only in the global menu bar at the top of the screen; never inside the window |
| Android | none | the full menu row, every top-level menu, scrolling sideways when narrow |
| A browser page (`formnet open`) | the browser's | in the page's own row |

## The dock

Window, Terminal (Ctrl or Cmd+J). On the desktop it lists the programs it finds: Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity and Ollama, with the missing ones under Not found and their install line. The Assistant tab is always there. On Android it shows Assistant, Ollama by address and the Termux agents Termux reports, and no terminals.

## Failure modes

- No menus visible on macOS inside the window: expected; use the menu bar at the top of the screen.
- The titlebar setting is missing: it exists only in the Linux desktop app.
