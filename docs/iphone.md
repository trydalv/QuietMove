# Quiet Move for iPhone

Start with iPhone in portrait, provisionally targeting iOS 18. Keep SwiftUI responsible for touch, display, storage and system sharing. Share the chess logic with desktop where measurements support it. Keep the desktop app usable at each step. A Windows benchmark can qualify an engine for a phone experiment. Only a physical iPhone can qualify it for release.

## Product constraints

- The first launch after installation and every core workflow must work in airplane mode. Bundle the engine, model, book, art and fonts. No login, service backend, embedded browser, listening socket, broadcast, tracking or advertising. The only network use is an [import that the user starts](#importing-games-from-an-account).
- Restrict imports to explicit paste, user-selected files and the user’s own request for public games. Treat downloads, PGN, FEN, comments, filenames and backups as untrusted. Bound input, nesting, moves, decompression, work and memory. Fail without replacing the open game.
- Keep games and study data in protected local storage. Separate saved work from disposable caches. Explain device backups, deliberate exports and deletion. Never promise absolute security or that OS services cannot transfer data.
- Measure the smallest supported device and a recent device. Starting targets are a cold launch under 2 s, cached review under 300 ms, cancellation under 500 ms, smooth 60 fps navigation, under 250 MiB peak memory during analysis or export and an App Store download under 120 MB. Record measurements and revisit limits before committing to a support floor.

## Importing games from an account

Decided by the user on 2026-12-27. Many games are needed to show which mistakes someone repeats, so the app may fetch public games from Chess.com or Lichess. Not built yet. The desktop already does this in [profile.go](../cmd/quietmove/profile.go), one month or 20 games at a time.

- Start only when the user asks. Never in the background, on launch or on a schedule.
- Before the first request, say which site is contacted, that the username is sent, that the site sees the phone’s internet address, what is stored on the phone and the estimated size. Ask for no password.
- Let the user choose how many games. Use Wi-Fi only unless they allow mobile data for that import.
- Without a connection say so and keep everything else working. An interrupted import keeps the finished games and continues later without fetching them again.
- Show how much was downloaded. Offer to delete imported games and their reviews.
- Respect rate limits, contact only the chosen site over HTTPS and apply the same limits to downloads as to pasted games.
- The desktop can review several imported games in one go. Its queue lives in the page, so the iPhone needs its own.
- Importing does not start a review. Reviewing many games costs far more battery than fetching them, so ask separately and show the expected time.

The size of a typical import has not been measured. Measure it before writing the notice.

## Work in order

### IP-01 · Compare desktop engines — complete

Evidence and rerun instructions are in the [engine comparison](engine-benchmark.md).

- [x] Compare Caissa with Stockfish 18 using the same games and requested settings. Check move choices, scores, mating lines, practice flags and advanced grades. Record overhead, wall time and memory separately.
- [x] Investigate missing output and consequential disagreements. Add regression tests for protocol differences. Document the corpus, engine checksums, rerun procedure, limits and recommendation.

**Exit** — Decide whether to prototype the candidate. Keep Stockfish as the desktop default. Agreement measures compatibility, not chess strength or ground truth.

### IP-02 · Separate search from grading — complete

The shared [engine contract](../analysis/backend.go) accepts a review session and a variation search. The [desktop adapter](../analysis/uci.go) remains the only production implementation. An empty cache directory gives the host responsibility for storage. Engine fingerprints cover the entire executable for these builds, including the bundled neural network. A future adapter with a separate model must include that model in its fingerprint.

- [x] Separate engine sessions from chess rules, scoring, progress and grading. Support history, cancellation, a completed score with a legal line, two-line comparisons and three-line exploration.
- [x] Track engine, build, evaluation network, search settings and grading version. Keep incompatible caches separate. Remove fixed engine names from explanations. Decline unsupported features clearly.
- [x] Use fake sessions for deterministic tests. Replay both engines against IP-01 and validate mate signs, side to move, forced replies, promotion, repetition and interrupted searches.

**Exit** — The same reviewer accepts a desktop UCI session and an in-process test implementation without filesystem or subprocess assumptions in the grading code.

### IP-03 · Prove feasibility on iPhone — in progress

The [prototype](../ios/README.md) builds on a GitHub macOS runner and installs from Windows with a free Apple Account. Its checks passed in the simulator and on a phone.

Measured on 2026-12-27 on one iPhone 17 Pro Max (`iPhone18,2`) with iOS 26.6.2, Low Power Mode off, Caissa 2.0 NEON, one thread and 32 MiB hash. The sample game has 34 positions.

| Check | Result | Target |
| --- | --- | --- |
| Launch to first screen | 0.24 s | under 2 s |
| Review at 150 ms per position | 10.5 s, median depth 15 | |
| Review at 50,000 nodes per position | 2.3 and 2.7 s, median depth 12 | |
| Same first choice, fixed-node run repeated | 34/34 | |
| Same first choice, timed and fixed-node | 24/34 | |
| Slowest of 5 cancellations | under 1 ms | under 500 ms |
| Peak memory, short checks | 140 MB | under 250 MB |
| 56 reviews over 10 minutes | peak memory rose from 142 to 151 MB, heat went from nominal to fair in round 30, battery 95% to 90% | |
| Download, unsigned package | 44 MB | under 120 MB |

These measurements predate the current default of 25,000 nodes with a closer look at suspicious moves, described under [search rounds](development.md#search-rounds). It is expected to take well under the timed 10.5 s, but has not run on a phone.

Timed reviews take the same time on any phone, so their steady duration does not rule out throttling. The search depth also stayed at 15 to 16. Launch was measured once per run and may not have been cold. This is a recent high-end phone and says nothing about the smallest supported device. App switching and an older phone are still untested.

In airplane mode the same checks passed on the same phone, and a finished review reopened from the cache. A second 10-minute run started warm, at fair heat. It completed 57 reviews, reached **serious** heat in round 48 and used 90% to 85% battery. Median depth stayed at 15 to 16. Reducing work under thermal pressure, planned in IP-04, is therefore required before release.

To check the memory rise, the same engine and Go code ran 121 short reviews on Linux x86-64. Process memory grew until about round 60, then stayed at 79 MB through round 120, and the live Go heap stayed under 0.4 MB. That points away from the shared code. On the phone, peak memory rose again in the second run, from 143 to 159 MB, without clearly levelling off. The cause is unknown. Profile the app with Instruments on a Mac.

Preflight passed on Windows with Go 1.27.5 using `GOOS=ios GOARCH=arm64 CGO_ENABLED=0 go build ./analysis ./replay`. This compiles library packages only. It does not link Swift, embed a native chess engine, sign an app or run on hardware.

- [ ] On macOS with Xcode, build a small SwiftUI target and a minimal Go library for simulator and device. Validate a PGN, display a board and pass a result through the bridge.
- [ ] Audit the exact embedded engine, model, transitive dependencies and notices against Quiet Move's retained rights and App Store terms before distribution. Use a pinned local model with no runtime fetch.
- [ ] Build a native ARM64 engine and run one position, a complete game and cancellation on hardware. Check memory, energy, temperature, cold launch, size and app switching. Compare timed and fixed-node searches.

**Exit** — Record an explicit go/no-go on engine, bindings and device floor. If blocked, preserve imported desktop review playback and continue independent shared work. Never replace local analysis with a server.

### IP-04 · Resume interrupted reviews — in progress

The shared [checkpoint](../analysis/checkpoint.go) stores each finished position. Tests interrupt every search in both passes and compare the resumed report with an uninterrupted deterministic run. Interrupted and resumed reviews were also checked on Windows with Stockfish 18 and Caissa 2.0. A real engine restarts with an empty hash table, so its later scores can differ slightly from an uninterrupted run. An analyzer without a cache directory cannot resume.

- [x] Save complete position results atomically, including pass, history, engine identity and settings. Resume only matching searches.
- [ ] Preserve draft, selected move and finished work after interruption.
- [ ] Cancel obsolete searches, ignore stale results and retain the last evaluation during navigation. Reduce work under Low Power Mode and thermal pressure. Stop on suspension and memory pressure.

The prototype rests between positions: 150 ms in Low Power Mode, 300 ms at serious heat and 1 s at critical heat. Searches keep their full budget, so grades and saved reviews are unaffected. Go tests cover the pause and cancelling during it. Its effect on a hot phone has not been measured.

**Exit** — Interrupt both passes, restart, finish and compare against an uninterrupted deterministic run. No stale scores, busy idle engine or partial report marked complete.

### IP-11 · Estimate performance rating — after IP-04

Show roughly what rating each player performed at in one game. This is shared work for desktop and iPhone. It takes the next free number so existing references stay valid.

- [ ] Choose calibration games with known ratings, time controls and a license that permits this use. Keep a separate set of games for validation. Collection and fitting are developer tools, never part of the app.
- [ ] Fit a small deterministic model from raw engine evaluations, such as expected points lost, position difficulty and time control. Do not use labels adjusted for a player's rating, which would be circular. Calibrate each engine and search setting separately, or decline to estimate.
- [ ] Return a range, a confidence level and a reason when evidence is too thin, such as few decisions outside the opening book, mostly forced moves or a custom starting position. Version the model and store it with the estimate.
- [ ] Show the range per player in the game summary. Label it an estimate from one game, distinct from an official, Chess.com or Lichess rating. Never overwrite the PGN rating.

**Exit** — On the validation games, report the typical error by rating band and time control, how often the true rating falls inside the range, and whether the estimate beats always guessing the average. Do not ship it if it fails that comparison.

### IP-05 · Portable libraries

- [ ] Specify a versioned file format with original PGNs, multiple attributed reports per game, notes, saved lines, bookmarks and practice schedules. Import desktop v1 JSON and preserve readable annotated PGNs.
- [ ] Preview merges, deduplicate safely and roll back failed imports. Keep settings optional. Provide export, restore, storage usage and deletion controls.

**Exit** — Round-trip a complete library without losing study material. A phone can display a saved desktop review even if its original engine is unavailable.

### IP-06 · Bound GIF memory

- [ ] Encode frames incrementally into a temporary file. Check dimensions and work before starting. Release intermediate images and clean up on cancellation or disk errors.
- [ ] Retain timing, selected ranges, player strips, flip, smooth moves, overlays, naming and preview. Compare short and long clips, decoded frames, delays and peak memory.

**Exit** — Desktop exports remain visually consistent and peak frame memory stops growing proportionally to the game length. Verify device limits again in IP-08.

### IP-07 · Native board and library

- [ ] Build Review, Library and Practice navigation with the existing dark green identity. Offer Paste PGN, Files, a sample game and resume. Allow immediate replay without engine startup.
The review screen follows a layout the user chose on 2026-12-27: a recap with accuracy, graph and badge counts, then a full-width board with a ribbon of badged moves. For a costly move it offers **Played** and **Engine**. Selecting one puts its line on the board, step by step. Explanations are shared with the desktop. See [reasons for costly moves](development.md#reasons-for-costly-moves). The box shows one short sentence, and a tap adds the tactic, scores and lines. A pull-up list of all moves was set aside. The user installed the first version of this screen and liked it, but asked for less wordy explanations. No screenshots have been reviewed, and the shorter text has not been built for a phone yet.

- [ ] Implement the fixed board, player strips, sticky annotations, accessible move history, flip, tap and drag, promotions, angular knight arrows and reduced motion. Support VoiceOver, large text and a small phone.
- [ ] Store protected local games, favorites, notes and state. Add search and import/export using IP-05.

**Exit** — Import, browse, save, close and resume offline using touch or assistive technology without running a search.

### IP-08 · Review, training and sharing

- [ ] Integrate progress, pause, grades, graph, summary, critical moments, comparisons, local openings, explorations and deeper searches. Require stronger evidence for exceptional grades.
- [ ] Port both interactive practice choices, solution rewind, alternatives, hints, due positions and saved lines. Show the board from the side of the imported player, as on desktop (`side` in [library.js](../cmd/quietmove/ui/library.js)). Explain tactics only when supported by verified continuations.
- [ ] Show repeated mistakes from saved reviews. The counting is shared and works on desktop (`HabitsOf` in [habits.go](../analysis/habits.go)). It needs the saved library from IP-07.
- [ ] Preview and share a game or critical clip with a hide-names option covering images and filenames. Add explicit share-in for PGN text/files only after reviewing that extra entry point.

**Exit** — Complete a review, practice an error and share a clip in airplane mode. Verify cancellation, low storage, interruptions and simultaneous UI activity on hardware.

### IP-09 · Privacy and release verification

- [ ] Fuzz parsers, test corrupted backups, audit dependency licenses, permissions, lock-screen snapshots, log redaction and temporary data. Verify no listeners, no connections except to the chosen site during an import, and full operation offline.
- [ ] Record device/OS matrix, startup, frame rate, cache, memory, low power and repeated-game energy results. Confirm desktop regression suite and library compatibility.
- [ ] Prepare privacy policy, manifest, App Store disclosures, accessibility review, screenshots and support information. Distinguish Apple diagnostics and user-directed exports from app data collection.

**Exit** — Review the release checklist with evidence and any unresolved risks before TestFlight.

### IP-10 · TestFlight and distribution

- [ ] Provision signing, distribute a small internal beta, then test externally. Verify updates preserve user data. Retest the oldest supported device, resolve blockers and prepare App Store submission.

**Exit** — Ship only after the on-device and privacy requirements pass. Track iPhone releases independently from desktop.

## Later improvements

Consider position editing, game-phase accuracy, collections and MP4 after the core workflow is stable. iPad, Android and online services are outside this plan.
