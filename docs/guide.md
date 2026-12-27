# Quiet Move user guide

## Move review

The selected move can highlight a fork, absolute pin, skewer, discovered attack or check, unanswered capture, or short mating sequence. If the move costs at least five percentage points of expected score and has no other note, the app also checks the engine pick for a missed tactical opportunity. **Try** explores the alternative. **Play** opens the engine reply to the recorded move. These patterns do not change the grade or guarantee a material gain.

Select a player to filter the counts and table by side. Select that player again to see both sides. Click the evaluation graph or move the slider to inspect the score and grade at a position. The graph always covers the whole game and uses the same scale as the evaluation bar.

Accuracy is an app-specific estimate. For each decision, the score is `100 × exp(-5 × expectedPointsLost)`, using a fractional loss. The coefficient of 5 gives a 10 percentage point loss a score of about 61. The app averages decision scores per player to one decimal place. Forced replies count in the breakdown but are excluded from the average. A player with no decisions gets a dash in the interface and a null accuracy in JSON. These estimates may differ from other chess sites.

Choose **Analyze game** to open the interactive replay. Select a move, click the evaluation graph or drag the slider to jump to a position. Use ← and → to step through the game, or Home and End to jump to the first and last positions. The board shares the GIF's pieces, square highlights and grade badges. It respects the system's reduced motion setting.

Select a player or grade to filter the table. Grades with no matching moves are hidden. **Clear filters** restores the full list. Replay controls always follow the full game. The selected move panel compares the evaluation before and after the move. Engine pick is the recommended move before the player moved. Score loss is the drop in the mover's expected score, based on wins plus half of draws. **More stats** reveals loss, best reply, depth and W / D / L. Best reply is Stockfish's next move after the player moved.

The starting position has no grade. A move with one legal choice is Forced. Stockfish's first choice and any immediate checkmate are Best. Both receive zero loss to avoid penalizing a player for changes between searches.

For other moves, the review uses the moving player's decrease in expected points (win probability plus half the draw probability), floored at zero. Excellent is below 2%, Good starts at 2%, Inaccuracy at 5%, Mistake at 10% and Blunder at 20%. These are objective heuristics. They ignore player ratings and can be less informative in positions that are already clearly won or lost.

The downloaded JSON includes a `review` object for each played move. The field `expectedPointsLost` is a fraction (0.20 represents 20 percentage points). Quiet Move computes reviews from the raw cached analysis each time. Changing the grading rules requires no new engine search.

## Advanced grades

The second pass checks promising engine choices and potential missed chances. A special grade requires the two searches to agree on the top move. Comparisons use the last completed pair at the same depth. All thresholds use expected points from the mover's perspective.

- **Brilliant** requires a best move offering at least two points of material to the engine's best reply, after immediate exchanges. It needs a meaningful advantage over alternatives or a faster forced mate. This conservative rule can miss sacrifices that the opponent should decline.
- **Only Move** requires at least a 30 percentage point gap and a second choice that leaves a likely loss or gives away a winning edge. Multiple moves must be legal.
- **Great** requires a gap of at least 15 percentage points when the higher grades do not apply.
- **Missed Chance** requires losing at least 20 percentage points from a winning position (90% or better) to 60% or less, with a second check of the resulting position or a stalemate. If the explanation says that the move itself lost something, such as a piece, it stays a Blunder.
- **Missed Win** requires a forced checkmate before the move, none for either side after it and a loss of at least 10 percentage points. A lead alone is never a Missed Win, however large. Reviews from before this rule can show Missed Win for a missed chance until you update them.

Grades are estimates. A short engine search can change its evaluation, especially in complex tactical positions. The selected move panel and exported JSON include explanations for special grades.

## Rating-aware grading

Objective is the default. Rating-aware mode uses each player's WhiteElo or BlackElo PGN tag unless you enter a rating override. Missing or invalid tags leave that player on objective grading. Replace the PGN before setting overrides, as editing the game clears them.

This app uses a coaching heuristic. It multiplies the four ordinary loss thresholds by 1.5 below 1000, 1.25 at 1000–1399, 1 at 1400–1799, 0.9 at 1800–2199 and 0.8 at 2200 or above. Ratings affect labels, grade counts, badges, arrows and grade-specific timing. Engine scores, accuracy, Best, Forced and tactical grades stay unchanged. The JSON includes the grading mode, resolved ratings and original label for changed grades. Both modes reuse the same cached engine analysis.

For CLI grade-based timing, use `-grading rating` and optionally `-white-elo` or `-black-elo` to override the PGN.

The bar scales the engine's pawn evaluation smoothly with tanh(score / 4). Forced mate fills the bar for the winning side. The overlays are available through the website and the Go function `ConvertReviewed`. The existing CLI still generates plain GIFs.

## Game library

**Analyze game** automatically saves the PGN and completed review in the desktop library. Choose **Save game** to add the preloaded sample. The library starts with reviews saved here and does not import older Stockfish cache files. Reopening a review restores its grading settings without a new engine search.

Use **Library** to search by player, PGN date, event or opening tag. Star games to filter by favorites. Removing a game leaves the separate engine cache intact. Clearing site data removes the library.

Under **Library → Player stats**, select a player and color to see results, average game accuracy and positions worth revisiting. Names are matched without case differences. The latest review of each identical PGN counts once. Accuracy averages exclude games with no graded decisions. Games with unknown results still contribute to accuracy. The chart follows review save time. The six largest objective losses among mistakes, blunders and missed wins link directly to their positions.

### Habits

**Player stats** also shows which mistakes a player repeats, such as leaving pieces where they can be taken or overlooking threats. Select a habit to see its moves with their explanations, open one in its game, or choose **Practice** to retry them one after another. The most expensive habit comes first.

Two terms appear in explanations of pawn endings. In **zugzwang**, a player would be fine if they could pass, but every move makes things worse. The text then says that they run out of good moves. A king takes the **opposition** when it faces the other king with one square between them and the other side has to move. That king then has to give way.

**Opponents** is how often the other players made the same mistake in these games. A mistake you make far more often than they do is your own. One that everybody makes says less about you.

Only moves with a proven reason count, about a third of the costly ones. Ten games or more give a clearer picture. Games reviewed with an older version are left out until you choose **Update older reviews**, which analyzes them again in the background. Grades can change slightly.

## Retry mistakes

After solving or revealing a position, click **Played** or **Engine pick** to replay either move from its starting position. An accepted alternative appears as **Your move**. Comparing moves leaves the practice score unchanged. When the explanation of a missed chance names another good move than the engine’s favorite, both solve the position.

Choose **Retry mistakes** and a side to practice mistakes, blunders, missed chances and missed wins. Play a move before revealing the answer. A hint identifies the starting square. Solving with hints counts, while skipping or revealing the answer does not. The session score resets when you leave practice.

The board is seen from your side. Quiet Move takes the name you imported games for as yours. If it never saw either name in an import, it uses the player with more saved games. A game opened from **Player stats** is seen from the selected player's side. If both are unknown, the board faces the side you practice. **Flip board** (⇅) turns it at any time, until you open another game.

The engine pick and immediate checkmates count as solutions. Other moves besides the original game move also count if a fresh search estimates a loss of at most two percentage points in expected score. Short searches can vary. Press Escape or **Back to game** to return to the original review.

## Explore variations

Drag a piece or select its starting square and destination to try a move. **Explore position** shows Stockfish's suggestions for the side to move. **Try** beside a reviewed move goes back one turn and plays the engine's alternative instead. A pawn reaching the last rank prompts for a promotion piece.

The variation panel shows up to three lines. Select a line to play its first move. The board updates before the engine finishes so you can keep playing. These fresh evaluations can differ from the cached game review.

Use ← and → to step through the variation, or select any move in its history. Playing a different move replaces the continuation from that point. Right-click to mark a square or drag with the right mouse button to draw an arrow. Click the board to clear marks.

**Back to game** or Escape discards the temporary line and restores the selected move. The graph, player accuracy and exports always refer to the original game. Selecting a position on the graph also leaves the variation.

## Training

Use the evaluation history buttons to jump between critical moves. Choose **Explore position → Analyze deeper** for a two-second Stockfish search without changing the saved review.

**Library → Practice due positions** combines mistakes from both sides across saved games. A reveal or skip schedules another attempt in ten minutes. A hinted solution returns after one day. Unassisted solves extend the interval to 2, 4, 7, 14 and 30 days. Scheduling stays in Quiet Move and is separate from library backups.

## Notes, variations and sharing

Expand **Notes and saved lines** on a reviewed position to write a note. Play a line in **Explore position** and choose **Save variation**. Notes and lines stay in the app. Use **Annotated PGN** to transfer them. Paste and analyze that file to recover Quiet Move annotations. The export reconstructs the main line with grades, evaluations and your saved annotations. Keep the original PGN for third-party comments and variations.

Under **Export as GIF**, choose the viewpoint, piece colors and an inclusive half-move range. Leave both range fields blank for the whole game. Animated movement uses three intermediate frames for moves lasting at least 100 ms. Timing stays the same. Choose a shorter clip or a smaller board if the animation exceeds the frame budget.

## Keyboard controls

Tab to the board and press Enter to browse squares. Use the arrow keys to move in the direction shown on screen, even after flipping. Press Enter or Space on a piece and again on its destination. Escape clears the selection and returns focus to the board. Press Escape again to exit the variation or practice. Outside square navigation, Left and Right step through moves. The board respects your system’s reduced motion preference.

## Opening explorer

Choose **Explore position** in a review. Click a suggested move to play it on the variation board. Stockfish scores appear separately. **Back to game** restores the original review.

- **Opening book** counts distinct opening lines containing that continuation. The ordering reflects coverage in the book and says nothing about the move's win rate.
- **Saved games** shows how many games in Quiet Move followed each move, with White wins, draws and Black wins in that order. Unknown results count toward the total only. The index uses the first 50 half-moves of each distinct saved PGN. It counts a repeated position once per game, using its first occurrence. If only one source has continuations, the panel displays that source automatically.

## Opening recognition

Reviews match the first 50 half-moves from the standard starting position against 3,397 [Lichess opening entries](https://github.com/lichess-org/chess-openings) packaged with notnil/chess v1.10.0. The local book uses piece placement, side to move and castling rights, plus legally capturable en passant targets. It ignores move counters. Continuation buttons are filtered against legal moves. Select the opening above the board to revisit the last newly matched position. Providers may assign a different ECO code to the same game.

**Library → Player stats** groups games by opening family. Select a family to open its most recently saved review. Accuracy covers the full game. The library computes opening labels for older reviews in memory so search works without reanalysis.

Run `go generate ./cmd/quietmove` to regenerate `openings.json` and `branches.json` from the pinned module's `opening/eco_lichess.tsv`. The generator checks the legality of every move and verifies the final position of every line. The desktop app loads the embedded continuation index when exploring.

## Import

Look up a public username. Choose [Chess.com](https://www.chess.com/news/view/published-data-api) for monthly archives or [Lichess](https://github.com/lichess-org/api/blob/master/doc/specs/tags/games/api-games-user-username.yaml) for batches of 20 games. **Load older games** appends another batch or the month before. The list includes completed standard chess games with PGNs up to 100 KiB. Filter by the profile player's color, time control and result, or search names, dates, time controls and opening labels. Search results stay in this tab until you change the search or reload.

Select a game to load the editor for analysis or GIF export. **Open review** restores the latest saved review of the same PGN, ignoring move numbering, tag order and spacing between moves. Different starting positions and grading settings remain separate. Analyzing a game automatically saves its review locally.

**Review all** reviews the newest 10, 20 or 50 games in one go. It follows the filters, skips games that have a review and loads older games if there are too few, up to a year on Chess.com or about 240 games on Lichess. The reviews run in the background with objective grading. You can close the window and use the rest of the app. When you analyze or explore something yourself, the running review steps aside and continues where it stopped. **Stop** keeps the games that are finished. Games that are still waiting are forgotten when you quit, so choose **Review all** again to continue. **Show habits** opens the [habits](#habits) of that player at the end.

Use **Library → Export backup** to move reviews between installations. Keep the JSON file private. **Import backup** checks the PGNs against the recorded positions locally before adding missing reviews. It skips duplicates and never replaces your current games. The separate engine cache retains up to 256 MiB of reports after successful writes. **Engine → Clear analysis cache** leaves your library and Stockfish installed.

Quiet Move sends the requested game ID, TV request or username and archive selection to the relevant provider. It does not upload the PGN editor, library or engine output. The last ten usernames whose games you opened or reviewed are kept in the app, so that it can show the board from [your side](#retry-mistakes). Profile responses are reused for five minutes in server memory, capped at 24 MiB total. Individual responses are limited to 16 MiB. Requests run serially and a rate limit pauses requests to that provider for a minute. Offline PGN review and GIF export remain available.

## Saving GIFs

Create a GIF to preview it, then save it when ready. Cancelling Save keeps the preview available. A game with player names might become `2026-12-24_Blitz_Alice-vs-Bob.gif`. Quiet Move uses the PGN date or today's date, and the speed label or an estimate from the time control. Missing names are omitted. An unknown speed appears as Game. Repeat saves suggest the first available suffix such as `-1` or `-2` in the initial save folder.

## Playback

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

Grade keys use the exact review names, including spaces in `Only Move`, `Missed Chance` and `Missed Win`. Use `-fixed` to ignore overrides for one export and `-engine` for a custom Stockfish executable.

## GIF annotations

Choose any combination of the checkboxes, then click **Create GIF**. Quiet Move runs analysis automatically when needed and reuses cached results when you change the visuals or timing. Leave them all off with fixed speed for a plain GIF without Stockfish. **Analyze game** opens the separate review table.

| Option | What appears in the downloaded animation |
| --- | --- |
| Move badges | A colored symbol on the destination square and the grade next to the player who moved |
| Evaluation bar | White at the bottom and Black at the top, with a gold midpoint mark. This adds one quarter of a square to the left of the board. |
| Score for White | Positive favors White. M3 means White can force mate in three, and −M3 favors Black. |
| Best move arrows | A teal arrow and suggested notation on Mistake, Blunder, Missed Chance and Missed Win frames, showing the alternative from the position before the error |

With the default orientation and player names present, Black appears above the board and White below. Each player's last move, grade and score stay beside their name until they move again. Ratings printed beside names come from the PGN. The GIF loops directly from the final board position to the start.

The player strips show accuracy and the pieces each player has captured so far. A review opens from [your side](#retry-mistakes) if Quiet Move knows your name, and otherwise with White at the bottom. Choose **Flip board** (⇅) to reverse the player strips, coordinates and evaluation bar. The bar uses the same scale as the GIF. Scores always use White's perspective. Flipping the review leaves exported GIFs unchanged.

**Save PNG** saves the full game's summary and graph, summary alone or graph alone. Active table filters do not change the exported image.
