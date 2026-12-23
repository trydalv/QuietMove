# <img src="cmd/web/quiet-move.svg" width="42" alt=""> Quiet Move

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

To build the six archives locally, run `go run scripts/release.go v0.1.0-beta.10`. Packages and SHA-256 checksums appear in `dist/v0.1.0-beta.10/`. Updating `scripts/prerelease-version.txt` on main triggers the beta publishing workflow.

The server listens only on this computer. It accepts one job at a time and allows three minutes plus one second per position. Balanced analysis uses two threads, 64 MiB hash and 200 ms per position. Selected positions get a second 600 ms search with two candidate moves. The extra results are saved separately alongside the original analysis. Reports include engine metadata and positions in `cache/<hash>/analysis.json`. Changing GIF options reuses the same analysis. Reports persist locally until you remove them. To restart, run just the web command. Use `-port 8081` for a different port.

For the optional Stockfish integration test on Windows, set `$env:STOCKFISH_TEST=(Resolve-Path engines/stockfish-18.exe).Path` before running `go test ./...`.

### Playback

**Fixed speed** uses the base time for every frame. **Highlights** uses a one-second base with longer pauses on critical moves. **Quick recap** starts at 0.35 seconds per move. Pick either preset and open **Edit durations in seconds** to customize it. Choosing **Custom timing** keeps the current overrides. Blank fields use the base time.

Each duration is the total time the position stays visible. The final hold is a minimum for the last frame. A separate checkmate duration takes priority over the final hold and move grade. The web page reports the encoded duration of one complete loop after rounding to 10 ms. GIF viewers may slow down very short delays.

Grade-based timing uses Stockfish even with all overlays turned off. Opening, final and checkmate timing alone work without an engine. Timing changes reuse cached analysis.

For CLI use, add a `timing` field to `config.json` in milliseconds. For example, merge this into the existing configuration.

```json
{
  "timing": {
    "Start": 1500,
    "Forced": 400,
    "Brilliant": 3000,
    "Blunder": 2500,
    "End": 2000,
    "Checkmate": 4000
  }
}
```

Grade keys use the exact review names, including spaces in `Only Move` and `Missed Win`. Use `-fixed` to ignore overrides for one export and `-engine` for a custom Stockfish executable.

### GIF annotations

Choose any combination of the checkboxes, then click **Create GIF**. The server runs analysis automatically when needed and reuses cached results when you change the visuals or timing. Leave them all off with fixed speed for a plain GIF without Stockfish. **Analyze game** opens the separate review table.

| Option | What appears in the downloaded animation |
| --- | --- |
| Move badges | A colored symbol on the destination square and the grade next to the player who moved |
| Evaluation bar | White at the bottom and Black at the top, with a gold midpoint mark. This adds one quarter of a square to the left of the board. |
| Score for White | Positive favors White. M3 means White can force mate in three, and −M3 favors Black. |
| Best move arrows | A teal arrow and suggested notation on Mistake, Blunder and Missed Win frames, showing the alternative from the position before the error |

With player names present, Black appears above the board and White below. Each player's last move, grade and score stay beside their name until they move again. Ratings printed beside names come from the PGN. The GIF loops directly from the final board position to the start.

The player strips show accuracy and the pieces each player has captured so far. Choose **Flip board** (⇅) to reverse the player strips, coordinates and evaluation bar. The bar uses the same scale as the GIF. Scores always use White's perspective. Flipping the review leaves exported GIFs unchanged.

**Download PNG** saves the full game's summary and graph, summary alone or graph alone. Active table filters do not change the exported image.

### Rating-aware grading

Objective is the default. Rating-aware mode uses each player's WhiteElo or BlackElo PGN tag unless you enter a rating override. Missing or invalid tags leave that player on objective grading. Replace the PGN before setting overrides, as editing the game clears them.

This app uses a coaching heuristic. It multiplies the four ordinary loss thresholds by 1.5 below 1000, 1.25 at 1000–1399, 1 at 1400–1799, 0.9 at 1800–2199 and 0.8 at 2200 or above. Ratings affect labels, grade counts, badges, arrows and grade-specific timing. Engine scores, accuracy, Best, Forced and tactical grades stay unchanged. The JSON includes the grading mode, resolved ratings and original label for changed grades. Both modes reuse the same cached engine analysis.

For CLI grade-based timing, use `-grading rating` and optionally `-white-elo` or `-black-elo` to override the PGN.

The bar scales the engine's pawn evaluation smoothly with tanh(score / 4). Forced mate fills the bar for the winning side. The overlays are available through the website and the Go function `ConvertReviewed`. The existing CLI still generates plain GIFs.

### Game library

**Analyze game** automatically saves the PGN and completed review in this browser's IndexedDB. Choose **Save game** to add the preloaded sample. The library starts with reviews saved here and does not import older Stockfish cache files. Reopening a review restores its grading settings without a new engine search.

Use **Library** to search by player, PGN date, event or opening tag. Star games to filter by favorites. Removing a game leaves the separate engine cache intact. Clearing site data removes the library.

Under **Library → Player stats**, select a player and color to see results, average game accuracy and positions worth revisiting. Names are matched without case differences. The latest review of each identical PGN counts once. Accuracy averages exclude games with no graded decisions. Games with unknown results still contribute to accuracy. The chart follows review save time. The six largest objective losses among mistakes, blunders and missed wins link directly to their positions.

### Retry mistakes

After solving or revealing a position, click **Played** or **Engine pick** to replay either move from its starting position. An accepted alternative appears as **Your move**. Comparing moves leaves the practice score unchanged.

Choose **Retry mistakes** and a side to practice mistakes, blunders and missed wins. Play a move before revealing the answer. A hint identifies the starting square. Solving with hints counts, while skipping or revealing the answer does not. The session score resets when you leave practice.

The engine pick and immediate checkmates count as solutions. Other moves besides the original game move also count if a fresh search estimates a loss of at most two percentage points in expected score. Short searches can vary. Press Escape or **Back to game** to return to the original review.

### Explore variations

Drag a piece or select its starting square and destination to try a move. **Explore position** shows Stockfish's suggestions for the side to move. **Try** beside a reviewed move goes back one turn and plays the engine's alternative instead. A pawn reaching the last rank prompts for a promotion piece.

The variation panel shows up to three lines. Select a line to play its first move. The board updates before the engine finishes so you can keep playing. These fresh evaluations can differ from the cached game review.

Use ← and → to step through the variation, or select any move in its history. Playing a different move replaces the continuation from that point. Right-click to mark a square or drag with the right mouse button to draw an arrow. Click the board to clear marks.

**Back to game** or Escape discards the temporary line and restores the selected move. The graph, player accuracy and exports always refer to the original game. Selecting a position on the graph also leaves the variation.

### Move review

The selected move can highlight a fork, absolute pin, skewer, discovered attack or check, unanswered capture, or short mating sequence. If the move costs at least five percentage points of expected score and has no other note, the app also checks the engine pick for a missed tactical opportunity. **Try** explores the alternative. **Play** opens the engine reply to the recorded move. These patterns do not change the grade or guarantee a material gain.

Select a player to filter the counts and table by side. Select that player again to see both sides. Click the evaluation graph or move the slider to inspect the score and grade at a position. The graph always covers the whole game and uses the same scale as the evaluation bar.

Accuracy is an app-specific estimate. For each decision, the score is `100 × exp(-5 × expectedPointsLost)`, using a fractional loss. The coefficient of 5 gives a 10 percentage point loss a score of about 61. The app averages decision scores per player to one decimal place. Forced replies count in the breakdown but are excluded from the average. A player with no decisions gets a dash in the interface and a null accuracy in JSON. These estimates may differ from other chess sites.

Choose **Analyze game** to open the interactive replay. Select a move, click the evaluation graph or drag the slider to jump to a position. Use ← and → to step through the game, or Home and End to jump to the first and last positions. The board shares the GIF's pieces, square highlights and grade badges. It respects the system's reduced motion setting.

Select a player or grade to filter the table. Grades with no matching moves are hidden. **Clear filters** restores the full list. Replay controls always follow the full game. The selected move panel compares the evaluation before and after the move. Engine pick is the recommended move before the player moved. Score loss is the drop in the mover's expected score, based on wins plus half of draws. **More stats** reveals loss, best reply, depth and W / D / L. Best reply is Stockfish's next move after the player moved.

The starting position has no grade. A move with one legal choice is Forced. Stockfish's first choice and any immediate checkmate are Best. Both receive zero loss to avoid penalizing a player for changes between searches.

For other moves, the review uses the moving player's decrease in expected points (win probability plus half the draw probability), floored at zero. Excellent is below 2%, Good starts at 2%, Inaccuracy at 5%, Mistake at 10% and Blunder at 20%. These are objective heuristics. They ignore player ratings and can be less informative in positions that are already clearly won or lost.

The downloaded JSON includes a `review` object for each played move. The field `expectedPointsLost` is a fraction (0.20 represents 20 percentage points). The server computes reviews from the raw cached analysis each time. Changing the grading rules requires no new engine search.

### Advanced grades

The second pass checks promising engine choices and potential missed wins. A special grade requires the two searches to agree on the top move. Comparisons use the last completed pair at the same depth. All thresholds use expected points from the mover's perspective.

- **Brilliant** requires a best move offering at least two points of material to the engine's best reply, after immediate exchanges. It needs a meaningful advantage over alternatives or a faster forced mate. This conservative rule can miss sacrifices that the opponent should decline.
- **Only Move** requires at least a 30 percentage point gap and a second choice that leaves a likely loss or gives away a winning edge. Multiple moves must be legal.
- **Great** requires a gap of at least 15 percentage points when the higher grades do not apply.
- **Missed Win** requires losing at least 20 percentage points from a winning position (90% or better) to 60% or less, with a second check of the resulting position or a stalemate.

Grades are estimates. A short engine search can change its evaluation, especially in complex tactical positions. The selected move panel and exported JSON include explanations for special grades.

## CLI quick start

From this directory with Go 1.21 or newer, run the included Opera Game.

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
.\chessgif.exe -in sample.pgn -size 640 -delay 400
```

## Settings

The command reads [config.json](config.json) from the working directory if present. Flags override the file. Relative paths use the working directory. A successful conversion replaces the destination GIF.

| JSON field | Flag | Default | Meaning |
| --- | --- | --- | --- |
| inputPath | -in | sample.pgn | One game in standard algebraic notation |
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

[game.go](game.go) handles PGN and replay using github.com/notnil/chess. [render.go](render.go) handles layout, text, highlights and timing using golang.org/x/image and the standard GIF encoder. [pieces.go](pieces.go) draws the original vector pieces using github.com/fogleman/gg. The binary embeds DejaVu Sans through github.com/go-fonts/dejavu. See the [font license](assets/LICENSE-DejaVu).

Run `go test ./...` and `go vet ./...` to check changes.

## Opening explorer

Choose **Explore position** in a review. Click a suggested move to play it on the variation board. Stockfish scores appear separately. **Back to game** restores the original review.

- **Opening book** counts distinct opening lines containing that continuation. The ordering reflects coverage in the book and says nothing about the move's win rate.
- **Saved games** shows how many games in this browser followed each move, with White wins, draws and Black wins in that order. Unknown results count toward the total only. The index uses the first 50 half-moves of each distinct saved PGN. It counts a repeated position once per game, using its first occurrence. If only one source has continuations, the panel displays that source automatically.

### Opening recognition

Reviews match the first 50 half-moves from the standard starting position against 3,397 [Lichess opening entries](https://github.com/lichess-org/chess-openings) packaged with notnil/chess v1.10.0. The local book uses piece placement, side to move and castling rights. It ignores en passant and counters, so some positions can share a label. Continuation buttons are filtered against legal moves. Select the opening above the board to revisit the last newly matched position. Providers may assign a different ECO code to the same game.

**Library → Player stats** groups games by opening family. Select a family to open its most recently saved review. Accuracy covers the full game. The library computes opening labels for older reviews in memory so search works without reanalysis.

Run `go generate ./cmd/web` to regenerate `openings.json` and `branches.json` from the pinned module's `opening/eco_lichess.tsv`. The generator checks the legality of every move and verifies the final position of every line. The browser requests the continuation index from localhost when exploring.

## Public games

### Live board

Choose **Live**, **Upcoming** or **Recently finished**. The schedule uses [featured Lichess broadcasts](https://lichess.org/broadcast) in tiers 3 and above, with a recognizable starting time of at least 60 minutes. Named rapid, blitz, bullet, computer and playoff events are excluded. Incomplete metadata can hide a qualifying event. Upcoming times are local. The schedule refreshes every five minutes while browsing broadcasts.

Select a round and a pairing. Starred players, ongoing games and boards featuring a player rated 2600 or higher take priority. Stars match player names and stay in this browser. Search by player or board number. A [round stream](https://github.com/lichess-org/api/blob/master/doc/specs/tags/broadcasts/api-stream-broadcast-round-broadcastRoundId-pgn.yaml) brings in moves as they arrive. The app falls back to a snapshot every 15 seconds on disconnect. Manual Lichess links or eight-character IDs support all speeds and use delayed 15-second polling.

Games open on the main analysis board. Flip, draw arrows, click move rows or use the slider and arrow keys. Recorded clocks appear when supplied. **Latest** rejoins the action. **All boards** switches games within a tournament. **Back to review** stops the feed and restores your prior recorded position. Finished games offer **Analyze game** and **Load completed PGN**.

Public tournament boards show broadcast evaluations when available. Local Stockfish starts with the newest position and works backwards, reusing positions in memory at the same search budget. Scores are from White's perspective. Live grades are preliminary and may change in a full review. Adjust the search time, automatic updates, bar, score, graph and grades independently. The engine pick and arrow are off by default. **Spectator mode** stops analysis and hides evaluations. Manual game links stay spectator-only until the game ends.

### Import

Look up a public username. Choose [Chess.com](https://www.chess.com/news/view/published-data-api) for monthly archives or [Lichess](https://github.com/lichess-org/api/blob/master/doc/specs/tags/games/api-games-user-username.yaml) for batches of 20 games. **Load older games** appends another batch. The list includes completed standard chess games with PGNs up to 100 KiB. Filter by the profile player's color and result, or search names, dates, time controls and opening labels. Search results stay in this tab until you change the search or reload.

Select a game to load the editor for analysis or GIF export. **Open review** restores the latest saved review of the same PGN, ignoring move numbering, tag order and spacing between moves. Different starting positions and grading settings remain separate. Analyzing a game automatically saves its review locally.

Use **Library → Export backup** to move reviews between browsers or computers. Keep the JSON file private. **Import backup** checks the PGNs against the recorded positions locally before adding missing reviews. It skips duplicates and never replaces your current games. The separate engine cache retains up to 256 MiB of reports after successful writes. **Engine → Clear analysis cache** leaves your library and Stockfish installed.

The server sends the requested game ID, TV request or username and archive selection to the relevant provider. It does not upload the PGN editor, library or engine output. Profile responses are reused for five minutes in server memory, capped at 24 MiB total. Individual responses are limited to 16 MiB. Requests run serially and a rate limit pauses requests to that provider for a minute. Offline PGN review and GIF export remain available.

## Training

Use the evaluation history buttons to jump between critical moves. Choose **Explore position → Analyze deeper** for a two-second Stockfish search without changing the saved review.

**Library → Practice due positions** combines mistakes from both sides across saved games. A reveal or skip schedules another attempt in ten minutes. A hinted solution returns after one day. Unassisted solves extend the interval to 2, 4, 7, 14 and 30 days. Scheduling stays in this browser and is separate from library backups.

## Notes, variations and sharing

Expand **Notes and saved lines** on a reviewed position to write a note. Play a line in **Explore position** and choose **Save variation**. Notes and lines stay in the current browser. Use **Annotated PGN** to transfer them. Paste and analyze that file to recover Quiet Move annotations. The export reconstructs the main line with grades, evaluations and your saved annotations. Keep the original PGN for third-party comments and variations.

Under **Export as GIF**, choose the viewpoint, piece colors and an inclusive half-move range. Leave both range fields blank for the whole game. Animated movement uses three intermediate frames for moves lasting at least 100 ms. Timing stays the same. Choose a shorter clip or a smaller board if the animation exceeds the frame budget.

## Keyboard controls

Tab to the board and press Enter to browse squares. Use the arrow keys to move in the direction shown on screen, even after flipping. Press Enter or Space on a piece and again on its destination. Escape clears the selection and returns focus to the board. Press Escape again to exit the variation or practice. Outside square navigation, Left and Right step through moves. The board respects your system’s reduced motion preference.

## Development

See the [development milestones and regression checks](MILESTONES.md) for planned work and local verification.

## License

MIT License
