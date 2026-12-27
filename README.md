# <img src="cmd/quietmove/ui/quiet-move.svg" width="42" alt=""> Quiet Move

Review a PGN with local Stockfish analysis, retry mistakes and export a looping GIF. Quiet Move runs in its own desktop window.

## Download Quiet Move · v1.2.0-beta.2

| System | Choose your processor |
| --- | --- |
| **Windows** · `.exe` | [![Download the Windows installer for Intel or AMD x64](docs/media/download-windows-x64.svg)](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/QuietMove-Windows-Intel-AMD-x64-Setup-v1.2.0-beta.2.exe) [![Download the Windows installer for Snapdragon or other ARM64 processors](docs/media/download-windows-arm64.svg)](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/QuietMove-Windows-ARM64-Snapdragon-Setup-v1.2.0-beta.2.exe) |
| **macOS** · `.dmg` | [![Download the universal Mac installer for Apple M-series and Intel Macs](docs/media/download-mac-universal.svg)](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/QuietMove-Mac-Universal-v1.2.0-beta.2.dmg) |
| **Linux** · `.tar.gz` | [![Download Quiet Move for Linux on Intel or AMD x86_64](docs/media/download-linux-x64.svg)](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/QuietMove-Linux-Intel-AMD-x64-v1.2.0-beta.2.tar.gz) [![Download Quiet Move for Linux ARM64 or aarch64](docs/media/download-linux-arm64.svg)](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/QuietMove-Linux-ARM64-v1.2.0-beta.2.tar.gz) |

**Windows with AMD Ryzen or Intel Core?** Choose the first button, **Intel or AMD (x64)**. If unsure, check **Settings → System → About → System type**. On Linux, run `uname -m` and match the result above.

[Installation and upgrades](#standalone-app) · [Checksums](https://github.com/trydalv/QuietMove/releases/download/v1.2.0-beta.2/SHA256SUMS.txt) · [Portable builds and release notes](https://github.com/trydalv/QuietMove/releases/tag/v1.2.0-beta.2) · [All releases](https://github.com/trydalv/QuietMove/releases)

## See Quiet Move in action

![Quiet Move reviews the Opera Game. Morphy sacrifices his queen on b8, Black's knight takes it, and White delivers checkmate on d8.](docs/media/review.gif)

**Why give up the queen?** In the Opera Game, **16. Qb8+** draws the knight away from d7, clearing the file for **17. Rd8#**. [Study the sacrifice in a still image](docs/media/queen-sacrifice.png).

| [Retry a mistake](docs/guide.md#retry-mistakes) | [Watch the exported GIF](docs/media/opera-game.gif) |
| --- | --- |
| [![Retry mistakes compares Black's 3...Bg4 with Stockfish's 3...Nf6 and shows the resulting evaluations.](docs/media/retry.png)](docs/media/retry.png) | ![The full Opera Game with player names, move grades, and White's evaluation.](docs/media/opera-game.gif) |
| Select **Played** or **Engine pick** to see each move on the board. Here, **3...Nf6** attacks the pawn on e4. | This 19-second replay uses a 400 px board and 0.55 seconds per half-move. |

## Standalone app

The board, game library, Stockfish and GIF export run on your computer. No account, browser tab or local server is required.

**Moving from a browser release?** Before upgrading, use **Library → Export backup** in the old version and save any notes as annotated PGNs. Quit the old version. In the desktop app, choose **Library → Import backup** and select the JSON file. It adds missing reviews without replacing existing ones. Open and analyze annotated PGNs separately to restore notes. Practice schedules and preferences stay in the old browser.

- **Windows** — Run the installer and open Quiet Move from Start.
- **macOS** — Open the universal DMG and drag Quiet Move into Applications.
- **Linux** — Extract the archive and run `./QuietMove`.

Windows needs the WebView2 Runtime. Linux needs GTK 4 and WebKitGTK 6.0. On Linux ARM64, install Stockfish with your package manager. On other supported targets the first launch downloads and verifies Stockfish 18. Use **Engine** to check progress. Optional profile imports require a connection. Windows Setup offers to close the installed app before upgrading.

These builds lack publisher signing and Apple notarization. Compare your download with the release’s SHA256SUMS.txt before running it. Your system may warn or block launch.

## Using Quiet Move

[Try the sample PGN](examples/sample.pgn) · [Read the guide](docs/guide.md)

- [Review moves and understand grades](docs/guide.md#move-review)
- [Practice mistakes across saved games](docs/guide.md#training)
- [Import public games](docs/guide.md#import)
- [Save notes and share games](docs/guide.md#notes-variations-and-sharing)
- [Use keyboard controls](docs/guide.md#keyboard-controls)

## Why a move was costly

*In development. Not part of v1.2.0-beta.2.*

A grade says how much a move cost. Quiet Move also looks for the reason and states it in a sentence.

| Move | Explanation |
| --- | --- |
| **5. dxc5**, Blunder | Drops the bishop. Black checks on a5 and takes it next. |
| **5... a6**, Missed Chance | Misses Qa5+, which attacks the king and bishop at once. |
| **3... Bc5**, Blunder | Comes too early. The knight was needed on c6 first. |
| **11. Bxb5+**, Only Move | The only move that keeps White winning. Taking with the queen lets Black back into the game. |

Quiet Move finds these reasons by counting material a few moves ahead, the way a player does. The engine only confirms that the line is sound. So far that covers mates, lost or missed material, checks that win a loose piece and pawns that get to promote. When a tactic wins the piece, such as a fork, pin, skewer or discovered attack, it is named. It also tells what the move itself did wrong, such as “Takes a defender away from the bishop on g5” or “Overlooks the threat to the pawn on a7”.

In pawn endings it notices trades that lead to a lost or drawn ending, and positions where a player has no good move left (zugzwang), such as “Loses the opposition and drops the pawn on f5”. Of 192 endgame mistakes from puzzles it explains 127, up from 92.

In the opening it also notices moves that only failed because castling or developing a piece was more urgent. It tests this by making the better move first and checking that the damage is gone.

Other costly moves get a plain description of how the position changed. In a sample of nine games, 31 of 90 costly moves had a proven reason, so this is still early. Two unrelated engines gave the same kind of reason for 28 of the 29 moves they both explained.

A review now does a fixed amount of work instead of running against the clock. The same game gets the same review every time, on any computer with the same engine. In three test games it took less than half the time and about a fifth of the processor work.

Each reason is stored with the move, so mistakes can be compared across games. **Library → Player stats** shows your [habits](docs/guide.md#habits): the mistakes you repeat, how often your opponents make the same ones, and a button to practice them. **Import** can review your newest games from Chess.com or Lichess in one go to get started. Reviews and practice then show the board from your side. See [how reasons work and how to add one](docs/development.md#reasons-for-costly-moves).

## Run from source

With Go 1.26 or newer and your platform’s desktop runtime, run this from the repository root. On macOS and Linux, run `export CGO_ENABLED=0` first to use the same build settings as the release.

```sh
go run -tags purego ./cmd/quietmove
```

The sample loads with its review if cached. Use **Edit PGN** to reopen the editor, paste a game and choose **Analyze game**. The editor collapses when the report is ready. Dark mode is the default. The moon button switches between light and dark themes. Quiet Move remembers your choice.

The progress indicator counts positions in the initial search and then the few positions selected for a closer look. **Cancel analysis** stops the current search and keeps your PGN. Analyzing the same game again continues from the last finished position.

Positive evaluations favor White. The table uses pawns, the JSON uses centipawns for ordinary scores, and M indicates mate. Best replies use UCI coordinates. WDL is an engine estimate per 1,000 from White's perspective.

For an animation, open **Export as GIF** at the bottom of the page and choose **Create GIF**. You can do this directly after pasting a game.

Use `-engine /path/to/stockfish` to select a local engine, `-data-dir` to choose an engine and analysis cache directory, or `-setup=false` to skip automatic downloads. Plain GIF creation works without Stockfish.

## Development

See the [repository map, command-line usage and Go API](docs/development.md), [example PGN](examples/sample.pgn) and [milestones](docs/MILESTONES.md).

## License

Copyright © 2026 trydalv. **All rights reserved.** Official releases are available for personal, noncommercial use under the [license terms](LICENSE). The [Quiet Move name and logo](BRANDING.md) are reserved. [Third-party materials](THIRD_PARTY.md) retain their own licenses.
