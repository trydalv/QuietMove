# <img src="cmd/web/ui/quiet-move.svg" width="42" alt=""> Quiet Move

Review a PGN game move by move with local Stockfish analysis. Optionally export a looping GIF with highlighted moves, player names and the final result.

## Download Quiet Move

Get the [standalone beta](https://github.com/trydalv/QuietMove/releases/tag/v0.1.0-beta.10) and extract the archive for your computer. No Go installation is needed.

| Your computer | Download beta.10 |
| --- | --- |
| **Mac with an Apple M chip** (including Pro, Max and Ultra) | [Mac · Apple silicon](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Mac-Apple-Silicon-M-Series-v0.1.0-beta.10.tar.gz) |
| Mac with an Intel processor | [Mac · Intel](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Mac-Intel-v0.1.0-beta.10.tar.gz) |
| Windows with Intel or AMD | [Windows · Intel or AMD](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Windows-Intel-AMD-x64-v0.1.0-beta.10.zip) |
| Windows on ARM, including Snapdragon | [Windows · ARM64](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Windows-ARM64-Snapdragon-v0.1.0-beta.10.zip) |
| Linux x86_64 | [Linux · Intel or AMD](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Linux-Intel-AMD-x64-v0.1.0-beta.10.tar.gz) |
| Linux aarch64 | [Linux · ARM64](https://github.com/trydalv/QuietMove/releases/download/v0.1.0-beta.10/QuietMove-Linux-ARM64-v0.1.0-beta.10.tar.gz) |

On a Mac, check [Apple menu → About This Mac](https://support.apple.com/en-us/116943). If **Chip** starts with Apple M, choose **Mac · Apple silicon**. If **Processor** says Intel, choose **Mac · Intel**. On Windows, check **Settings → System → About → System type**. On Linux, run `uname -m`.

Extract the archive. On Windows, open `QuietMove.exe`. On macOS or Linux, run `./QuietMove` in the extracted folder. Click the Quiet Move logo or name to return to the game review.

These beta binaries are unsigned. Your browser opens while Stockfish starts. Open **Engine** for version information, setup progress, retry and repair options. Keep the terminal open and press Ctrl+C to stop. Launching again reopens the same version. Stop an older version before upgrading. Quiet Move remembers its first available port from 8080 through 8089. Each browser and port has its own library.

On first launch the app downloads Stockfish once, except on Linux ARM64 where you should install Stockfish with your package manager. Use `-engine /path/to/stockfish` for a custom build. For offline GIF export pass `-setup=false`. The standalone app stores the engine and reviews under `QuietMove` in your user cache directory. Pass `-data-dir` to choose another folder or `-open=false` to skip browser launch.

## Using Quiet Move

- [Review moves and understand grades](docs/guide.md#move-review)
- [Practice mistakes across saved games](docs/guide.md#training)
- [Watch classical broadcasts](docs/guide.md#live-board) or [import public games](docs/guide.md#import)
- [Save notes and share games](docs/guide.md#notes-variations-and-sharing)
- [Use keyboard controls](docs/guide.md#keyboard-controls)

## Run from source

Run these commands from the project root with Go 1.21 or later.

```powershell
go run ./cmd/setup
go run ./cmd/web
```

Open [Quiet Move](http://127.0.0.1:8080). The sample loads with its review if cached. Use **Edit PGN** to reopen the editor, paste a game and choose **Analyze game**. The editor collapses when the report is ready. Dark mode is the default. The moon button switches between light and dark themes. The browser remembers your choice.

The progress indicator counts positions in the initial search and then any positions selected for deeper comparison. **Cancel analysis** stops the current search and keeps your PGN. Restarting reuses fully cached passes. A cancelled pass starts over.

Positive evaluations favor White. The table uses pawns, the JSON uses centipawns for ordinary scores, and M indicates mate. Best replies use UCI coordinates. WDL is an engine estimate per 1,000 from White's perspective.

For an animation, open **Export as GIF** at the bottom of the page and choose **Create GIF**. You can do this directly after pasting a game.

Setup downloads the official [Stockfish 18 release](https://github.com/official-stockfish/Stockfish/releases/tag/sf_18) on Windows and macOS (x64 or ARM64) and Linux x64, verifies the archive checksum and reuses the executable on later runs. On other platforms skip setup and supply a compatible engine with `go run ./cmd/web -engine /absolute/path/to/stockfish`. GIF creation works without Stockfish.

## Development

See the [repository map, command-line usage and Go API](docs/development.md), [example PGN](examples/sample.pgn) and [milestones](docs/MILESTONES.md).

## License

MIT License
