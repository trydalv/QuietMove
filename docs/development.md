# Developing Quiet Move

| Directory | Purpose |
| --- | --- |
| [replay](../replay) | PGN validation, legal positions, artwork, GIFs and PNG summaries |
| [analysis](../analysis) | Stockfish sessions, grading, tactics and cache |
| [cmd/web](../cmd/web) | Local server, launcher and provider clients |
| [cmd/web/ui](../cmd/web/ui) | Embedded HTML, CSS, JavaScript and logo |
| [cmd/web/book](../cmd/web/book) | Opening book generator and generated indexes |
| [cmd/chessgif](../cmd/chessgif) | Command-line converter |
| [internal/stockfish](../internal/stockfish) and [cmd/setup](../cmd/setup) | Verified Stockfish installation |
| [examples](../examples) | Opera Game PGN and a configuration template |
| [scripts](../scripts) | Release packaging, notices and version selection |

The module root keeps the original [Go API](../chessgif.go) and embeds the example PGN. Run commands from the repository root.

To build the six archives locally, run `go run scripts/release.go v1.0.0`. Packages and SHA-256 checksums appear in `dist/v1.0.0/`. Updating `scripts/version.txt` on main triggers the [release workflow](../.github/workflows/release.yml). A `-beta.N` suffix creates a prerelease. A plain `vMAJOR.MINOR.PATCH` tag publishes the latest stable release after the six platform checks pass.

## Desktop packaging

The [release workflow](../.github/workflows/release.yml) builds two per-user Windows installers with NSIS from the extracted ZIPs. On Linux with NSIS installed, reproduce the x64 setup from the repository root after building the matching archives.

```sh
version=$(cat scripts/version.txt)
base="dist/$version/QuietMove-Windows-Intel-AMD-x64"
unzip "$base-$version.zip" -d "$base"
makensis -NOCD -DSOURCE="$base" -DVERSION="$version" -DOUTPUT="$base-Setup-$version.exe" scripts/windows.nsi
```

For the universal DMG, use macOS with Xcode command line tools and Go. Copy the matching Mac Intel archive into `downloads/` for its notices. Run `bash scripts/macos.sh` from the repository root. The script builds both architectures with cgo for the native menu bar, combines them with lipo and applies an ad hoc signature. This signature provides no verified publisher identity or notarization.

Source runs and the portable Mac and Linux archives keep terminal controls. The Windows ZIP and installer and the Mac app use the tray or menu bar. Passing `-open=false` skips both browser launch and tray creation for automated testing. Stop that process from the caller.

Before promoting a beta, launch from Start or Applications, check the engine status in the menu, close the browser and reopen it from the menu. Confirm the original library is visible. Quit during analysis and verify that the server stops and the app can restart. Check downloaded copies on a separate machine for platform warnings.

## Local server

The server listens only on this computer. Live analysis and GIF encoding have separate capacity. A review allows three minutes plus one second per position. Balanced analysis uses two threads, 64 MiB hash and 200 ms per position. Selected positions get a second 600 ms search with two candidate moves. The extra results are saved separately alongside the original analysis. Reports include engine metadata and positions in `cache/<hash>/analysis.json`. Changing GIF options reuses the same analysis. Oldest reports are evicted above 256 MiB. To restart, run just the web command. Use `-port 8081` for a different port.

For the optional Stockfish integration test on Windows, set `$env:STOCKFISH_TEST=(Resolve-Path engines/stockfish-18.exe).Path` before running `go test ./...`.

## CLI quick start

From the project root with Go 1.21 or newer, run the included Opera Game.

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

Run `go test ./...` and `go vet ./...` to check changes.

See [milestones](MILESTONES.md) for native and browser regression checks.
