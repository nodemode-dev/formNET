# Getting Started

How to get FormNET: the released desktop app, the Android APK, or a build from source on macOS, Linux or Windows.

## The desktop app

Download FormNET for macOS, Windows or Linux from formai.tools (the README's Download table links each), or take the files from FormNET's releases on FormCompiler, which builds and publishes every release. Updates come through FormPortal; FormNET has no updater of its own and never checks for one.

FormCompiler builds macOS (Apple silicon and Intel), Linux (x64 and arm64: deb, rpm, AppImage) and Windows x64 (MSI and NSIS installers), plus the standalone `formnet` server binaries with their licences.

## The Android APK

`formNET-[version]-android-arm64.apk`, for Android 14 or later on arm64, comes from FormCompiler's experimental Android build when the release carries one. See [[Android]] and [[Manual-Android-and-Touch]].

## From source

**Requires:** Go 1.26 (`go.mod` pins 1.26.9) and Node.js 22. For the desktop app also Rust through rustup and, on Linux, WebKitGTK and the packages `./build_app` names; on a Mac, the Xcode command line tools.

### macOS and Linux

```sh
git clone git@github.com:nodemode-dev/formNET.git
cd formNET
make build          # web/ into web/dist, then bin/formnet with the client embedded
./bin/formnet       # serve: client and proxy; prints the address with this run's token
./bin/formnet open  # opens that address in your browser
```

`make build` runs `web/oc_install` (`npm ci`) the first time. The server listens on `127.0.0.1:8760` (window and API) and `127.0.0.1:8761` (proxy), moving to free ports when those are taken. `./bin/formnet help` lists every command and every `FORMNET_*` setting.

### Windows

The `Makefile` needs a POSIX shell. On Windows, use `build_app.bat` for the desktop app, or build the parts by hand in PowerShell:

```powershell
cd web; npm ci; npm run build; cd ..
go build -o bin\formnet.exe ./cmd/formnet
bin\formnet.exe
```

### Developing the window

```sh
cd web && npm ci && npm run dev
```

Vite serves the client on `http://localhost:5186`, proxied to a running `formnet` (start the built server first). `npm run typecheck` runs the TypeScript check, `npm run build` type-checks and builds into `web/dist`.

### The desktop app, locally

| System | Command | Result |
| --- | --- | --- |
| macOS, Linux | `./build_app` | Checks Go and Node and that the `Makefile` and `web/package.json` carry the same version, builds the client and the server binary in the bin folder, checks the desktop toolchain, then bundles: FormNET.app and a .dmg on macOS; .deb, .rpm and .AppImage on Linux, under src-tauri/target/release/bundle |
| Windows | `build_app.bat` | The same, with MSI and NSIS installers |

Options shared by both: `--server-only` (stop after the server binary), `--all` (every server release target into the release folder with licences and `SHA256SUMS`, no desktop app), `--skip-web`, `--debug`, `--bundles LIST`, `--clean`, `--yes` (install Rust or the Linux packages without asking), `--config JSON`. `tools/build_desktop` is the bundling half and is not run by hand.

### The standalone server for every platform

`make release` builds `formnet` for linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and windows/amd64 into the release folder, with `formnet_[version]_licenses.tar.gz` and `SHA256SUMS`.

### The APK, locally

`setup/build_android [VERSION]` writes formNET-VERSION-android-arm64.apk into the release-dist folder. It needs Java 17, the Android SDK (`ANDROID_SDK_ROOT`), Go and Node 22; see [[Android]].

## First run

1. Start FormNET. Home shows the proxy address.
2. `curl -x http://127.0.0.1:8761 http://example.com/` and watch the flow appear.
3. `./bin/formnet ca trust` prints the command that trusts the root for your user, so HTTPS is opened.

## Related

[[Architecture]] · [[Development-Workflow]] · [[Troubleshooting]]
