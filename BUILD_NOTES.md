# BUILD_NOTES · FormNET

Build state and decisions that outlive one change. Rationale for code lives in the HASHOUT logs (`internal/`, `web/`, `src-tauri/`, `android/`).

## v0.14.2 · Reliability fixes (2026-12-25)

- FormNET keeps a file it cannot use under another name (`.old`, `.unreadable`) and never writes over it. New files in the data folder should follow that.
- FormNET never replaces a working or expired root by itself; it says when one ends and how to get a new one.
- A response body is held for a rule or a breakpoint for at most 5 seconds and 8 MiB (`holdWait` and `editLimit` in `internal/proxy/rules_hook.go`).
- The macOS half of `internal/sysproxy` was checked on Linux against a stand-in for `networksetup`, the Windows half only with `GOOS=windows go vet`.

## v0.13.0 · Android suite sprint (2026-12-15)

| Contract | Where |
| --- | --- |
| C1 FormPortal folders | Not applicable: FormNET reads no FormPortal record, checks no install and starts no other Form app |
| C2 providers and assistant | `internal/providers`, `web/src/api-providers.ts`, `web/src/ui/panels/providers.ts` (Preferences, Assistant), the dock's Assistant tab |
| C3 agent dock | `internal/agentlookup` (seven programs), `internal/terminal/programs.go`, the shared dock module 2.4.0, `web/src/ui/dock-adapter.ts`, `web/src/ui/dock-tabs.ts` |
| C4 menus and titlebar | `src-tauri/src/titlebar.rs`, `web/public/theme-boot.js`, `web/src/ui/caption-buttons.ts`, `native-menu.ts` (macOS always) |
| C5 Android shell, key storage | `android/`, `setup/build_android`, `internal/formsecrets`, `cmd/formnet/keys.go`, `internal/machine/take_android.go`, `web/src/android.ts` |
| C8 FormSlot | Not bundled (orchestrator: no) |
| C9 engine discovery | `android/.../EngineProvider.kt` (shared file) |
| C10 skills | `.claude/skills/formnet-inspector` with android, providers and menus sub-skills, mirrored by `formnet agents sync` |

- Android group C: the Go server cross-compiled for android/arm64 with cgo against NDK 28.2.13676358 at API 34, so DNS goes through Android's resolver; `minSdk 34`, `targetSdk 35`, `compileSdk 35`, `arm64-v8a`, applicationId `ai.nodemode.formnet`. `CGO_ENABLED=0` also builds for android/arm64.
- Keys: `internal/formsecrets` follows `form_secrets.py` line by line; new Go dependency `github.com/zalando/go-keyring` (MIT) with `godbus/dbus/v5` (BSD-2-Clause) and `danieljoos/wincred` (MIT), listed in `NOTICES.md` and `THIRD-PARTY-NOTICES.txt`.
- No formai-binaries program is carried, so `FORMAI_ANDROID_ALLOW_MISSING_BINARIES` changes nothing for FormNET.
- Not available on Android, and said so in the app: the machine view, the system proxy switch, terminals in the app, anything needing root.
- The Kotlin compiles with `./gradlew :app:compileReleaseKotlin`; the APK itself is built by formcompiler.
