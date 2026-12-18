# Manual: Flows, Hosts and Machine

The three views you read recordings in. Flows lists every request through the proxy, Hosts sums them per host, and Machine shows every connection the computer holds, proxy or not.

## Flows (Mod+1)

Each row is one exchange: **Time, Process, Method, Host, Path, Status, Type, Sent, Received, Duration**. Rows a rule changed are marked "Changed by [rules]", and rows the throttle slowed "Slowed by the throttle". An opaque HTTPS tunnel is a row too, with host and bytes only.

- **Live** (View > Live, or the Live and Paused button) keeps the table following new flows. Paused, the rows stay put while flows keep arriving; **Scroll to the newest flows** jumps back.
- The table draws the newest rows that match the filter, up to **Rows drawn in the Flows table** (500 unless changed in Preferences > General). An export always takes every matching flow.
- Arrow Up and Arrow Down move the selection; Enter or Space selects a row; Esc closes the detail pane.
- The Process column is filled where the platform reports it. On Windows programs are named every 2 seconds, so a very short request may show none.

## Filters

Press the slash key (/) or Mod+F (Edit > Filter...) to reach the filter box.

- **Plain text** matches the address, method, status, process and response type. Turn on **Body** to search inside recorded bodies too.
- **Typed filters**, as a browser's developer tools take them: `status-code:404`, `status-code:4xx`, `status-code:400-499`, `method:POST`, `method:GET,POST`, `domain:*.example.com`, mime-type: with a type or a prefix (mime-type:image/, mime-type:application/json), `larger-than:100k`, `larger-than:2m`, `process:curl`. A `-` in front inverts one. A token FormNET cannot read is named with the forms it takes.
- **Quick filters** (chips): status classes (2xx to 5xx), Errors, the methods GET, POST, PUT, PATCH, DELETE, OPTIONS, and the types JSON, HTML, JS, CSS, Images, Media, WebSocket, Other.
- **More filters**: From session, Rules (only flows a rule changed), Throttled, the smallest and largest response size in KB, the shortest and longest duration in ms, Process (part of the name, such as curl), **Focus on hosts** and **Ignore hosts** (names or globs such as `*.example.com`, separated by commas). **Clear all filters** resets them.

The filters are kept while the window stays open (a reload keeps them); a new start of FormNET begins with none.

## The detail pane

Click a flow to open its details: tabs **Summary**, **Request**, **Response**, **Timing**, and **Messages** for a WebSocket. **Close details** or Esc closes it.

- **Resend** sends the same request again; **Edit and resend...** opens it with its Method, URL, Headers (Add header, Remove header) and Body to change first, then **Send**. A resent flow says "Resent from" and offers **Show the original flow**.
- **Make a Rule...** opens a new rule matched to this flow ([[Manual-Rules-Breakpoints-Throttle]]).
- **Open Breakpoints** appears while the flow is paused at a breakpoint.
- **Add [host] to passthrough** appears when the program refused FormNET's certificate.

### Bodies

A body shows in one of **Pretty** (indented, coloured JSON, HTML and XML with folding), **Raw**, **Hex**, **Image** or **Form**, as fits the body. **Find in body** searches it, and **Copy the text shown** copies it. gzip, deflate, br and zstd bodies are decoded for display. A body longer than the limit (256 KB unless `FORMNET_BODY_LIMIT` says otherwise) is marked "cut at the body limit". A large body shows its first lines at once and the rest shortly after.

### WebSocket messages

The Messages tab lists each message: **Sent** by the program or **Received** from the server, Text or Binary, Ping and pong, and Close. Filter by **Direction**; choose one to read it. A message is cut at 64 KB; permessage-deflate messages are shown compressed, not decoded. When memory runs short the oldest messages are let go and the counts remain.

## Hosts (Mod+2)

One row per host, grouped under its domain ("Hosts under [domain]"), with requests, errors and bytes sent and received. Widely documented third parties carry a small label; it is a reading aid, never a verdict about the host. Choose a host to show its flows in Flows (a "host:" chip appears in the filter; **Remove the host filter** clears it).

## Machine (Mod+3)

The connections the whole computer holds, by process, read every 2 seconds with the tools the system already has (lsof, ps and nettop on macOS, /proc on Linux, netstat on Windows). No administrator rights are needed and no proxy is involved.

- **Processes with connections** on the left; choose one for **Connections of [name]**. Connections closed since the last sample are marked.
- **Sort**: Most connections first, Most bytes first, or By name. Rows keep their places between samples until you sort again. The order it opens in is in Preferences > Machine > Display.
- Remote addresses are numbers unless reverse DNS is turned on (`FORMNET_REVERSE_DNS=1` when starting the server).
- On Android this view says Android does not let apps read the device's connections ([[Manual-Android-and-Touch]]).

## Related

[[User-Manual]] · [[Manual-Files-and-Export]] · [[Manual-Capture-and-HTTPS]]
