# <img src="cmd/quietmove/ui/quiet-move.svg" width="42" alt=""> Quiet Move

Open a PGN file or paste a game, step through the game with local Stockfish analysis, and replay your mistakes. Export the game as a looping GIF to share it.

[Download Quiet Move](#standalone-app) · [Try the sample PGN](examples/sample.pgn) · [Read the guide](docs/guide.md)

![Quiet Move reviews the Opera Game. Morphy sacrifices his queen on b8, Black's knight takes it, and White delivers checkmate on d8.](docs/media/review.gif)

**Why give up the queen?** In the Opera Game, **16. Qb8+** draws the knight away from d7, clearing the file for **17. Rd8#**. [Study the sacrifice in a still image](docs/media/queen-sacrifice.png).

| [Retry a mistake](docs/guide.md#retry-mistakes) | [Watch the exported GIF](docs/media/opera-game.gif) |
| --- | --- |
| [![Retry mistakes compares Black's 3...Bg4 with Stockfish's 3...Nf6 and shows the resulting evaluations.](docs/media/retry.png)](docs/media/retry.png) | ![The full Opera Game with player names, move grades, and White's evaluation.](docs/media/opera-game.gif) |
| Select **Played** or **Engine pick** to see each move on the board. Here, **3...Nf6** attacks the pawn on e4. | This 19-second replay uses a 400 px board and 0.55 seconds per half-move. |

## Standalone app

[Download the desktop beta](https://github.com/trydalv/QuietMove/releases/tag/v1.2.0-beta.1) · [All releases](https://github.com/trydalv/QuietMove/releases)

Quiet Move opens in its own window. The board, game library, Stockfish and GIF export run on your computer. No account, browser tab or local server is required.

**Moving from a browser release?** Before upgrading, use **Library → Export backup** in the old version and save any notes as annotated PGNs. Quit the old version. In the desktop app, choose **Library → Import backup** and select the JSON file. It adds missing reviews without replacing existing ones. Open and analyze annotated PGNs separately to restore notes. Practice schedules and preferences stay in the old browser.

| Your computer | Download | Getting started |
| --- | --- | --- |
| Windows with Intel or AMD | **Intel-AMD-x64-Setup** | Run Setup and open Quiet Move from Start. |
| Windows on ARM, including Snapdragon | **ARM64-Snapdragon-Setup** | Check Settings → System → About → System type. |
| Mac with an M chip or Intel | **Mac-Universal** | Open the DMG and drag Quiet Move into Applications. |
| Linux x86_64 or ARM64 | **Linux-Intel-AMD-x64** or **Linux-ARM64** | Extract the archive and run `./QuietMove`. |

Windows needs the WebView2 Runtime. Linux needs GTK 4 and WebKitGTK 6.0. On Linux ARM64, install Stockfish with your package manager. On other supported targets the first launch downloads and verifies Stockfish 18. Use **Engine** to check progress. Profile imports and live broadcasts also require a connection.

These builds lack publisher signing and Apple notarization. Compare your download with the release’s SHA256SUMS.txt before running it. Your system may warn or block launch.

## Using Quiet Move

- [Review moves and understand grades](docs/guide.md#move-review)
- [Practice mistakes across saved games](docs/guide.md#training)
- [Watch classical broadcasts](docs/guide.md#live-board) or [import public games](docs/guide.md#import)
- [Save notes and share games](docs/guide.md#notes-variations-and-sharing)
- [Use keyboard controls](docs/guide.md#keyboard-controls)

## Run from source

With Go 1.26 or newer and your platform’s desktop runtime, run this from the repository root. On macOS and Linux, run `export CGO_ENABLED=0` first to use the same build settings as the release.

```sh
go run -tags purego ./cmd/quietmove
```

The sample loads with its review if cached. Use **Edit PGN** to reopen the editor, paste a game and choose **Analyze game**. The editor collapses when the report is ready. Dark mode is the default. The moon button switches between light and dark themes. Quiet Move remembers your choice.

The progress indicator counts positions in the initial search and then any positions selected for deeper comparison. **Cancel analysis** stops the current search and keeps your PGN. Restarting reuses fully cached passes. A cancelled pass starts over.

Positive evaluations favor White. The table uses pawns, the JSON uses centipawns for ordinary scores, and M indicates mate. Best replies use UCI coordinates. WDL is an engine estimate per 1,000 from White's perspective.

For an animation, open **Export as GIF** at the bottom of the page and choose **Create GIF**. You can do this directly after pasting a game.

Use `-engine /path/to/stockfish` to select a local engine, `-data-dir` to choose an engine and analysis cache directory, or `-setup=false` to skip automatic downloads. Plain GIF creation works without Stockfish.

## Development

See the [repository map, command-line usage and Go API](docs/development.md), [example PGN](examples/sample.pgn) and [milestones](docs/MILESTONES.md).

## License

Copyright © 2026 trydalv. **All rights reserved.** Official releases are available for personal, noncommercial use under the [license terms](LICENSE). The [Quiet Move name and logo](BRANDING.md) are reserved. [Third-party materials](THIRD_PARTY.md) retain their own licenses.
