# Working on Quiet Move

Instructions for every coding agent. Claude Code loads this file through `CLAUDE.md`.

## Start of a session

1. Read `handoff/CURRENT.md` if it exists. It is private, untracked and written by the previous agent.
2. Run `git status`, `git log -5 --oneline` and `git diff --stat`. If they contradict the handoff, trust the repository and tell the user.
3. Run the checks below before editing, so an inherited failure is not mistaken for your own.
4. For iPhone work follow [docs/iphone.md](docs/iphone.md) in order. It is the only milestone tracker. If a milestone is blocked, continue with independent shared work.

## End of a session

1. Run the checks. Record failures honestly.
2. Tick a milestone box only when it was verified. Say how in that section.
3. Replace `handoff/CURRENT.md` using its existing headings. Keep it under a page. Put lasting facts in `docs/`, not there.
4. When the user asks to wrap up or switch agents, commit the finished work to the current work branch, never to main. Leave out unrelated or private files. Name unfinished work in the handoff.
5. Push, merge or open a pull request only when the user asks for that specifically.

Only one agent edits this working tree at a time. Agents working in parallel need separate branches and git worktrees, and separate milestones.

## Checks

```sh
gofmt -l analysis cmd internal mobile replay scripts solver *.go
go vet -tags purego ./...
CGO_ENABLED=0 go test -tags purego ./...
GOOS=ios GOARCH=arm64 CGO_ENABLED=0 go build ./analysis ./replay ./mobile
```

For changes to `mobile/` or `ios/`, also run `bash scripts/mobile.sh host` on Linux, WSL or macOS. Pushing `iphone-foundation` runs the [iPhone build](.github/workflows/ios.yml) on GitHub. Its annotations show failures and simulator results without signing in.

Set `STOCKFISH_TEST` and `QUIETMOVE_BROWSER` to absolute executable paths to include the engine and browser tests. Without them those tests are skipped, so do not report them as passing.

## Rules

- Keep the desktop app working at every step. Stockfish stays the desktop default.
- `analysis`, `solver` and `replay` must keep compiling for iOS. Grading code must not assume a subprocess or a filesystem.
- Reviews use fixed node budgets and one thread, so that they repeat exactly. Do not go back to timed searches for grades or reasons.
- Bump `gradingVersion` in `analysis/advanced.go` when grading rules change. Never reuse cached searches across engines, models or settings.
- The iPhone app has no server, account, tracking or listening socket. It goes online only for a game import that the user starts, as described in [docs/iphone.md](docs/iphone.md#importing-games-from-an-account). Everything else works offline.
- Do not link Stockfish (GPLv3) into the iPhone app. Record licenses in `THIRD_PARTY.md`.
- A Windows result never proves iPhone behavior. State what was measured and where.
- Pushing a change to `scripts/version.txt` on main publishes a release. Do that only on explicit request.
- `cache/`, `dist/`, `engines/`, `temp/` and `handoff/` are local and ignored by git.
