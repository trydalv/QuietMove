# Developing Quiet Move

| Directory | Purpose |
| --- | --- |
| [replay](../replay) | PGN validation, legal positions, artwork, GIFs and PNG summaries |
| [analysis](../analysis) | Stockfish sessions, grading, tactics and cache |
| [cmd/quietmove](../cmd/quietmove) | Wails desktop window, native dialogs, tray, and provider clients |
| [cmd/quietmove/ui](../cmd/quietmove/ui) | Embedded HTML, CSS, JavaScript and logo |
| [cmd/quietmove/book](../cmd/quietmove/book) | Opening book generator and generated indexes |
| [cmd/chessgif](../cmd/chessgif) | Command-line converter |
| [cmd/enginebench](../cmd/enginebench) | Offline engine comparison with bundled fixtures. See the [benchmark protocol and results](engine-benchmark.md). |
| [mobile](../mobile) and [ios](../ios) | iPhone prototype with an embedded engine. See the [install and build guide](../ios/README.md). |
| [internal/stockfish](../internal/stockfish) and [cmd/setup](../cmd/setup) | Verified Stockfish installation |
| [examples](../examples) | Opera Game PGN and a configuration template |
| [scripts](../scripts) | Release packaging, notices and version selection |

The module root keeps the original [Go API](../chessgif.go) and embeds the example PGN. Run commands from the repository root.

To build the six archives locally, run `go run scripts/release.go v1.2.0-beta.2`. Packages and SHA-256 checksums appear in `dist/v1.2.0-beta.2/`. Updating `scripts/version.txt` on main triggers the [release workflow](../.github/workflows/release.yml). A `-beta.N` suffix creates a prerelease. A plain `vMAJOR.MINOR.PATCH` tag publishes the latest stable release after the six platform checks pass.

## Desktop packaging

The [release workflow](../.github/workflows/release.yml) builds two per-user Windows installers with NSIS from the extracted ZIPs. On Linux with NSIS installed, reproduce the x64 setup from the repository root after building the matching archives.

```sh
version=$(cat scripts/version.txt)
base="dist/$version/QuietMove-Windows-Intel-AMD-x64"
unzip "$base-$version.zip" -d "$base"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H=windowsgui -s -w" -o "$base/Upgrade.exe" ./scripts/upgrade
makensis -NOCD -DSOURCE="$base" -DVERSION="$version" -DOUTPUT="$base-Setup-$version.exe" scripts/windows.nsi
```

For the universal DMG, copy both Mac archives into `downloads/` on macOS. Run `bash scripts/macos.sh` with Xcode command line tools installed. It combines the tested executables with lipo and applies an ad hoc signature. This provides no verified publisher identity or notarization.

Release builds use `CGO_ENABLED=0` with `-tags production,purego`. Set `export CGO_ENABLED=0` before testing on macOS or Linux. Use `go test -tags purego ./...` for tests without platform development headers. The packaged binary supports `-check` to exercise embedded assets and GIF rendering without opening a window. Add `-engine /path/to/stockfish` to verify analysis too.

Before promoting a beta, launch from Start or Applications, load a PGN, save a GIF and re-open a stored game. Launch a second time and verify the original window returns. Verify that Quit stops analysis and that the library survives a restart.

## Desktop architecture

The Wails window serves embedded assets and calls Go handlers in process. No TCP listener is started. The UI uses Wails streams for analysis, variations, live games and GIFs so intermediate updates and cancellation work across WebView implementations. The native save dialog chooses export paths. The app’s WebView profile stores games, notes and preferences separately from the engine cache.

Live analysis and GIF encoding have separate capacity. A review allows three minutes plus one second per position. A review runs in rounds that spend more on fewer positions, described under [search rounds](#search-rounds). Reports include engine metadata and positions in `cache/<hash>/analysis.json`. A request with `background` set reviews a game only while nobody else needs the engine. [turns.go](../cmd/quietmove/turns.go) ends it as soon as another request asks, and it answers `{"paused":true}`. The page’s [queue](../cmd/quietmove/ui/queue.js) then waits three seconds and tries again, and the checkpoint keeps the finished positions. Batch imports and updates of older reviews both use this queue. Changing GIF options reuses the same analysis. Oldest reports are evicted above 256 MiB. Each finished position also updates a `.partial.json` [checkpoint](../analysis/checkpoint.go) beside the report. An interrupted pass resumes only for the same engine, settings and positions, and the checkpoint is removed once the pass completes.

For the optional Stockfish integration test on Windows, set `$env:STOCKFISH_TEST=(Resolve-Path engines/stockfish-18.exe).Path` before running `go test -tags purego ./...`.

## Search rounds

`Analyze` in [advanced.go](../analysis/advanced.go) grades a game in five rounds. Balanced analysis uses one thread, 16 MiB hash and 25,000 nodes.

| Round | Positions | Budget |
| --- | --- | --- |
| First look | All | 25,000 nodes |
| `closer` | Around moves that seem to cost 3% or more, about a quarter | 100,000 nodes |
| `comparisons` | Where the second-best move could change the grade | 75,000 nodes, two candidate moves |
| `claims` | Counted reasons that name another move than the engine, about one a game | 25,000 nodes |
| `timing` | Costly moves that one free move could explain: they may have come too early, or a pawn ending may be a zugzwang. About one a game | 100,000 nodes |

Each search starts from a clean state, so its result depends only on the engine, the budget and the moves so far. A review therefore repeats exactly, also after an interruption, and results could be computed in advance. Use one thread, since several make a search vary again. Without `Nodes` a review is timed, skips the closer look and varies between runs. Exploring a position is always timed.

Measured on Windows on 2026-12-27 with 667 moves from nine games. The reference is Stockfish 18 at 600,000 nodes, itself not perfect.

| Stockfish 18 | Same mistakes | Only here | Only in the reference | Loss off by more than 10% |
| --- | --- | --- | --- | --- |
| Before, 200 ms on two threads | 60 | 11 | 11 | 14 |
| 25,000 nodes | 59 | 18 | 12 | 26 |
| 25,000 nodes and a closer look | 59 | 8 | 12 | 13 |

Three complete reviews took 18.8 s instead of 44.3 s, on one core instead of two.

## Reasons for costly moves

[solver](../solver) finds material by looking a few half-moves ahead and playing out all captures. It counts pieces and judges nothing else, so it is small, needs no engine and always gives the same answer. It looks four half-moves ahead, eight with one or two pieces left and sixteen with only pawns, or as far as 200,000 positions allow. The counts for one move share a table of positions already seen, which makes them several times faster. A pawn that reaches the seventh rank adds one more. A passed pawn counts as a queen once the enemy has only a king that cannot catch it, the rule of the square. If both sides have such a pawn, neither counts. [claim.go](../analysis/claim.go) turns its result into a reason. [narrate.go](../analysis/narrate.go) and `Cause.text` word it. Keep these apart, so that the same reason can be counted, translated or turned into a hint.

A move gets a counted reason when all of these hold:

- It is costly, and no forced mate explains it.
- It wins less or loses more material than the best line, and looking further does not change that.
- The engine agrees that the move behind it is within 5% of the best. If its own move wins as much, that one is used and needs no search. This rejects a pawn that can be taken but should not be.
- For more than a pawn, the score falls by at least one pawn.

Engine lines are shown but never prove a reason. Earlier rules that read material and chased pieces from them were removed. Their reasons matched a deeper search in 18 of 26 cases, and Caissa’s in 16 of 34. Two engines never agreed on a chased piece. Counted reasons were the same for Stockfish and Caissa on 25 of 26 moves that both found costly. Looking five half-moves ahead in full positions found no more reasons there.

Puzzles test the counting on its own, since each one starts with a known mistake and its punishment. The sample below was not used for tuning. It holds 7,499 [Lichess puzzles](https://database.lichess.org/#puzzles) (CC0) without a mate and ran without an engine.

| Puzzles | Reason found | Of those, right punishing move |
| --- | --- | --- |
| All | 64% | 94% |
| Promotion | 62% | 95% |
| Advanced pawn | 56% | 93% |
| Quiet move | 37% | 85% |

Puzzles always have a clear punishment, so ordinary games have a smaller share. Counting takes about 5 ms per costly move, 60 ms with one or two pieces left and 0.1 s with only pawns. The slowest puzzle took 0.25 s.

A `Cause` is saved as `cause` in each review. It holds a `kind`, and where known the tactic (`theme`) and the square it was played on (`at`), what the played move did wrong (`slip`), the decisive move, the piece, its square, the material and the counted `line`. Moves without a proven reason have no `cause`. Reviews saved in the desktop library before this was added lack it until the game is analyzed again.

| Kind | Meaning |
| --- | --- |
| `allowed-mate`, `missed-mate` | A forced mate against or for the player, from the engine’s score |
| `lost-to-check`, `missed-check` | A check that also attacks a loose piece |
| `lost-material`, `missed-material` | Material that can be counted on the board |
| `won-less`, `recaptured-less` | The move wins something, but another wins more |
| `allowed-promotion`, `missed-promotion` | A pawn promotes and the new piece survives, or nobody can catch the pawn. A new piece that is taken at once counts as material instead |
| `needed-castling`, `needed-development` | The move came too early, see [timing](#moves-that-come-too-early) |
| `allowed-trade`, `missed-trade` | The last pieces were traded, or could have been, into a pawn ending that is `won`, `drawn` or `lost` for the player (`ending`), see [pawn endings](#pawn-endings) |
| `allowed-zugzwang`, `missed-zugzwang` | A side has no good move and nothing to count, see [pawn endings](#pawn-endings) |

The tactic says how something was lost or missed. [motif.go](../analysis/motif.go) reads it from the counted line. It is only named when the piece it points at is the one that falls, and when the line shows it.

| Theme | Meaning | Named | Tag agrees |
| --- | --- | --- | --- |
| `Hanging piece` | It could simply be taken, or was attacked more often than defended | 770 | 49% |
| `Fork` | One piece attacks it and something else | 795 | 76% |
| `Skewer` | It stood behind a piece that had to move | 337 | 91% |
| `Discovered attack` | A piece moved off the line of another | 355 | 94% |
| `Removed defender` | Its defender was taken or drawn away | 344 | 80% |
| `Overloaded defender` | Its defender had to guard something else | 38 | 81% |
| `Pin` | It could not leave the line to a better piece | 87 | 77% |
| `Pinned defender` | Its defender was pinned | 10 | 100% |
| `Trapped piece` | It was attacked and lost wherever it went | 172 | 100% |

The numbers come from 4,098 knights or better lost in a third puzzle sample that was not used while writing the rules. 71% got a name. The tags are Lichess’s own and are often missing: of 30 random names without a matching tag, 27 were right, 2 came from lines that end in mate and 1 was a bug, since fixed. Lichess tags a hanging piece only when nothing defends it, which explains most of that row.

The slip says what the played move did to let it happen. It is meant for showing habits, since it describes the player rather than the opponent’s reply. [slip.go](../analysis/slip.go) checks it on the board.

| Slip | Meaning | Share of 4,952 losses |
| --- | --- | --- |
| `exposed` | The moved piece went where it can be taken | 23% |
| `overlooked` | The same reply already won it before the move. The solver checks this by letting the opponent move twice | 18% |
| `abandoned` | The moved piece had guarded it | 6% |
| `opened` | The moved piece had shielded it | 2% |

The other half has no slip, because the piece moved on before it fell, several could be meant or none of these fit. The shares come from the same third sample. About 55 random examples from the second sample were read on the board and none was wrong. The text only mentions the slip when no tactic explains more. If the tactic was already there, it says “Overlooks a fork” instead of “Allows a fork”.

### Moves that come too early

Many opening mistakes lose nothing that can be counted. [timing.go](../analysis/timing.go) looks for those that only failed because castling or developing a piece was more urgent. It makes the engine’s move, lets the opponent pass, makes the costly move and searches that position once. If the damage is gone, the move itself was not at fault but came too early.

It gives a reason only when all of these hold:

- No forced mate or counted reason explains the move, and it costs at least 10%.
- The engine’s move castles, or moves a knight or bishop off its first square, without a capture or check.
- With both moves made, at most a tenth of the cost remains.
- The player does not gain more than the cost either. Otherwise the free move alone could have hidden the fault.

Measured on Windows on 2026-12-27 with 6,000 positions from moves 4 to 14 of a fourth puzzle sample, not used while writing the rule. Half used the real mistake and half a random legal move. The reference is Stockfish 18 at 500,000 nodes.

| Engine | Reasons given | Other engine gives the same | Other engine gives none | Reference disagrees |
| --- | --- | --- | --- | --- |
| Stockfish 18 | 91 | 70 | 21 | 1 |
| Caissa 2.0 | 86 | 70 | 16 | 1 |

The engines never gave different reasons here. In the 37 cases where only one gave a reason, the other recommended another move (15), saw more damage left (15) or a cost below 10% (7). In the nine games the round adds five reasons with Stockfish and four with Caissa. Costly moves with a reason rose from 26 to 31 of 90 and from 30 to 34 of 104. Both engines explain 29 of the same moves, 28 with the same kind.

Losing the right to castle is not a reason yet, because the board cannot show what that right was worth.

### Pawn endings

Counting finds little when a pawn ending is decided by moves that take nothing. [ending.go](../analysis/ending.go) adds two reasons.

**Trades.** The engine’s line gives up the last pieces evenly on one square, and the pawn ending that is left has another result than the player could have had. The trade is the engine’s own line, so the score already belongs to that ending and no search is needed. The slip `offered` means that the player started the trade.

**Zugzwang.** A side would be fine if it did not have to move. If material falls, the solver checks this by letting that side pass, and the reason keeps its kind and gets the theme `Zugzwang`. If nothing can be counted, the engine searches the position after a pass in the `timing` round. The reason holds when the pass repairs at least nine tenths of the damage. The theme is `Opposition` instead when a king made the move and faces the other king with one square between them.

Measured on Windows on 2026-12-27 with 203 endgame puzzles that were not used while writing the rules. Each went through a complete review.

| Pieces left | Explained before | Stockfish 18 | Caissa 2.0 |
| --- | --- | --- | --- |
| Only pawns | 17 of 47 | 35 of 47 | 36 of 46 |
| One or two | 61 of 121 | 78 of 121 | 78 of 118 |
| More | 14 of 24 | 14 of 24 | 14 of 25 |

Lichess tags all 18 zugzwangs found here as such. In two earlier samples it was 57 of 59. The reviews took as long as before. Still unexplained are mostly long king walks, breakthroughs and defensive resources. The nine games have hardly any pawn endings, and their reasons did not change.

### Habits

[habits.go](../analysis/habits.go) counts which mistakes a player repeats. It needs only the saved reviews, no engine, so desktop and iPhone can share it. The desktop page sends the loss and cause of each move to `/habits` and shows the answer under **Library → Player stats**.

- A costly move counts once, under what the player did. The groups follow the wording of `Cause.text`, so a move and its habit agree.
- A habit has to appear in at least two games and in a tenth of them. Anything rarer is shown separately.
- Habits are ordered by the expected points they cost together.
- The opponents of the same games are the comparison. They are usually about as strong, so a mistake that they make less often says something about the player.
- Moves without a proven reason never count, and the page says how many there are. Losses that show no pattern are counted but not listed as a habit.

`reasonVersion` is saved with each review. Raise it when a kind of reason is added or found differently. Reviews with an older version are left out, because their mistakes would look rarer than they were, and the page offers to update them. It also offers this for an older `gradingVersion`, but still counts those reviews. An update analyzes the game again with the current engine and settings, so its grades can change.

### Adding a reason

To add a reason:

1. Find it on the board without an engine line, and let the engine confirm it. When in doubt return nil.
2. Measure it with Stockfish and Caissa. A reason that only one of them supports is not ready.
3. Add its wording to `Cause.text`. One point, neutral voice, no scores and nothing that the board or badge already shows.
4. Add positions to [causes.json](../analysis/testdata/causes.json), with at least one where it applies (`kind`) and one that looks similar but must stay silent (`never`). Set `unsound` when the engine rejects the counted move. List the kind in `TestCauses`, which fails without both. Tactics are tested in `TestCountedTactics`, including lines that look like another tactic, slips in `TestSlips` and moves that come too early or lead to zugzwang in `TestTiming`.

Give a new kind a place in `Cause.habit` and raise `reasonVersion`. Never change the meaning of an existing kind, since saved reviews use it. When someone reports a wrong or weak explanation, add that position to the examples before fixing it.

`Review.Reason` is the short text. `Review.Detail` holds scores and lines for the phone’s detail panel. Neither affects grades, so wording changes do not need a new `gradingVersion`. The one link between them is Missed Chance: it becomes a Blunder if the reason says that the move itself lost something (`Cause.chance`).

## CLI quick start

From the project root with Go 1.26 or newer, run the included Opera Game.

```powershell
go run ./cmd/chessgif
```

Open `temp/output.gif`. The default animation has 34 frames at one second each.

To use your own game and show two half-moves per second, run

```powershell
go run ./cmd/chessgif -in "my game.pgn" -out temp/game.gif -delay 500
```

To build and run the Windows executable, use

```powershell
go build -o chessgif.exe ./cmd/chessgif
.\chessgif.exe -in examples/sample.pgn -size 640 -delay 400
```

## Settings

The command reads `config.json` from the working directory if present. Copy [the example](../examples/config.json) to the root to customize it. Flags override the file. Relative paths use the working directory. A successful conversion replaces the destination GIF.

| JSON field | Flag | Default | Meaning |
| --- | --- | --- | --- |
| inputPath | -in | Local `sample.pgn` or embedded example | One game in standard algebraic notation |
| outputPath | -out | temp/output.gif | Missing parent directories are created |
| boardSize | -size | 800 | Board width in pixels, divisible by 8, from 128 to 2048. Each player strip adds one square of height. With names hidden or absent there is just one header. |
| frameDuration | -delay | 1000 | Milliseconds per position, 10 to 655350, rounded to the nearest 10 ms. Some viewers clamp very short delays. |
| showPlayerNames | | true | Include player names when available |
| showMoveNumbers | | true | Include the move number and notation |

The converter follows the main line, skips comments and variations, and supports FEN starting positions, castling, promotion and en passant. It rejects illegal moves and empty games. The encoder holds all frames in memory. Reduce the board size for games exceeding the 512 MiB frame pixel budget.

## Go API

Use the root package from another Go command in this module. With `input` as an io.Reader and `output` as an io.Writer, conversion takes three lines.

```go
opts := chessgif.DefaultOptions()
opts.FrameDuration = 500
err := chessgif.Convert(output, input, opts)
```

[game.go](../replay/game.go) handles PGN and replay using github.com/notnil/chess. [render.go](../replay/render.go) handles layout, text, highlights and timing using golang.org/x/image and the standard GIF encoder. [pieces.go](../replay/pieces.go) draws the original vector pieces using github.com/fogleman/gg. The binary embeds DejaVu Sans through github.com/go-fonts/dejavu. See the [font license](../assets/LICENSE-DejaVu).

Run `go test -tags purego ./...` and `go vet -tags purego ./...` to check changes.

See [milestones](MILESTONES.md) for native and browser regression checks.
