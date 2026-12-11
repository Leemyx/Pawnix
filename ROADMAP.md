# Pawnix roadmap

| Phase | Scope | Status |
| --- | --- | --- |
| 1 | Desktop architecture, Go/Wails shell, React navigation, SQLite initialization, and Windows verification | Complete |
| 2 | Interactive board, chess rules, PGN/FEN import and export, and SQLite game library | Complete |
| 3 | Stockfish UCI integration and position analysis | Complete |
| 4 | Chess.com and Lichess automatic public-game sync and full-game analysis | Complete |
| 5 | Player profile and recurring weakness detection | Complete |
| 6 | AI Coach using LM Studio | Complete |
| 7 | Mistake Replay, offline position replay, spaced repetition, and adaptive training | Complete |
| 8 | Offline play against Stockfish and Opening Trainer | Complete |
| 9 | Dashboard, real statistics, and visual refinement | Complete |
| 10 | Audit, performance, wider platform testing, and distribution | Planned |

The Phase 9 settings follow-up added independent app and board themes, offline premove, bounded engine controls, and configurable brilliance heuristics.

## Offline classification

Win% v3 adds logistic grading by default, an experimental WDL profile, verification of severe grades and separate per-player game accuracy. Continue calibration against more independently annotated PGNs and target-depth searches, particularly quiet sacrifices and larger Syzygy sets.

| Scope | Status |
| --- | --- |
| Win%-based grading, experimental WDL, special grades, deeper verification and local opening book | Implemented |
| Shared board and history indicators, explanations, saved-game highlights, filters and animation settings | Implemented |
| Versioned SQLite move cache, saved reports and reanalysis | Implemented |
| Broader tactical calibration and larger Syzygy endgame sets | Follow-up |


## Game Review modernization

Keep the existing Wails bridge, Go detector, SQLite migrations and React board. The current worktree already has a WDL classifier, an embedded CC0 opening index, review checkpoints, shared move indicators and optional local coaching. Extend those paths in order. Each phase requires Go tests with local Stockfish, vet, frontend tests, TypeScript checking and a Windows x64 Wails build. Record actual results in PROGRESS.md and architecture changes in ARCHITECTURE.md.

| Phase | Work and acceptance criteria | Status |
| --- | --- | --- |
| 1. Repository audit | Trace Stockfish and alternative engines, classifier callers, storage, and review UI. Identify parity gaps and record the build and test results. | Verified |
| 2. Evaluation and UCI | Keep typed centipawn, mate, WDL and terminal outcomes. Check both colors, bounds, malformed lines, interrupted searches, coherent MultiPV and stale results. Exercise a real Stockfish session. | Verified |
| 3. Classification profiles | Add a versioned profile choice. Version the default logistic Win% classifier and retain selectable Stockfish WDL evidence and grading. | Implemented |
| 4. Special grades | Verify Brilliant, Great and Miss at a higher budget, preserve distinct Forced and Book precedence, and replay evidence against legal moves. Cover tactical false positives, transpositions and an opening blunder. Verify Great evaluation flips with a targeted child search. Position-based Book tracking and live ECO identification have opening and transposition regression coverage. Extend independent tactical calibration beyond the current fixtures. | In progress |
| 5. Accuracy | Implement published Lichess per-move and full-game calculations against pinned upstream fixtures. Report both sides, scored coverage, and metric identity while preserving legacy precision consumers. | Planned |
| 6. Search and cache | Record real budgets and timings on target Windows hardware. Check cache identity, reanalysis, history and cancellation. Measure cold and warm review and interactive latency. | Planned |
| 7. Shared feedback | Use shared SVG tokens and motion preferences across the board and move lists. Verify both orientations, promotions, reduced motion, replay prevention and training reveal rules. | Planned |
| 8. Review workflow | Connect the existing chart and statistics to filtering, retry positions, explanations and legal best-line demos. Verify navigation, desktop layout and keyboard access. | Planned |
| 9. Optional explanations | Validate that the local model can select verified evidence and that timeout, disabled and malformed-output paths produce deterministic offline explanations. | Planned |
| 10. Calibration | Compare a reproducible public PGN corpus against pinned Lichess inputs and outputs. Record engine settings, expected deviations, distribution constraints and outstanding issues. | Planned |

The Go worker owns the Stockfish session and normalizes engine scores to White. The detector compares best and played roots from the mover's perspective. SQLite stores versioned evidence, and React uses it in Analysis Lab, Game Review, My Games and other board workflows. The current aggregate is centipawn-based precision. Separate profile selection, Lichess game accuracy and a pinned external comparison remain open. Alternative-engine style suggestions remain independent of objective verification.

Use Lila and scalachess as behavioral references and review their licenses before any source reuse. Keep the opening dataset attribution and use official Stockfish distribution terms. Treat Chess.com documentation as design guidance for an independently implemented classifier.

- [Lila](https://github.com/lichess-org/lila), [scalachess](https://github.com/lichess-org/scalachess), [Lichess accuracy](https://lichess.org/page/accuracy)
- [CC0 opening dataset](https://github.com/lichess-org/chess-openings), [Stockfish](https://github.com/official-stockfish/Stockfish), [Stockfish FAQ](https://official-stockfish.github.io/docs/stockfish-wiki/Stockfish-FAQ.html), [Chess.com classification guide](https://support.chess.com/en/articles/8572705-how-are-moves-classified-what-is-a-blunder-or-brilliant-etc)


## Board Awareness Coach

| Increment | Scope | Status |
| --- | --- | --- |
| A | Internal practice board, deterministic observations, progressive hints, and explicit bounded Stockfish replay | Implemented |
| B | Configurable training difficulty from 100–2500+, educational ranking, hint specificity, and more verified defensive, tactical and positional observations | Next |
| C | Local image import and clipboard paste, crop selection, lightweight board recognition, manual correction and confirmation of missing chess state | Planned |
| D | User-initiated capture for offline training with the same local correction and validation flow | Planned |
| E | Local performance and concept statistics, with opt-in adaptive difficulty | Planned |

## Product increments

| Increment | Scope | Status |
| --- | --- | --- |
| 6.1 | Visual Teaching in Analysis Lab | Complete |
| A.1 | Offline board coordinate practice | Complete |
| A.2 | Offline rook movement and capture lesson | Complete |
| A.3 | Offline bishop movement and capture lesson | Complete |
| A.4 | Offline knight, queen, king, and pawn movement lessons | Complete |
| A.5 | Offline castling, promotion, and en passant lessons | Complete |
| A.6 | Offline check, checkmate, and stalemate lesson | Complete |
| A.7 | Step-by-step Stockfish continuation playback in Analysis Lab | Complete |
| A.8 | Threat-first hints in Mistake Replay and Daily Training | Complete |
| A.9 | Configurable Stockfish performance presets and Battery Saver analysis | Complete |
| A.10 | Offline Coach as the default explanation mode | Complete |
| A.11 | Visual playback of lines from completed-game reviews | Complete |
| A.12 | Offline king-and-rook mating positions | Complete |
| A.13 | Offline queen mate and stalemate avoidance | Complete |
| A.14 | Offline opening principles with knight and bishop development | Complete |
| A.15 | Group all offline lessons under one sidebar chapter | Complete |
| A.16 | Expand the opening catalog and group study lines by color | Complete |
| B.1 | Important moments recap after completed-game analysis | Complete |
| B.2 | Save a selected mistake as a scheduled exercise | Complete |
| B.3 | Weekly learning objective from repeated profile evidence | Complete |
| B.4 | Interactive practice for saved multi-move continuations | Complete |
| C.1 | Back-rank checkmate evidence in comparisons and move reviews | Complete |
| C.2 | Discovered rook and queen attack evidence | Complete |
| C.3 | Offline knight fork and back-rank mate exercises | Complete |
| C.4 | Offline pin-to-the-king exercise | Complete |
| C.5 | Explain king pin geometry in verified move reviews | Complete |
| C.6 | Offline rook skewer exercise | Complete |
| C.7 | Verify capture availability in skewer explanations | Complete |
| D.1 | Independent, assisted, and revealed training outcomes | Complete |
| D.2 | Filtered analysis coverage and a link to the next game | Complete |
| D.3 | Show analysis state for saved games | Complete |
| D.4 | Filter the library by analysis state | Complete |
| D.5 | Compare recorded practice across two 14-day periods | Complete |
| E.1 | Reopen completed game analyses without Stockfish | Complete |
| E.2 | Resume interrupted game analyses from saved moves | Complete |
| E.3 | Show saved progress before resuming analysis | Complete |
| E.4 | Describe keyboard controls and board state for assistive technology | Complete |
| E.5 | Export a local SQLite database backup | Complete |
| E.6 | Inspect the contents and integrity of a local backup | Complete |
| E.7 | Recover games from a backup into the current library | Complete |
| E.8 | Recover saved analysis reports for matching local games | Complete |

## Advanced Multi-Engine Intelligence System

| Stage | Scope | Status |
| --- | --- | --- |
| 1 | Shared engine interface, UCI capabilities, and Stockfish verification searches | Complete |
| 2 | Deterministic Brilliant Move Detection System | Complete |
| 3 | Patricia integration | Complete |
| 4 | Best, Aggressive, Hyper Aggressive, and Defensive recommendation profiles | Complete |
| 5 | Lc0 integration | Complete |
| 6 | Maia integration | Complete |
| 7 | Remaining styles, custom scoring, and multi-engine consensus | Complete |
| 8 | Analysis Lab engine comparison, recommendations, and evidence | Complete |
| 9 | Personalized exercises and structured LM Studio explanations | Complete |
| 10 | Regression tests and Windows performance verification | Complete |

## Product Maturity

| Increment | Independently testable tasks and acceptance criteria | Dependencies and existing coverage |
| --- | --- | --- |
| 7.1 Intelligent Chess Coach | Delivered the offline workspace, position handoff and evidence categories. Next, verify beginner explanations for reviewed mistakes, add semantic parameters to evidence, then persist local conversations. | Existing legal move rendering, Stockfish results, offline explanation bridge, and LM Studio controls. |
| 7.2 Onboarding and Localization | The saved language applies to navigation, setup, lessons, board labels, openings, shared classifications, workspace preferences, Analysis Lab controls, offline Coach questions and board guidance, and shared move instructions. Next, translate the remaining analysis and game panels, settings and backend evidence. | Existing engine and preference settings. Backend coaching evidence translation depends on evidence parameters from 7.1. |
| 7.3 Analysis Calibration and Opening Knowledge | Twenty calibration cases cover openings, tactical middlegames, back-rank defense and endgames. The rook promotion that avoids stalemate is also an interactive lesson. Opening Trainer offers 35 legal lines with study plans and anchor recognition tests. Extend calibration coverage across skill levels. | Existing performance presets, saved review depth details, multi-engine verification, and shared lesson board. |
| 7.4 Data Management and Persistence | My Games supports confirmed transactional deletion. Settings supports full SQLite restoration on restart with a safety backup and transactional rollback. Next, add scheduled backups with retention, then cancellable PGN batches with progress and duplicate counts. | Backup export, inspection, selective recovery and saved review checkpoints are available. |
| 7.5 Testing and Reliability | Windows CI configuration builds Wails and runs Go tests, Go vet, and frontend tests. TypeScript runs as part of the frontend build. Next, verify the hosted run and add separate Stockfish integration and Windows launch checks. | Existing deterministic suites and opt-in real-engine tests. The local repository has no Git remote. |
| 7.6 Architecture and Performance | Record baseline search count, latency and memory for fixed positions and completed games. Use those measurements to choose and test one orchestration or caching improvement at a time. | Existing cancellation, cache, analysis profiles and battery controls. |
| 7.7 UI/UX Consistency | Analysis Lab keeps replay controls under the board and groups engine, moves, game review and comparison into selectable panels. Shared indicators cover Analysis Lab, saved reviews, Coach, completed offline games, training solution summaries and verified opening departures. Offline play now has opt-in provisional grades, shared history and cancellation when play needs the engine. Special moves and reduced motion have browser fixture coverage. | Shared board renderer and backend move classifications. |
| 7.8 Distribution Readiness | Document prerequisites and Windows troubleshooting, verify build version consistency, then test installer upgrades against disposable user data. Review engine redistribution and signing before packaging. | Existing Windows build. Linux support requires independent verification. |
