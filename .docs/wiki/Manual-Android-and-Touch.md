# Manual: Android and Touch

FormNET for Android runs the same proxy and the same window on a phone or tablet with Android 14 or later (arm64). It is new in v0.13.0 and **in testing**: it has been built and compiled, but not yet run on a device by the maintainers, so expect rough edges and report what you find.

## Install

Download `formNET-[version]-android-arm64.apk` from the release when it carries one (FormNET's releases are published from FormCompiler, whose Android build is experimental and may be missing from a release), open it on the device and allow the install. The app is `ai.nodemode.formnet`.

## The window on Android

- On a wide screen with a mouse, the desktop layout; on a tablet, a touch-sized one; on a phone, one column.
- Every menu is in one row that scrolls sideways.
- Window > New Terminal, Minimize, Maximize and the Install commands are greyed out.

## What works

- The proxy on `127.0.0.1:8761` (or the port Setup shows), **Flows**, **Hosts**, rules, breakpoints, throttle, HAR and session files.
- The **Assistant** with the provider you choose, **Ollama** by its address, and **Claude Code, Codex, OpenCode and Grok Build** started in Termux when Termux has them (the terminal panel offers them once Termux is installed and has given FormNET permission).
- Opening files: a `.har` or `.formnet` file shared to FormNET, or opened with it, opens in it (up to 20 files and 100 MB at a time).

## Point apps at it

Use an app's own proxy setting, or the Wi-Fi network's manual proxy: host `127.0.0.1`, port as Setup shows. Apps that ignore both are not recorded.

## HTTPS on Android

1. File > Download Root Certificate... and save `formnet-ca.pem`.
2. In Android's Settings: Security, Encryption and credentials, Install a certificate, CA certificate, and pick the file.

Each app decides whether it trusts a certificate you installed. Chrome does; most other apps do not, so their HTTPS stays counted as tunnels.

## Saving on Android

Every export (Export HAR, Export HAR with secrets, Export Session, Copy All as cURL's Download, Download Root Certificate) opens Android's save sheet through `ACTION_CREATE_DOCUMENT`, so you choose the folder and the name. If you cancel, nothing is saved.

**Known gap:** File > Save Session... does not use the save sheet. It writes the session into the `sessions` folder inside the app's own storage, where only FormNET can see it, and Open Session lists it from there. To get a session file you can keep or share elsewhere, use File > Export Session....

## Not available on Android

FormNET says so where each would be:

- the **Machine** view (Android has not let apps read the connection table since Android 10),
- the **system proxy** switch (set the Wi-Fi proxy yourself),
- **terminals** inside the app,
- anything that needs root, such as packet capture.

## Keys on Android

Provider keys are sealed in the app's data folder with a key the Android Keystore protects. If that key cannot be opened, FormNET does not start and says why; clearing the app's storage starts over (and removes your saved keys and sessions).

## Related

[[User-Manual]] · [[Manual-Files-and-Export]] · [[Android]]
