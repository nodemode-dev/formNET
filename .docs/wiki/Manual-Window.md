# Manual: the Window

FormNET's window has a titlebar with the menus, an options bar with the view tabs and the filters, the current view, an optional terminal panel, and a status bar. Home covers the views when there is nothing to show yet.

## Home

Home shows at launch while the recording is empty and leaves when the first flow arrives or you choose a view. It greets you, shows the proxy address with **Copy proxy address**, and offers **Start from a program**, **Trust the root certificate...**, **Open Flows**, the **Views** (Flows, Hosts, Machine, Setup), the **Top hosts** and the **Busiest processes**, each with **See all**.

- The brand mark at the top left opens Home at any time (View > Home does too). Home opened that way stays while flows arrive; Esc leaves it, or **Back to Flows**.
- Preferences > General > Startup decides whether Home shows at launch and whether it comes back when Clear Recording empties the list.

## The four views

| View | Key | What it shows |
| --- | --- | --- |
| Flows | Mod+1 | Every request through the proxy: Time, Process, Method, Host, Path, Status, Type, Sent, Received, Duration ([[Manual-Flows-and-Hosts]]) |
| Hosts | Mod+2 | Requests, errors and bytes each way per host, grouped by domain |
| Machine | Mod+3 | Every connection the computer holds, by process (desktop only) |
| Setup | Mod+4 | The proxy's state and address, the HTTPS and root certificate state, the system proxy, the passthrough list, and copyable lines that point a Shell, PowerShell, Python, Node.js or Java program at the proxy |

## The titlebar

- **Menus:** File, Edit, View, Tools, Window, Help ([[User-Manual]]). A long menu opens under its name, at most three quarters of the window tall, and scrolls; a small pill with a down arrow says there are more rows.
- **Search commands:** the search field on the right finds any enabled command by name and shows its shortcut. Enter runs it.
- **Light or dark:** the theme button switches between the light and dark themes chosen in Preferences > Interface (Shift+Mod+L, or View > Light or Dark).
- **Show Terminal:** opens the terminal panel (Mod+J).
- **Window buttons** (Windows and Linux desktop app): minimize, maximize and close, drawn by FormNET. Double-click the titlebar to maximize; drag its empty part to move the window; every edge resizes it.

On Linux, Preferences > Interface > Titlebar > **Use the desktop's titlebar** (also View > Use the desktop's titlebar) gives the window back the desktop's own titlebar, with FormNET's menus in a row under it. It changes the open window at once and is remembered for the next start. On macOS the window has the system's traffic lights and the menus are in the menu bar.

## The options bar

Under the titlebar: the view tabs (Flows, Hosts, Machine, Setup), and for Flows the filter box (press the slash key to reach it), the **Body** switch, the quick filter chips and **More filters**, **Live** or **Paused**, **Clear**, and **Export HAR**. The count reads "N of M flows" when a filter hides some.

## The status bar

From left to right: whether the window is connected to the FormNET server (Connected, Reconnecting or Server offline), the proxy's address and whether it is listening, HTTPS opened or tunnelled and whether the root is trusted, other devices when capture from them is on, the hosts and bytes readout (click for the next readout, Shift+click for the previous), the flow count, and for Machine the age of the last sample. Errors show for six seconds in the status bar and as a notice.

## Look and size

- **Themes:** Preferences > Interface > Theme. The Form family's 26 themes come first, then 13 more looks; new users start in FORM-DARK with FormNET's violet accent. Right-click a theme to favorite it. **Match System Appearance** switches between your chosen light and dark themes with the computer.
- **Interface size:** View > Zoom In (Mod+=), Zoom Out (Mod+-), Actual Size (Mod+0), or Preferences > Interface: 75, 90, 100, 110, 125 or 150%, or Custom from 50 to 200%. In the desktop app the size is the window's own zoom and is kept between starts.
- **Interface Text Size:** Small, Default, Large or Larger, for the text only.
- **Language:** Preferences > Interface > Language. Host names, paths, headers and bodies stay as the programs sent them.

## Related

[[User-Manual]] · [[Manual-Settings]] · [[Manual-Keyboard-Shortcuts]]
