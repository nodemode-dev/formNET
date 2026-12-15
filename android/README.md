# FormNET for Android

The same FormNET server and window as the desktop app, for Android 14 (API 34) and newer on arm64.

```sh
setup/build_android [VERSION]    # from the repository root
# -> release-dist/formNET-VERSION-android-arm64.apk
```

`setup/build_android` builds the window (`web/`), cross-compiles the Go server for android/arm64 against the NDK (28.2.13676358, API 34) into `android/staged/jniLibs/arm64-v8a/libformnet_server.so`, stages the notices, and runs `./gradlew assembleRelease` here. It needs Java 17, the Android SDK (`ANDROID_SDK_ROOT`), Go and Node 22. The APK is signed with the family's release key when `FORMAI_ANDROID_KEYSTORE`, `FORMAI_ANDROID_KEYSTORE_PASSWORD`, `FORMAI_ANDROID_KEY_ALIAS` and `FORMAI_ANDROID_KEY_PASSWORD` are set (FormPDF's `FORMPDF_ANDROID_*` names still work), with the debug key otherwise.

## How it runs

- `Engine.kt` unwraps the key store's data key with the Android Keystore (`SecretKey.kt`), starts `libformnet_server.so serve` from the app's native library folder in desktop mode, writes the data key on its standard input, and reads the window key and the address from its output. The server stops when the app's process ends.
- `MainActivity.kt` shows the server's window in a WebView, with the session token and window key put into the page's session storage at document start for that origin only, and `window.__FORM_PLATFORM__` (desktop, tablet or phone).
- Saves go through Android's save sheet; `.har` and `.formnet` files shared to FormNET open in it (`content:` only, 20 files and 100 MB at a time).
- `EngineProvider.kt` answers `content://ai.nodemode.formnet.engine/engine` for apps signed with the same key while the server runs. `Termux.kt` starts Claude Code, Codex, OpenCode or Grok Build in Termux.

## What is not available on Android

The machine view (Android has not let apps read the connection table since Android 10), the system proxy switch (set the Wi-Fi network's proxy yourself), terminals inside the app, and anything that needs root, such as packet capture. The app says so where each would be.
