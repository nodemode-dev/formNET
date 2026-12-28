# Branching and releases

FormNET is maintained by the owner, the co-owner and agents working on their behalf. The model is light: one release branch, short work branches, everything through a pull request, and releases built by formcompiler.

## The branches

```
main ──●──────────●──────────●─────── always releasable; formcompiler builds releases from it
        \        / (merge commit)        \
         feat/[topic], fix/[topic],       compile_vX.Y.Z   made by formai-build only
         docs/[topic], chore/[topic]
```

| Branch | Role | Rules |
| --- | --- | --- |
| `main` | The release branch | The `ci` workflow must pass. No force-push. Releases are built from it |
| `feat/[topic]`, `fix/[topic]` | Features and fixes | Branch from `main`, pull request back to `main` |
| `docs/[topic]` | README, HASHOUT, BUILD_NOTES, this wiki | Branch from `main`, pull request back to `main` |
| `chore/[topic]` | Dependencies, tooling, releases | Branch from `main`, pull request back to `main` |
| compile_vX.Y.Z | The commit formcompiler builds | Created by the maintainer's `formai-build` only; never by hand or by an assistant |

## Workflow

1. `git switch main && git pull`, then `git switch -c fix/[topic]`.
2. Commit with Conventional Commits, for example `fix(proxy): ...`, `feat(android): ...`, `docs(wiki): ...`. nodemode-ai's own work has one author and committer, `nodemode-ai <mackin@nodemode.ai>`; a contributor, and any chat or agent working for one, commits under the contributor's own name and GitHub email, and nobody else's commits are re-authored, re-signed, squashed or rebased. No attribution trailer and no emoji.
3. A series that releases ends with `chore(release): X.Y.Z`, holding every version site ([[Releasing]] in the wiki).
4. Open a pull request into `main`. The owner merges it with a **merge commit** through `fpush`. Never squash and never rebase-merge.

## Versions and tags

Semver, written with dots: the `Makefile` holds `VERSION := v0.13.0`, tags read `v0.13.0`. Tags are `v` then three dot-separated integers, never underscores or hyphens, and live on `main` only. formcompiler's draft release names the app and the version (`formNET-v0.13.0`). A published release is never replaced.

## Wiki

The wiki is edited only in `.docs/wiki/`, never in the GitHub wiki UI; `.github/workflows/wiki.yml` publishes the folder when it changes on `main`. The GitHub wiki must have one page created by hand once before the first publish.

## GitHub settings

- Default branch: `main`.
- `main`: require a pull request and the `ci` checks, block force pushes and deletions. Code owners are in `.github/CODEOWNERS`.
