# android HASHOUT_LOG

Living log for FormNET's Android shell, from v0.13.0. The Kotlin carries no comments; the reasons live here, anchored by file and symbol.

## Org navi map

```
settings.gradle.kts, build.gradle.kts   one app module; AGP 8.13.2, Kotlin 2.2.21, no Chaquopy (group C)
app/build.gradle.kts                    version from the Makefile or -PformnetVersion, arm64-v8a, signing, staged jniLibs and assets
app/src/main/AndroidManifest.xml        one activity, View, Send and Send multiple filters for HAR and .formnet, EngineProvider
app/src/main/java/ai/nodemode/formnet/  FormnetApp, Engine, MainActivity, Files, SecretKey, Termux, EngineProvider (the last three shared)
app/src/main/res/values-*/              the shell's six sentences in every language the window has
staged/                                 written by setup/build_android, never committed
```

## 1. The server is a program, not a library · v0.13.0 (Engine.launch)

kind: feat · logged: v0.13.0 · 2026-12-15

FormNET is a Go server (group C). Android runs no program from writable storage for apps targeting API 29 and newer, so the server ships as `libformnet_server.so` in `jniLibs` with `extractNativeLibs="true"` and `useLegacyPackaging = true`, and starts from `nativeLibraryDir`. It runs in desktop mode, which prints the window key and the ready address and stops when its standard input closes; `Engine` holds the pipe, so the server ends with the app's process. It asks for the usual 127.0.0.1:8760 and :8761 so the proxy address is the one the docs give; the server moves to free ports when they are taken and the window shows the real one. The shell is form.md 0.68.0's with FormNET's names; form.md's own at-rest key (`DataKey.kt`) is not used, because FormNET's keys go through the family's shared `SecretKey.kt`.

## 2. The key store's data key · v0.13.0 (Engine.launch, FormSecretKey)

kind: security · logged: v0.13.0 · 2026-12-15

`SecretKey.kt` is the sprint's shared file, unchanged but for the package line, alias `formnet-secrets`. `FormSecretKey.load` either unwraps the existing data key or, only when neither the Keystore key nor the wrapped blob exists, makes both; any other state throws `SecretKeyError`, whose message `MainActivity` shows as is (`StartError.plain`), and the engine does not start. The 32 bytes are written as hex with a newline to the server's standard input under `FORMNET_KEY_PIPE=1`, then both arrays are zeroed: the key is in no file, no environment and no log. The session token goes in `FORMNET_TOKEN`, as the desktop app passes it; it is the page's bearer for this run, not a secret of the person's.

## 3. Files in and out · v0.13.0 (MainActivity.take, Files)

kind: feat · logged: v0.13.0 · 2026-12-15

Only `content:` addresses are taken from View, Send and Send multiple (the filters name the `content` scheme, and `take` drops anything else), at most 20 files and 100 MB per hand-over, 50 MB each, delivered one at a time to `window.__formnetQ` with an end marker. Downloads (HAR, sessions, the root certificate, cURL scripts) reach `setDownloadListener` because the server answers them as attachments; the shell asks where to save with `ACTION_CREATE_DOCUMENT` and copies the response there. Download links carry the run's token as a query parameter (the server's rule for downloads), so `Files.download` needs no cookie and never follows a redirect.

## 4. Engine discovery and Termux · v0.13.0 (EngineProvider, Termux)

kind: feat · logged: v0.13.0 · 2026-12-15

Both are the shared files per `CHANGES.md`: no permission element, the provider exported with `${applicationId}.engine`, answering only same-signer callers. `Engine` publishes the address and window key after the server is up and alive, with an empty MCP path (FormNET's MCP server is `formnet mcp` on stdio, not a route on the engine), and calls `EngineProvider.clear()` on a failed start, on exit, and when the started process is not the live one. The bridge (`FormnetAndroid`) answers only the server's own page (`onOurs`).

## 5. Strings · v0.13.0 (res/values-*)

kind: i18n · logged: v0.13.0 · 2026-12-15

The shell's six sentences (start failed, stopped, old WebView, file not read, some files opened, not saved) are in every language the window has, with Android's qualifiers (`values-in` for Indonesian, `values-b+sr+Latn` for Serbian in Latin script); Mexican Spanish and Canadian French fall back to Spanish and French. `SecretKeyError`'s sentences come from the shared file and stay English, as every app's do.
