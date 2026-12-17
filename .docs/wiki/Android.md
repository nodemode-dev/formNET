# Android

FormNET for Android (v0.13.0, contract C5, group C) is the same Go server and the same window as the desktop app. The server is cross-compiled for android/arm64 and shipped inside the APK as a native program; a Kotlin shell starts it, unwraps the key store's data key with the Android Keystore, and shows the window in a WebView. Android 14 (API 34) or later, arm64 only. **In testing:** the Kotlin compiles and the server builds, but no APK was run on a device for the release.

## Layout

| Path | What lives there |
| --- | --- |
| `setup/build_android` | The build: window, server for android/arm64, notices, `./gradlew assembleRelease`, the APK copied to the release-dist folder |
| `android/build.gradle.kts`, `android/settings.gradle.kts`, `android/gradle.properties` | One app module; AGP 8.13.2, Kotlin 2.2.21, no Chaquopy |
| `android/app/build.gradle.kts` | `minSdk 34`, `targetSdk 35`, `arm64-v8a`, version from the `Makefile` or `-PformnetVersion`, signing from `FORMAI_ANDROID_*` (then `FORMPDF_ANDROID_*`), else the debug key |
| `android/app/src/main/AndroidManifest.xml` | One activity; View, Send and Send multiple for HAR (types application/har+json and application/x-har) and sessions (application/x-formnet-session); the engine provider |
| `android/app/src/main/java/ai/nodemode/formnet/Engine.kt` | Starts `libformnet_server.so serve` from the native library folder in desktop mode, writes the data key on stdin, reads the window key and the address |
| `android/app/src/main/java/ai/nodemode/formnet/MainActivity.kt` | The WebView, the token and window key in `sessionStorage` for that origin only, `window.__FORM_PLATFORM__` (desktop, tablet or phone), files in, the save sheet, the Termux bridge |
| `android/app/src/main/java/ai/nodemode/formnet/Files.kt` | Reading handed-over files; copying a download into the chosen document |
| `android/app/src/main/java/ai/nodemode/formnet/SecretKey.kt`, `Termux.kt`, `EngineProvider.kt` | The family's shared files, unchanged but for the package line |
| `android/app/src/main/res/` | The shell's six sentences in every language the window has |
| `web/src/android.ts` | The page's side: form factor, Termux calls, incoming files |
| `internal/machine/take_android.go` | The machine view's "not available" snapshot |
| `android/HASHOUT_LOG.md`, `android/README.md` | Reasons and the short how-to |

## How the APK is built

```sh
setup/build_android [VERSION]    # VERSION defaults to the Makefile's
# -> release-dist/formNET-VERSION-android-arm64.apk
```

Needs Java 17, the Android SDK (`ANDROID_SDK_ROOT` or `ANDROID_HOME`), Go (the `go.mod` version) and Node 22. The NDK 28.2.13676358 is installed through `sdkmanager` unless `NDK_HOME` names one. The four steps: build `web/`; `go build` with `GOOS=android GOARCH=arm64 CGO_ENABLED=1` against the NDK's `aarch64-linux-android34-clang` into libformnet_server.so under android/staged/jniLibs/arm64-v8a, a folder the script writes and git ignores (cgo so names resolve through Android's resolver; `CGO_ENABLED=0` also builds); write the Android notices into the staged assets; `./gradlew assembleRelease`. FormNET carries no formai-binaries program, so `FORMAI_ANDROID_ALLOW_MISSING_BINARIES` changes nothing.

In releases, formcompiler's experimental `android` extra (in its registry entry apps/formNET.json) runs `setup/build_android "$FORMCOMPILER_VERSION"` on Ubuntu 24.04 with Java 17 and attaches `release-dist/*.apk`. A failed experimental extra does not block the desktop release.

## What works and what does not

| Works | Not available (the app says so where each would be) |
| --- | --- |
| The proxy on `127.0.0.1:8761`, Flows, Hosts, rules, breakpoints, throttle, HAR and session files | The Machine view (no app can read the connection table since Android 10) |
| Opening `.har` and `.formnet` files shared to FormNET (`content:` only, 20 files and 100 MB per hand-over, 50 MB each) | The system proxy switch (the person sets the Wi-Fi proxy) |
| The Assistant, Ollama by address, Claude Code, Codex, OpenCode and Grok Build in Termux (needs Termux and its Run commands permission) | Terminals inside the app (`internal/terminal` is off on Android) |
| Desktop, tablet and phone layouts; every menu in one row | Anything needing root, such as packet capture; no VpnService is used |

HTTPS: the person installs the root from Android's Settings; each app decides whether to trust a user certificate (Chrome does, most apps do not).

## Saving through ACTION_CREATE_DOCUMENT

Every download the window starts (Export HAR, Export HAR with secrets, Export Session, the cURL script's Download, Download Root Certificate) reaches the WebView's `setDownloadListener`, because the server answers them as attachments. `MainActivity` accepts only the server's own addresses, asks where to save with `ACTION_CREATE_DOCUMENT` (the file name guessed from the response), and `Files.download` copies the response into the chosen document. Download links carry the run's token as a query parameter, so no cookie is needed.

**Known gap:** File > Save Session... is not a download. The server writes the session into `<data>/sessions`, which on Android is inside the app's private storage, so that save does not go through `ACTION_CREATE_DOCUMENT` and the file is not visible to other apps. Export Session is the way to a shareable file. Copy All as cURL's Copy goes to the clipboard, not a file.

## The contract

1. Never edit `SecretKey.kt`, `Termux.kt` or `EngineProvider.kt` except the package line; they are the family's shared files.
2. Every save to a user-visible place goes through `ACTION_CREATE_DOCUMENT`; never write to shared storage directly.
3. The data key reaches the server only on stdin and is zeroed after; never in a file, the environment or a log.
4. The bridge (`FormnetAndroid`) answers only the server's own page.
5. A new shell sentence goes into every `values-*` folder.

## Related

[[Manual-Android-and-Touch]] · [[Keys-and-Providers]] · [[Releasing]] · [[Getting-Started]]
