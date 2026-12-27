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

Live analysis and GIF encoding have separate capacity. A review allows three minutes plus one second per position. Balanced analysis uses two threads, 64 MiB hash and 200 ms per position. Selected positions get a second 600 ms search with two candidate moves. The extra results are saved separately alongside the original analysis. Reports include engine metadata and positions in `cache/<hash>/analysis.json`. Changing GIF options reuses the same analysis. Oldest reports are evicted above 256 MiB. Each finished position also updates a `.partial.json` [checkpoint](../analysis/checkpoint.go) beside the report. An interrupted pass resumes only for the same engine, settings and positions, and the checkpoint is removed once the pass completes.

For the optional Stockfish integration test on Windows, set `$env:STOCKFISH_TEST=(Resolve-Path engines/stockfish-18.exe).Path` before running `go test -tags purego ./...`.

## Reasons for costly moves

[cause.go](../analysis/cause.go) decides why a move was costly. [narrate.go](../analysis/narrate.go) words it. Keep the two apart, so that the same reason can be counted, translated or turned into a hint.

A `Cause` is saved as `cause` in each review. It holds a `kind`, and where known the pattern (`theme`), the decisive move, the piece, its square and the material. Moves without a proven reason have no `cause`. Reviews saved in the desktop library before this was added lack it until the game is analyzed again.

| Kind | Meaning |
| --- | --- |
| `allowed-mate`, `missed-mate` | A forced mate against or for the player |
| `lost-to-check`, `missed-check` | A check that also wins a loose piece |
| `lost-material`, `missed-material` | Material that the engine’s line wins and keeps |
| `won-less`, `recaptured-less` | The move wins something, but another wins more |
| `missed-chase`, `allowed-chase` | A cheaper piece drives another one away with a quiet move. Only for losses of 10% or more, and never when the line wins or loses more than a pawn, since that is a tactic |

Material is compared only where the next move is no capture, since engine lines often stop in the middle of a trade. A single pawn needs more proof: the score falls by at least half a pawn, at most four quiet moves come before the capture, and the pawn cannot be taken back at once. This keeps gambits and pawns that are won back from being called mistakes.

To add a reason:

1. Write a rule that returns a `Cause` only when the board, the line and the score prove it. When in doubt return nil.
2. Place it in `rules`, which run in order of importance. The first match is used.
3. Add its wording to `Cause.text`. One point, neutral voice, no scores and nothing that the board or badge already shows.
4. Add positions to [causes.json](../analysis/testdata/causes.json), with at least one where it applies (`kind`) and one that looks similar but must stay silent (`never`). List the kind in `TestCauses`, which fails without both.

Never change the meaning of an existing kind, since saved reviews use it. When someone reports a wrong or weak explanation, add that position to the examples before fixing it.

`Review.Reason` is the short text. `Review.Detail` holds scores and lines for the phone’s detail panel. Neither affects grades, so wording changes do not need a new `gradingVersion`.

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
