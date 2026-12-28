# Development Workflow

How changes to FormNET are made, checked and merged. The branch model and tags are in `.docs/BRANCHING.md`; releases are on [[Releasing]].

## Conventions

- **Read first.** `CLAUDE.md` (or `AGENTS.md` for other agents), then the HASHOUT log of the area you touch: `internal/HASHOUT_LOG.md`, `web/HASHOUT_LOG.md`, `src-tauri/HASHOUT_LOG.md`, `android/HASHOUT_LOG.md`. `BUILD_NOTES.md` holds build state that outlives one change.
- **No comments in code.** Short doc comments at most; the reasons go in the area's HASHOUT log, with the version and a date in US Eastern time.
- **Surgical edits.** Hand-made, one region at a time; no codemods or scripted rewriting.
- **The rules in `CLAUDE.md`** bind every change: loopback only (with the one owner-approved exception), the session token on every recording route, only the window answers, no proxying to FormNET's own addresses, HTTPS opened only when trusted, the root key never served, flows as values, labels as reading aids, zero DOM flash, tokens and icons from their files, `formnet.` storage keys.
- **Shared copies.** Never edit `web/src/dock/` (the family dock module) or the Android shared files (`SecretKey.kt`, `Termux.kt`, `EngineProvider.kt`) beyond the package line.
- **Names.** The app is FormNET wherever a person reads it; the binary, module path, bundle id, data folder, variables and storage prefix stay lower case (`formnet`).
- **Versions with dots.** `v0.13.0` in tags and prose.
- **Commits.** Conventional Commits, no `Co-Authored-By:` or other attribution trailer (`.claude/settings.json` turns Claude Code's off), no emoji. Author and committer are `nodemode-ai <mackin@nodemode.ai>` for nodemode-ai's own work; a contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email, and nobody else's commits are re-authored, re-signed, squashed or rebased. The last commit of a release is `chore(release): X.Y.Z`.
- **No emoji anywhere; no em dash in markdown.** CI greps for the em dash.
- **Tests.** Go tests sit beside the code in `_test.go` files, use temporary folders and loopback only, and never start a real agent program (`agentlookup.Guard`, stand-ins under `FORMNET_AGENT_STAND_INS`, a made-up `HOME`, a stand-in `SHELL`). New tests only when the owner asks; a behaviour change updates the tests it breaks in the same pull request.
- **Licences.** Every shipped dependency is in `NOTICES.md` and `THIRD-PARTY-NOTICES.txt`; `tools/notices.py --check` fails otherwise. FormNET is Apache-2.0.

## What CI checks

`.github/workflows/ci.yml` runs on pushes to main and `compile_v*`, and on every pull request.

| Job | What it runs |
| --- | --- |
| `build` (Ubuntu 24.04) | `npm ci`, `npm audit`, the em dash check, `make check` (gofmt, `go vet`, `formnet agents check`, the TypeScript check), `make build VERSION=v0.0.0-ci`, a cross-compile for linux/arm64, darwin/arm64, darwin/amd64 and windows/amd64, and a smoke: the binary with a fixed token, the health route, a 401 without the token, a request through the proxy that must appear in the flows, a 403 for the proxy reaching FormNET's own API, `formnet url` and `formnet ca` |
| `test` (Ubuntu, macOS, Windows) | `go test -count=1 ./...`; on Ubuntu also `python3 tools/notices.py --check` |
| `window` (Ubuntu) | Builds the window and the server, runs `python -m pytest tools` (the notices check's tests) and the Playwright window smoke in `web/tests/window` |

`.github/workflows/wiki.yml` publishes `.docs/wiki` to the GitHub wiki after a merge to main.

## Local checks before a pull request

```sh
make check
make test
make build
python3 tools/notices.py --check
go run ./cmd/formnet agents check
```

After changing a skill or an MCP tool, run `go run ./cmd/formnet agents sync` and commit what it writes. After changing a shipped dependency, regenerate the notices with `tools/notices.py` (and `tools/collect_licenses.py` for Rust crates).

## Pull requests

Branch from main (`feat/[topic]`, `fix/[topic]`, `docs/[topic]`, `chore/[topic]`), keep it short-lived, and open a pull request into main. Keep changes to source here; packaging and releases belong to formcompiler. The owner merges with a **merge commit** through `fpush`, never squashed, so each commit and its signature stay. Code owners are in `.github/CODEOWNERS`.

## Related

[[Releasing]] · [[Troubleshooting]] · [[Agents-and-MCP]]
