---
name: export-har
description: "Exports recorded flows as a HAR 1.2 file into FormNET's exports folder, redacted by default, and keeps it on the machine. Use when the person wants a recording to open in browser developer tools or another HAR viewer, or asks to save or share a capture."
---

# Export a HAR file

## Purpose

Write the flows the person wants into one file they can open locally. Hands back the file path and what the file does and does not hold.

## Preconditions

The flows exist (`read-flows`). Tunnels and refused flows have no HTTP shape and are not exported.

## Procedure

1. **Choose the flows** with the same filters as `list_flows` (`host`, `domain`, `kind`, `client`, `q`, `since`, `pending`) and an optional `limit` for the newest matches.
2. **Choose a plain file name**, such as `checkout-bug.har`: letters, digits, dot, dash and underscore, starting with a letter or digit. `.har` is added when missing. A path, a separator or `..` is refused, and so is a name that already exists: exports never replace a file.
3. **Call `export_har`.** FormNET first asks the person in its own window; the call waits up to two minutes for their answer and is refused when they deny it, nobody answers, or no FormNET window is open. It writes only into `[data]/exports`, a folder private to the person, and returns `path`, `bytes` and `redacted`.
4. **Secrets are always left out.** There is no option to keep them. The values of credential headers (Authorization, Proxy-Authorization, Cookie, Set-Cookie and headers named like a token, key, secret, password or session), every cookie value, and query, form and JSON body fields with such names read `[redacted]`. The file's `log.comment`, each entry's `comment` and the answer's `redacted` name what was redacted. Binary bodies and multipart form data are not inspected, so they may still hold personal data.
5. **Keep it on this computer.** Tell the person where the file is. Do not attach it to an issue, upload it, paste it or copy it elsewhere. If they want to share it with someone, say what it contains and let them decide and do it themselves.
6. **From a shell instead:** `GET /api/export/har` with the same filters and the bearer token streams the document; never add `secrets=1`: that form is for the person's own "Export HAR with secrets..." in the window.

## Gate

The file exists under `[data]/exports`, and the answer lists what was redacted.

## Hands back

The path, the size, and what was redacted.

## Owned resources

- `references/mcp-tools.md` the `export_har` parameters.
