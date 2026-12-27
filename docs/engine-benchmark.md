# Engine comparison for Quiet Move

This is the desktop experiment for [IP-01](iphone.md). It measures what changes when a player reviews the **same game** with another engine in Quiet Move. It does not measure engine Elo or predict iPhone battery life.

## Decision

**Advance Caissa 2.0 to the iPhone feasibility test. Keep Stockfish 18 as the desktop default.** Caissa used substantially less memory in these Windows builds. Overall accuracy scores were close, but switching engines changes which moves a player would practice. Do not silently replace a saved review or treat a fresh phone evaluation as the same analysis.

Before making a release decision, measure the ARM64 build on an older and a recent iPhone, review the exact engine and network licenses and compare fixed-node and timed searches. Give priority to verifying disputed practice moves. Add independently assessed tactical and endgame positions, including unsound sacrifices, before tuning exceptional classifications.

## Results

Both runs used 756 played moves across 730 distinct decision positions. Run B reversed the engine order for every game. Run A used the corrected desktop UCI implementation. Run B repeated it through the new engine interface with the same UCI commands and scoring policy. Treat this as a practical repeatability check, not a controlled study of one variable.

| Comparison | Same first choice | Same grade | Practice overlap |
| --- | ---: | ---: | ---: |
| Stockfish vs Caissa, A | 555/756 (73.4%) | 550/756 (72.8%) | 60/90 (66.7%) |
| Stockfish vs Caissa, B | 537/756 (71.0%) | 532/756 (70.4%) | 54/85 (63.5%) |
| Stockfish A vs B | 600/756 (79.4%) | 608/756 (80.4%) | 67/84 (79.8%) |
| Caissa A vs B | 563/756 (74.5%) | 566/756 (74.9%) | 59/79 (74.7%) |

Of the 30 moves selected for practice by just one engine in A, 13 showed the same disagreement again in B. One switched which engine flagged it. The other 16 no longer split the engines. Timing variability matters even when keeping the same engine.

| Measurement | A | B |
| --- | ---: | ---: |
| Total review seconds, Stockfish / Caissa | 241.47 / 235.64 | 249.08 / 234.16 |
| Second-pass positions, Stockfish / Caissa | 272 / 285 | 289 / 284 |
| Mean absolute accuracy gap across 20 player scores, 0–100 | 1.10 | 1.06 |
| Maximum accuracy gap | 2.90 | 3.10 |
| Median / 90th percentile absolute centipawn gap | 16 / 76 | 14 / 69 |
| Gap of at least a pawn in non-mate pairs | 42/703 | 33/704 |
| Both engines reported mate / either did | 37/53 | 41/52 |
| Identical signed mate distance | 32/53 | 32/52 |

### Notable grades

Each cell gives Stockfish's count, Caissa's count and the number of identical moves receiving the grade from both. Missed Win is now called Missed Chance unless a forced checkmate was missed. These counts are from before that change.

| Grade | A | B |
| --- | ---: | ---: |
| Blunder | 41 / 40 / 31 | 42 / 43 / 34 |
| Mistake | 29 / 26 / 9 | 24 / 15 / 5 |
| Missed Win | 7 / 7 / 3 | 8 / 7 / 5 |
| Only Move | 32 / 28 / 27 | 32 / 31 / 30 |
| Brilliant | 1 / 1 / 1 | 1 / 1 / 1 |
| Forced | 8 / 8 / 8 | 8 / 8 / 8 |

### Windows resource measurements

| Measurement | Stockfish | Caissa |
| --- | ---: | ---: |
| Executable with embedded evaluation data | 108.7 MiB | 75.9 MiB |
| Largest observed process peak working set, A | 376.6 MiB | 107.3 MiB |
| Largest observed process peak working set, B | 376.6 MiB | 107.1 MiB |
| Median launch to UCI readiness | 377 ms | 44 ms |

Sampled the Windows engine processes' `PeakWorkingSet64` every 250 ms during reviews. This includes engine startup and resident mapped pages, excludes the UI and Go host, and may miss short-lived processes. The values are not installed size, private allocations or iPhone memory figures. Measured launch separately on a warm filesystem from process start through `uci`, thread/hash/WDL setup, `ucinewgame` and `readyok`. Discarded one warm-up per engine, then took the median of five alternating launches. Startup is already included in full review times. Both builds were given equal time budgets, so elapsed times do not measure search throughput.

## Protocol

The benchmark runs the real objective review (`Analyzer.Analyze`) including its selective second pass. Each game gets a fresh engine process per pass and a unique temporary cache directory. It runs one engine at a time and alternates which goes first. Engine hashes, settings, timings, comparison counts and full reports are recorded in JSON Lines. There is no access to the user's game library or app cache.

| Setting | Value |
| --- | --- |
| Reference | [Stockfish 18](https://github.com/official-stockfish/Stockfish/releases/tag/sf_18), stockfish-windows-x86-64.zip, SSE2 |
| Candidate | [Caissa 2.0](https://github.com/Witek902/Caissa/releases/tag/2.0), caissa-2.0-x64-sse2.exe, embedded network |
| Platform | Windows x64, AMD Ryzen 5 7500X3D, Go 1.27.5 |
| Requested budget | One search thread, 32 MiB hash, 150 ms per position, 450 ms per selected comparison |
| First engine on the sample | Caissa (`-reverse`) |

These are the proposed mobile Balanced **settings** applied to generic x64 builds. Desktop defaults stay unchanged. The two engines can stop early and select different numbers of comparisons. Total time includes process startup, scoring, tactical annotation, classification and temporary cache writes. It excludes binary hashing, initial probing and PGN parsing. Wall-clock results depend on the machine, engine load and search timing.

### Corpus

The 10 games contain 756 played half-moves. They include the [Opera Game](../examples/sample.pgn) and nine [fixture main lines](../cmd/enginebench/testdata) from [notnil/chess v1.10.0](https://github.com/notnil/chess/tree/v1.10.0/fixtures/pgns). A filename such as `0006-3` means the third game in `0006.pgn`. The selection uses the first games of 0001, 0004, 0005 and 0011, the first three of 0006 and first two of 0007. Headers, annotations and sidelines were removed. Keep the [MIT notice](../cmd/enginebench/testdata/LICENSE-notnil) with these fixtures.

This is a small mix of fast games, tournament play, tactical sacrifices, promotions, en passant, castling and a long endgame. Positions from the same game are correlated. Repeated positions count each time a player makes a decision. The separate distinct count uses piece placement, turn, castling rights and legal en passant, excluding move counters.

### Reproduce on Windows

Use trusted binaries only. The benchmark executes the two paths you give it. It never downloads engines. Stockfish can be installed with the project's normal setup. Obtain Caissa separately from the release above and verify its SHA-256 before use. For this exact comparison the **executable** digests are

```text
9bde420202717ce083412027fbfb8c5c935b537591d712be8a8a8bae92f6e8d6  stockfish-18.exe
be8dd25fd4a1f00040921b54f3564b35101e63409ef7f762e3cdadd6c6386c53  caissa-2.0-x64-sse2.exe
```

From the repository root, in PowerShell 7.4 or newer

```powershell
Get-FileHash engines/stockfish-18.exe, engines/caissa-2.0-x64-sse2.exe
New-Item -ItemType Directory -Force temp | Out-Null
go build -o temp/enginebench.exe ./cmd/enginebench
./temp/enginebench.exe -reference engines/stockfish-18.exe -candidate engines/caissa-2.0-x64-sse2.exe -reverse > temp/run.jsonl
./temp/enginebench.exe -summary temp/run.jsonl
./temp/enginebench.exe -candidate engines/caissa-2.0-x64-sse2.exe > temp/repeat.jsonl
./temp/enginebench.exe -summary temp/run.jsonl -repeat temp/repeat.jsonl
```

On other platforms use the corresponding native executables and shell redirection to UTF-8. To check run-to-run variation, repeat without `-reverse` into another file. To measure desktop settings pass `-ms 200 -threads 2 -hash 64` to both engines. Never concatenate runs. An incomplete or mismatched run fails validation.

### Interpreting the results

- Same move compares the first move of the last complete scored line **before** the played move. Same grade compares the final label **after** it, including forced replies. A game-ending board has no further decision.
- Practice overlap counts moves both engines would put into Retry Mistakes, divided by the number either would select. A Mistake versus a Blunder still counts as agreement on the exercise.
- Centipawn differences use White's perspective and exclude pairs where either engine reports mate. Different evaluation scales and win/draw/loss models can give different grades for identical recommendations. Mate scores are compared separately.
- The accuracy gap uses the app's accuracy formula per player per game. All figures measure agreement. Neither engine is ground truth. Infrequent grades need curated tests before changing thresholds.

## Compatibility findings

1. In the Opera Game, timed Caissa searches after `16. Qb8+` and `16... Nxb8` could return a move without a scored line. The adapter retries once with the full history and a 50,000-node budget if a best move arrives without any depth output. It still requires a complete, unbounded score. The same fallback is used for exploration.
2. At ply 37 in `0007-1`, Caissa could report `wdl 17 965 17`. Rejecting all triples that did not sum to 1,000 discarded even deep evaluations. For a one-unit discrepancy Quiet Move now preserves wins and losses and uses the residual for draws. Missing, out-of-range and larger inconsistencies remain invalid. The benchmark was restarted after this fix.

## Targeted follow-up

The following command searches seven boards chosen after reviewing the first complete run. Each number is the count of half-moves **already played**. Each engine receives the full history, a fresh session and 1.5 seconds for two lines at each board. This diagnostic does not regrade the game or replace a result in the comparison.

```powershell
./temp/enginebench.exe -candidate engines/caissa-2.0-x64-sse2.exe -ms 1500 -focus 'opera:30,opera:11,opera:12,0001-1:67,0001-1:68,0006-3:25,0006-3:26'
```

| Game and played move | First full review, Stockfish / Caissa | What changed with more search |
| --- | --- | --- |
| Opera Game, 16. Qb8+ | Brilliant / Brilliant | Both found the queen sacrifice and mate in two. An earlier pilot had returned Best from Caissa because its comparison search preferred another line. One positive example cannot establish a false-positive rate. |
| Opera Game, 6... Nf6 | Inaccuracy / Mistake | Both found 7. Qb3. The deeper White scores before and after were +1.46 to +2.16 and +1.23 to +2.46. The two probability models still imply different losses. |
| 0001-1, 34... Qxf1+ | Mistake / Best | Both now preferred 34... h5, with White scores of −0.23 and −0.22. Both chose 35. Rxf1 after the exchange, at +0.93 and +0.87. |
| 0006-3, 13... Bxf3 | Blunder / Excellent | The deeper searches disagreed on the best defense before the capture. Both preferred 14. Qxf3 afterward, at +1.70 and +1.56. |

The deeper checks change both search time and search mode relative to the initial single-line pass. They illustrate sensitivity to the search, not a controlled test of time alone. The strongest case for a targeted second look is a large loss that turns into a recommended move or crosses the practice threshold. Preserve the original report and its engine identity.
