# Releasing

A FormNET release has two halves. This repository moves the version, writes the CHANGELOG and passes its checks. formcompiler, the family's build repository, builds, signs and drafts the release. Nothing in this repository publishes a release.

## The version

Versions are `X.Y.Z`, written `vX.Y.Z` in tags and prose. The first public version was v0.10.3. formcompiler reads the version from the `Makefile` (`VERSION := vX.Y.Z`).

## The version sites

The v0.13.0 release commit (`git show --stat e3ebb4f`) changed exactly these, and every release changes the same set in one `chore(release): X.Y.Z` commit:

1. `Makefile`: `VERSION := vX.Y.Z` (the site formcompiler reads)
2. `web/package.json`: `version`
3. `web/package-lock.json`: the top `version` and the root package's `version`
4. `src-tauri/Cargo.toml`: `version`
5. `src-tauri/Cargo.lock`: the `formnet` package entry
6. `src-tauri/tauri.conf.json`: `version`
7. `README.md`: the status badge `Live - vX.Y.Z` (alt text and address)
8. `CHANGELOG.md`: the version's section at the top, with its date in US Eastern time

`./build_app` refuses to build when the `Makefile` and `web/package.json` disagree. Also update the Current version line in `.docs/wiki/Home.md` in the same pull request (it is not in the v0.13.0 commit, which predates this wiki).

## The checks before the release commit

`make check`, `make test`, `make build`, `python3 tools/notices.py --check` and, in `src-tauri/`, `cargo check --locked`. CI (`ci.yml`) runs the same on the pull request and on the `compile_v*` branch, and formcompiler builds only a commit whose `ci.yml` passed.

## The build, in formcompiler

After the pull request merges with a merge commit (the owner's `fpush`), the maintainer runs `formai-build` in formcompiler. It offers each registered app at the version it finds on main; after confirmation it makes the `compile_vX.Y.Z` branch at main's commit and starts the release. An assistant never creates, moves or pushes a `compile_v` branch and never starts formcompiler's release workflow.

formcompiler's registry entry for FormNET (apps/formNET.json in formcompiler):

- **Desktop:** macOS on Apple silicon and Intel, Linux x64 and arm64, Windows x64; `cd web && npm ci`, then `./build_app --yes` on macOS and Linux and `build_app.bat` on Windows. Signing keys live in formcompiler.
- **`server` extra:** `make check` and `make release` on Ubuntu 24.04; attaches `release/*` (every `formnet` binary, the licences archive and `SHA256SUMS`).
- **`android` extra, experimental:** `setup/build_android "$FORMCOMPILER_VERSION"` with Java 17; attaches the APK ([[Android]]). A failed experimental extra does not block the release.
- The result is a draft release `formNET-vX.Y.Z` on formcompiler, which a maintainer publishes. FormPortal and formai.tools pick it up from there.

To try a desktop build on your own computer, run `./build_app` (or `build_app.bat`). That is a local build, not a release.

## Rules that stay

- A published release is never replaced; a fix is a new version.
- Every shipped dependency has its notice. FormNET is Apache-2.0.
- FormNET has no updater; updates reach people through FormPortal.

## Related

[[Development-Workflow]] · [[Getting-Started]] · [[Android]]
