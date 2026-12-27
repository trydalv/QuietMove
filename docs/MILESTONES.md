# Quiet Move milestones

The milestones below track implementation and verification. See [GitHub Releases](https://github.com/trydalv/QuietMove/releases) for published builds.

## Active plan — iPhone

Follow the [iPhone milestones](iphone.md) in order. The first decision is whether an embedded engine can support reliable offline reviews while preserving Quiet Move's licensing and battery goals. The desktop release history follows.

## Beta 4 — trustworthy analysis and review

- [x] QM-001 Keep the last complete Stockfish score and its own principal variation together. Reject bounds and invalidate stale disk reports.
- [x] QM-002 Cancel obsolete live searches even in manual mode. A correction with the same move count must never receive the old score.
- [x] QM-003 Guard unsaved PGNs across library, profile, finished broadcast and sample loads, including while the editor is hidden.
- [x] QM-004 Credit each exercise once. A failed continuation must leave solved or revealed results intact.
- [x] QM-005 Reject malformed dotted moves without losing valid compact move numbers.
- [x] QM-027 Add browser regression checks for corrected broadcasts, replacing drafts and retrying exercises.

### Verify Beta 4

Set `STOCKFISH_TEST` to the absolute path of a Stockfish executable and `QUIETMOVE_BROWSER` to a Chromium-based browser executable. Run `go test -mod=readonly -count=1 ./...` and `go vet -mod=readonly ./...`. Omitting either environment variable skips its integration checks. The browser test uses a temporary profile and simulated delayed responses. It does not require a live tournament.

The new cache key causes a one-time reanalysis on demand. Existing library snapshots stay readable with their original grades. Run Analyze game again to refresh an older review.

## Beta 5 — startup and responsiveness

- [x] QM-006, 016, 025 Serve the editor and plain GIF export during engine setup. Show install progress, cancel, repair, version, paths and UCI capability checks in diagnostics. Test offline launch.
- [x] QM-007, 008 Identify running versions through a status endpoint. Preserve the library origin on restart and explain port conflicts before switching.
- [x] QM-009, 010 Prioritize interactive requests over live backfill. Separate rendering capacity. Benchmark a cancellable reusable engine with crash recovery against cold starts.
- [x] QM-011 Preflight GIF memory before analysis, support progress and cancellation, and measure peak memory on 100-frame exports at each size.

Windows x64 local measurements with Stockfish 18 and a 400 ms search were 738 ms cold and 405 ms warm. The variation worker expires after 20 seconds idle. Live backfill uses one separate thread. Run `go test ./replay -run '^$' -bench BenchmarkExportHeap -benchtime=1x` to sample extra Go heap during 100-frame exports. Local results for 400, 640, 800 and 1024 px were 27, 57, 85 and 133 MiB. GIF encoding streams to the browser, though frames still occupy memory until encoding completes.

## Beta 6 — broadcast reliability

- [x] QM-012, 013 Suspend discovery timers while watching. Detect a stalled stream after headers, reconnect or poll, and test quiet games with healthy heartbeats.
- [x] QM-014 Map partial clocks by main-line ply and ignore variations.
- [x] QM-018, 019 Evict live scores incrementally and batch graph updates per animation frame. Measure redraws on a long backfill.
- [x] Explore a frozen position while the feed advances, then return to the latest move.

Browser fixtures verify that a frozen tournament position survives an incoming move, Return to latest catches up without editing the draft, and 100 rapid score updates request one graph redraw. A 90-second timeout on transport inactivity switches to polling. Heartbeats reset that timeout.

## Beta 7 — library and cache

- [x] QM-017, 020 Bound disk cache size and expose cleanup separately from library deletion. Return usable reports after cache write failures.
- [x] QM-022 Deduplicate reformatted games without merging different initial positions or grading settings. Test migration with existing IndexedDB records.
- [x] Export and restore versioned library backups across ports and devices. Validate before replacing data.

Library backups use versioned JSON and merge without overwriting existing reviews. The browser test covers duplicate imports, equivalent PGNs, distinct grading modes and a malformed board. Existing IndexedDB keys remain readable. The disk cache removes oldest report files first and ignores unrelated files.

## Beta 8 — training

- [x] QM-015, 021 Align automatic draws in review and exploration. Explain grading in Stockfish units with SAN replies.
- [x] Add critical-moment navigation, deeper searches per position and spaced repetition across saved games. Keep original grades reproducible.

Try Library → Practice due positions. Progress stays in local browser storage. Critical move navigation uses review labels. Deeper analysis searches for two seconds and leaves recorded grades intact.

## Beta 9 — variations and sharing

- [x] QM-023 Include legal en passant rights in opening keys and regenerate the book with matching lookup rules.
- [x] Save notes and variations, round-trip annotated PGNs and add GIF range, orientation, piece themes and smooth movement.

Regenerate opening assets with `go generate ./cmd/web`. Browser coverage exports a saved variation and a note with punctuation, clears isolated test storage, reimports the PGN and compares both. GIF coverage includes a flipped 3-position clip with castling, movement and preserved timing.

## 1.0 — platform and accessibility

- [x] QM-024 Support keyboard square selection, focus restoration and reduced motion.
- [x] QM-026 Centralize review, exploration, practice and broadcast transitions. Keep frontend assets embedded and test cancellation on mode changes.
- [x] QM-028 Require successful native checks for all six archives before publication. All six native jobs passed on [Beta 10](https://github.com/trydalv/QuietMove/actions/runs/51454843360). Stable builds repeat the checks on their own archives.

### Beta 10 verification

The native jobs in `.github/workflows/release.yml` extract the release archive on each matching [GitHub runner](https://docs.github.com/en/actions/reference/runners/github-hosted-runners). They run the browser and engine suites and use `TestPackagedStartup` to check notices, version, engine readiness and a decoded annotated GIF. Locally set `QUIETMOVE_BINARY` to the extracted executable and `QUIETMOVE_VERSION` to its tag alongside the Beta 4 test variables. Linux ARM64 uses the system Stockfish package.

The browser suite covers keyboard moves, focus restoration, promotion, a flipped board, delayed engine responses and reduced motion. Manual verification with assistive technologies and a fresh download on physical devices remains separate from CI.

### Distribution and signing

Version 1.0.0 ships with checksums and without publisher signatures or notarization. For a future signed release, use a protected release environment with a publisher identity. On macOS sign the binary with Developer ID and follow [Apple’s notarization process](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution). On Windows use [SignTool](https://learn.microsoft.com/en-us/windows/win32/seccrypto/signtool) to sign, timestamp and verify the executable. For Linux publish a detached signature of the checksum manifest and a separately verifiable public key. Package signed binaries before generating final checksums and running native tests. No signing credentials are required for beta tests.
