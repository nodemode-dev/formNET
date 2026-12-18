# Manual: Files and Export

Everything FormNET records stays in memory until you save or export it. This page covers the File menu: sessions, HAR files, cURL scripts and the root certificate, and where each file goes.

## Where files go

| Where you run FormNET | Exports (HAR, Export Session, cURL Download, the root certificate) | Saved sessions |
| --- | --- | --- |
| Desktop app (macOS, Windows, Linux) | Your Downloads folder, under a free name (a file is never replaced), then shown in the file manager | The `sessions` folder in FormNET's data folder (`~/formnet` unless `FORMNET_DATA` says otherwise) |
| Browser (`formnet serve`) | Wherever the browser saves downloads | The same `sessions` folder |
| Android | Android's save sheet asks where, through `ACTION_CREATE_DOCUMENT` ([[Manual-Android-and-Touch]]) | The `sessions` folder inside the app's own storage (see the note there) |

## Sessions

A session file (`.formnet`) keeps a whole recording: every flow as it was captured, with its bodies and WebSocket messages, and the passwords, tokens and cookies the requests carried. Keep it private.

- **File > Save Session...** (Shift+Mod+S): a **Name** (today's date and time to start with) and the **Folder** it goes to. A name already taken is refused, so a save never replaces a file.
- **File > Open Session...** (Mod+O): the saved sessions with their flows, size and date, or **Choose a file...** to open one from elsewhere (a .formnet, .json or .gz file). Opening replaces the recording, so FormNET asks first while flows are kept; capture then goes on into the same list. Flows from a session can be found with the From session filter.
- **File > Export Session...**: the current filtered view as `formnet-session.formnet`, after a warning about what it holds.
- **File > Close Session**: back to the live recording (only while a session is open).

## HAR files

HAR 1.2 is the format browsers' developer tools read and write.

- **File > Import HAR...** reads a HAR from a browser or another tool into the list.
- **File > Export HAR...** (Mod+S, also the Export HAR button in the options bar) saves the flows that match the current filter as `formnet.har`, with secrets taken out: the values of Authorization, Proxy-Authorization, Cookie and Set-Cookie and of headers named like a token, key, secret, password or session, every cookie, query, form and JSON body fields with such names, and the user part of every address read `[redacted]`. The file's comment lists everything that was redacted. Binary bodies and multipart form data are not inspected.
- **File > Export HAR with secrets...** writes everything as captured, as `formnet-with-secrets.har`, after a warning: anyone with the file can sign in as you.

## Copy All as cURL

**File > Copy All as cURL...** builds one script that sends every listed request again. Choose the **Shell** (sh, PowerShell or cmd) and whether to **Include passwords, tokens and cookies** (off by default), then **Copy** or **Download**. If the clipboard cannot be reached, use Download.

## The root certificate

**File > Download Root Certificate...** saves `formnet-ca.pem`, for installing on another device or in a program that keeps its own list of trusted roots. The private key is never downloadable.

## Clear Recording

**File > Clear Recording** (Mod+K) drops every flow kept so far. FormNET asks first unless Preferences > General > **Ask before Clear Recording** is off. Export a HAR or save a session first if you want to keep them.

## How much is kept

FormNET keeps at most 5000 flows and up to 256 KB of each body in memory (the server's `FORMNET_FLOW_LIMIT` and `FORMNET_BODY_LIMIT`). Older flows are let go first. An export takes every matching flow that is still kept.

## Related

[[User-Manual]] · [[Manual-Flows-and-Hosts]] · [[Manual-Android-and-Touch]]
