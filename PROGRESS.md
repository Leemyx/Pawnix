# Pawnix progress

## 2026-12-13 — Public game history and source filters

Added explicit full-history import, progress, cancellation and separate source views. Passed Go tests including a fourth Chess.com archive, duplicate retries, clock comments, interrupted and canceled Lichess streams, legacy source recognition and external ID collisions. Passed vet, 87 frontend tests, TypeScript and Vite. Chrome with a simulated bridge checked filters, account defaults, repeat imports and persistence. No live accounts or user records were accessed.

## 2026-12-13 — Startup, drag and background work

Headless Chrome at 4× CPU slowdown with a simulated bridge, 1200 × 800 and move grading disabled showed 291 home elements instead of 769. First contentful paint was 1052 ms versus 1584 ms in individual runs. During 75 mouse moves from e2 to e4, layout count fell from 74 to 2 and script time from 296 to 120 ms. Both runs had one frame interval above 24 ms. The 390 × 844 touch simulation checked dragging, retained position, timed play and navigation. The unthrottled gallery test recorded no slow intervals and 578 ms to 40 board links, previously 380–404 ms in separate runs. Lazy loading can add first-visit latency.

Passed 87 frontend tests, type checking, Vite, Go tests, vet, Wails build and Windows archive verification. Chrome checks also covered profile previews, saved practice, fast review and pagination. These are fixture measurements, not guarantees for real hardware. No native mobile package was built.

## 2026-12-13 — Gallery rendering performance

At 1366 × 768 with 40 synthetic records, headless Chrome measured 3,827 thumbnail descendants before and 40 after. Over 90 scripted scroll intervals, 61 exceeded 24 ms before and 1 then 0 after. Pagination passed. These measurements exclude real library access and native WebView2. Passed 87 frontend tests, TypeScript, Vite, Go tests, vet, Wails and package verification.

## 2026-12-13 — Full-page gallery

All 40 results retain card layout. With 54 fixture games Chrome verified 40 boards, 14 on the next page, then 40 on return. Five columns fit at 1366 px and four at 1200 px. Passed 86 frontend tests, TypeScript, Vite, Go tests, vet, Wails and archive verification. Native WebView2 remains unverified.

## 2026-12-13 — Compact gallery

Raised the preview limit to 12 per page. A Chrome fixture verified four columns at 1366 px and two at 480 px, all 12 boards and last-move highlights. Passed 86 frontend tests, TypeScript, Vite, vet, Wails and archive verification.

## 2026-12-13 — My Games gallery

Three final boards now share the desktop row with details underneath. Checked Chrome fixtures at 1366 × 768 and 480 × 840. Passed 86 frontend tests, TypeScript, Vite, Go tests, vet, Wails and package verification. Native scaling remains unverified.

## 2026-12-13 — My Games final positions

Added final boards for the first three completed games per page. Passed 86 frontend tests, TypeScript, Vite, Go tests, vet, Wails and archive verification. Chrome with fixture games checked the three-board limit, highlights and final-position URL at 1366 and 480 pixels. Native WebView2 remains unverified.

## 2026-12-13 — Beginner profile

The profile presents one localized question and a position link when an example exists. Technical details remain collapsed. Passed 84 frontend tests, TypeScript, Vite, Go tests, vet, Wails and package verification. A Chrome fixture verified the collapsed report, example URL and hover previews. Native WebView2 remains unverified.

## 2026-12-13 — Desktop design refresh

Reworked navigation, overview, analysis, openings and offline setup. Updated shared controls, daily goals, library, settings and motion. Passed 84 frontend tests, TypeScript, Vite, Go tests, vet, Wails and Windows archive verification. A Chrome fixture checked eight layouts from 520 to 1366 CSS pixels wide, including collapsed navigation and board visibility on desktop. The 1366 × 768 overview fit without scrolling with two sample games. Native display scaling and populated long reports remain unverified.

## 2026-12-13 — Optional fast game review

Added a persistent speed choice next to game analysis and reanalysis. Configured engine settings remain the default. BenchmarkReviewSpeed with Stockfish 19 on the i5-12600HX, one iteration per mode on the same 12-ply opening, took 3.18 s fast and 12.06 s Balanced. This measures detector time only and does not establish equal accuracy or typical full-game timing.

Passed Go tests, vet, Stockfish checkpoint/resume integration, 84 frontend tests, TypeScript, Vite, Wails and package verification. Headless Chrome with a simulated bridge verified selection, reload persistence and the review request. Native end-to-end timing remains unverified.

## 2026-12-13 — Miniature move previews

Added hover previews to profile alternatives, analysis and offline histories, engine lines, comparisons, review, opening lines, teaching notation and revealed training lines. Passed 84 frontend tests, TypeScript, Vite, Go tests, vet, Wails build and Windows package verification. A Chrome pointer test with a local PGN and simulated bridge checked Nxe5, Nbd2, the following exd4, viewport bounds, pointer transparency and dismissal. Native WebView2 hover remains unverified.

## 2026-12-13 — Practice a saved decision immediately

Game Review now links to the exercise returned by the save operation. Opening it leaves the daily schedule intact. The confirmation, loading, failure and return controls support English, Romanian and Russian.

Passed Go tests and vet, targeted Stockfish 19 training integration, 82 frontend tests, TypeScript, Vite, Wails and Windows package verification. A headless Chrome check using a simulated Wails bridge covered a missing ID, promotion, hints, continuation and return to the plan. The full native click path remains unverified.

## 2026-12-12 — One training destination

Removed the standalone Mistake Replay and Board Awareness Coach pages, navigation entries, Lab shortcut, dedicated Wails continuation method, unused board highlights and assistance settings. Old bookmarks resolve to Daily Training. Saved positions, attempts, schedule, exercise hints and ordinary move replay remain available. No database migration or deletion was required.

After removal, the standard Go suite, go vet, 81 frontend tests, TypeScript, production build and Windows ZIP verification passed. Retired page tests were removed and remaining capture logic has focused regressions. Headless Chrome with Romanian Wails fixtures verified both legacy routes, desktop and compact navigation, a promotion retry, assisted solution and continuation. Earlier verification counts below refer to the previous build.

## 2026-12-12 — Training outcomes and Romanian practice

Reproduced six incorrect acceptances before the fix. The training comparator accepted a stalemate instead of a large advantage for either side, a losing line instead of a draw, missing answer and reference scores, and a directionless mate-zero score. Fixed the comparison and added validation of restricted roots before recording a result. Two decisive tablebase scores with the same outcome now compare by outcome. No changes to saved game grades, mastery intervals or the v7 review signature.

Daily Training and Mistake Replay now use localized controls, hints, attempt feedback and continuation practice in English, Romanian and Russian. Board and feedback appear side by side when space permits. Local chess rules detect immediate mate opportunities and hypothetical mate threats, and explain stalemate, insufficient material or a mating reply after an unsuccessful attempt. The original game move can trigger a specific first hint. Existing backend evidence and some profile text remain in English.

Added [three offline examples](tests/Antrenament-Pawnix.pgn) with a PGN import regression. The sample file is separate from the program archive and is never imported automatically. For manual review, play as Elev and inspect White's first move in game 1, White's second move in game 2 and Black's third move in game 3.

Verification passed on Windows. 130 top-level Go tests with no skips, 89 frontend tests, go vet, race tests for intelligence and storage, TypeScript, Vite, Wails amd64, ZIP extraction and SHA-256 verification. The real engine suite included Stockfish, Syzygy, Patricia, Lc0 CPU and DirectML, Maia and four-engine consensus. The 333-position audit produced 12 provisional grades. The main frontend bundle still triggers Vite's 500 kB warning.

Headless Chrome using local Wails fixtures verified the Romanian promotion sequence through stalemate feedback, hint, rook underpromotion, assisted result and continuation to mate. The solution remained hidden after the first attempt. Checked horizontal overflow and solution markers at widths 640, 900 and 1240. The separate English awareness smoke passed. This does not establish learner outcomes or replace native interactive testing.

## 2026-12-12 — Review reliability, teaching and Windows package

Version win-percent-v7 carries stable prior evidence into sequential study reviews, rejects invalid cache entries, clears stale grades on Stockfish revision changes and protects replacement requests from late cleanup. Excluded provisional grades from precision and practice. After this exposed a false provisional grade for Qe6 stalemate, legal terminal outcomes now override stale engine iteration history. Verified the original training save, duplicate save, alternative answer and replay workflow. Added decisive-alternative evidence for rejected sacrifices and skipped redundant verification when one proposed root already matches unrestricted Stockfish.

Board Awareness checks legal recaptures before suggesting material danger. Both colors of the queen fixture and the pinned-defender case passed. Beginner and Advanced offline explanations differ for a verified mating reply. The compact selector and direct Mistake Replay entry replace icon-only navigation at narrow widths. Visual teaching filters competing arrows.

Windows verification used 128 passing top-level Go tests, zero skips, including Stockfish, Syzygy KQvK, Patricia, Lc0 CPU and DirectML, Maia and multi-engine consensus. Go vet and race checks for engine, intelligence and storage passed. The 333-root comparison recorded 12 provisional grades and 4.64 percentage points mean absolute accuracy difference from the reference across 321 cp samples. The four-ply Fool's Mate fixture took 1.355 s cold and 12 ms warm, nine of nine cache hits with identical grades. This single run does not predict large-game latency.

All 84 frontend tests, TypeScript, Vite and Wails Windows amd64 production build passed. Vite flagged the main JS chunk above 500 kB. Local headless Chrome with Wails fixtures measured board widths of 300, 563 and 673 CSS pixels at 390, 680 and 1440 respectively, without horizontal overflow. The awareness handoff, hint progression, flip, explicit continuation and Replay route passed. The native window has a 640 px minimum.

scripts/package-windows.ps1 verified extracted file hashes and generated a ZIP checksum. A hidden launch of the extracted build with disposable LOCALAPPDATA and WebView2 data created a 110,592-byte SQLite file. The process reported responsive with about 78 MiB working set after six seconds, excluding WebView2 children. The hidden instance needed to be stopped after CloseMainWindow did not exit within four seconds. Normal interactive shutdown, clean-machine install, upgrade and signing remain unverified. No personal database was used. See ROADMAP.md for remaining educational, performance and feature limitations.

## 2026-12-12 — Preserved wins after a missed mate

Implemented approved audit item 1. Version win-percent-v6 invalidates incompatible analysis signatures. Reanalyze saved games for new grades. No game data migration. Common-depth mate versus winning cp lines now use the configured expected-point bands when backed by WDL and the winning cp cutoff, or by a winning tablebase result. The review includes a separate missed-mate distance and teaching note. A second winning line suppresses the critical-gap award. Accuracy remains Win%-based. Missing WDL without tablebase evidence retains the existing fallback and can still produce a severe grade.

Stockfish 19 at depths 12 and 18 after 1.f3 e5 2.g4 graded Nc6 Excellent (previously Blunder) and Qh4# Best (previously Great). White's back-rank Re8# also became Best. Independent MultiPV at depth 18 showed Kb2 +482 and Rb1 +461 cp for White. Both alternatives scored 1000/0/0. In the 333-root benchmark, Best changed 27→28, Great 13→12, Excellent 10→13, Good 18→17 and Inaccuracy 47→45. Blunders stayed at 87 and provisional results at 13. Counts are observations from these runs, not a general accuracy claim.

Passed go test -count=1 -v ./... with Stockfish, Patricia and KQvK Syzygy, focused offline Coach lesson test, go vet ./..., 82 frontend tests, npm run build (TypeScript and Vite), Wails Windows amd64 build -s -m using the freshly built assets, and git diff --check. Real Lc0, DirectML, Maia and consensus tests skipped. The desktop rendering of the new lesson was not manually inspected.

## 2026-12-11 — Board Awareness Coach, increment A

Added a separate practice board with legal move input, undo, reset and board rotation. **Practice board awareness** in Analysis Lab opens the displayed position in the coach, including positions reached through My Games or the FEN and PGN import tools. The coach occupies the former Mistake Replay sidebar entry. The replay route and saved exercise workflow remain accessible through the coach.

The strongest verified observation starts at a general cue. On request, it expands to a board region, the relevant piece and an explanation. Checks, legal captures, hypothetical captures by the opponent and uncovered pieces use local chess rules. The board marks focus only from level 3 if enabled. Assistance and highlighting preferences persist. Enabling level 5 adds an explicit Stockfish continuation request, with a bounded, cancellable search and legal replay. Hints 1–4 run without Stockfish or LM Studio.

Verification passed on Windows with `go test ./...` using Stockfish 19, `go vet ./...`, all 81 frontend tests, TypeScript checking and the Windows x64 Wails production build. A headless smoke test of the built frontend used local Wails fixtures to verify the Analysis Lab handoff, hint progression, orientation, explicit reveal and the Mistake Replay route. The Go continuation test separately used real Stockfish to verify a Black mate-in-one.

Increment A analyzes basic board cues and starts from a FEN snapshot. The imported position carries no earlier repetition history. Training difficulty and broader observations are next in increment B. Recognition, manual screen capture and adaptive statistics are scheduled in increments C–E.






## 2026-12-06 — Drawn PGN review

The Go PGN reader could return an unfinished outcome for a game terminated by 1/2-1/2. Completed-game review and the other PGN consumers now recover the recorded outcome after legal replay. Tests cover draws with and without a Result tag, unfinished movetext, misleading comments, and saving a Stockfish report for a previously imported draw. The full Go suite with Stockfish 19 and Syzygy, Go vet, 74 frontend tests, TypeScript checking and the Windows x64 Wails build passed.


## 2026-12-06 — Manual analysis for saved games

Analysis Lab lets players replay completed saved games before starting Stockfish review. Analyze game runs the full report once and uses the existing pause and checkpoint controls. After completion, moving through the game reads the saved grades immediately. Explicit Engine and Compare views still offer current-position analysis. The Go suite, Go vet, 74 frontend tests, TypeScript checking and the Windows x64 Wails build passed.


## 2026-12-06 — Automatic public game sync

Settings links one public Chess.com username and one public Lichess username. Linking validates the public profile and starts an initial import. Overview and My Games request an incremental refresh on entry, My Games shows sync status and counts, and a ten-minute background ticker runs while Pawnix is open. Imports reuse PGN validation and SQLite deduplication and retain provider IDs, players, ratings, timestamps and URLs. Existing reviews and imported games remain available after unlinking.

The first Chess.com sync reads up to three published monthly archives. The first Lichess sync reads up to 500 exports in a three-month window. Incremental Lichess requests overlap the completion cursor by a day because exports filter by creation time. An unusually long game that started before that window may require manual PGN import. Imported games appear as Awaiting analysis for an explicit Stockfish review. HTTP fixtures cover archive overlap, UUID deduplication, streamed NDJSON, malformed and empty input, 404 validation, 429 backoff and recovery, and the manual cooldown. The full Go suite with Stockfish 19 and Syzygy, Go vet, all 74 frontend tests, TypeScript checking and the Windows x64 Wails build passed.


## 2026-12-06 — Opening Book and live ECO identification

The embedded CC0 Lichess TSVs supply the openings. Their source form contains ECO, name and PGN. Legal PGN replay indexes each resulting EPD, including unnamed intermediate positions. A move's Win% sanity check controls its grade, while the first unlisted position closes Book eligibility for the rest of the game. Completed reviews and resumed checkpoints keep the last named opening in the game response and publish name changes on the corresponding moves. Analysis Lab shows the selected ply's ECO and full name through a local lookup that runs independently of Stockfish.

Regression cases cover all ten half-moves through Najdorf 5...a6, two move orders into the Queen's Gambit Declined, a grade that fails the Book sanity guard while its position stays in the catalogue, a novelty followed by a return to a known position, and the four standard first moves. Stockfish 19 verified both the standard moves and the full Najdorf prefix using the default classification settings. The full Go suite with local Stockfish and Syzygy, Go vet, all 74 frontend tests, TypeScript checking and the Windows x64 Wails build passed.


## 2026-12-06 — Win% classification v4

Audited Stockfish’s UCI parser and confirmed that Black-to-move centipawn, mate and WDL values are already normalized to White. Move classification now has an explicit mover-relative centipawn conversion, bounded mate distance, the published Win% curve and inclusive loss boundaries. Matching the preferred UCI yields zero loss. Full-game review carries opening eligibility and prior-ply loss forward. Verified sacrifice evidence takes priority over the Book badge, and likely Great evaluation flips get an independent child search. Per-move Win% accuracy and the existing per-side volatility/harmonic aggregation use the corrected loss.

Regression coverage includes the three requested first moves with local Stockfish, a verified Opera Game queen sacrifice, forced mate from both sides, opening re-entry, the child-search perspective and exact classification boundaries. The full Go suite passed with Stockfish 19, bundled KQvK Syzygy fixtures and loopback access for local HTTP fixtures. Go vet, 74 frontend tests, TypeScript and the Windows x64 Wails build passed.

Routine grading uses comparable same-root lines, with targeted child analysis for evaluation flips. Isolated reviews can reconstruct opening membership from supplied history, while confirmed prior-ply loss and loss-based book exit are available in full-game reviews. The mating-sacrifice guard checks whether another move was already decisive. The genuine sacrifice fixture is the Opera Game; a Greek Gift-specific calibration set remains open.


## 2026-12-06 — Kaneo piece theme

Kaneo is the default for profiles without a saved piece theme. Settings → General → Appearance switches between Kaneo and Chessnut, updates the board preview immediately and saves the choice in the existing WebView preferences. The twelve upstream Kaneo SVGs and the CC BY 4.0 notice are bundled in the app. [Kaneo source revision](https://github.com/Kadagaden/chess-pieces/tree/b035b0cc6a68e9fb99c872c8fe073c3ae3eba8a0/chess_kaneo)

The Go suite with Stockfish 19, Go vet, all 74 frontend tests, TypeScript checking and the Windows x64 Wails build passed. Headless Chrome verified both sets with external HTTPS blocked, including live theme switching, persistence after reload, drag-and-drop, move animation, the themed promotion dialog, underpromotion and resetting to Kaneo. The current classification fixture verified twelve badges, board rotation, history navigation and filtering at 390, 680 and 1440 pixels. Persistence was exercised with a browser reload using the same profile.

## 2026-12-06 — Expected Points v3 classification audit

- **Book and ordinary grades.** Stockfish's self-play loss could assign a serious label to a modest centipawn change. Pawnix now retains raw WDL evidence and asks the Lichess signed win-chance scale to corroborate negative grades in ordinary centipawn positions. Book still requires an indexed position and legal move, and a serious corroborated loss overrides it. The regression checks `1...Nc6` after `e4`, `d4`, `c4` and `Nf3`.
- **Best and Great.** Equal numeric scores with conflicting WDL no longer guarantee equivalence. Great's winning-chance branch requires centipawn corroboration when available. Deeper verification considers the whole legal root again before adding the played move to the new shortlist if necessary.
- **Brilliant and Missed Opportunity.** The legal sacrifice detector still checks acceptance, material retention, compensation and a bounded rejection search. The deeper root verification can find stronger alternatives before the sacrifice is awarded. A missed win requires a materially harmful outcome on the grading scales. Prior-move evidence changes the explanation alone, so standalone and full-game grading use the same rule.
- **Forced, mate and draw.** Forced still requires one legal move. Legal checkmate and stalemate outcomes override UCI estimates for terminal moves. Decisive tablebase values are handled separately from ordinary centipawns.
- **Cache and replay.** The v3 version changes the keys for individual grades and review checkpoints. Older completed badges and highlights are withheld until the user analyzes the game again. Saved aggregate statistics can still include older results until those games are reanalyzed. Existing board components, animations and preferences were preserved.

The independent-engine corpus samples the embedded opening dataset and uses fixed-seed legal continuations to cover both colors and later positions. The comparison uses separate unrestricted and played-move-restricted searches at depth 10. Named tactical, sacrifice, promotion, checkmate, stalemate, transposition and incomplete-output fixtures cover targeted cases. The corpus is an engine comparison, with no human adjudication of every disagreement. Its depth and simulated play limit what it establishes about practical difficulty. Additional work remains for larger tablebases, quiet sacrifices beyond the bounded continuation and reproducibility across thread counts and time-limited searches.

Lichess's published advice uses 0.10, 0.20 and 0.30 on a signed win-chance scale and separate rules for mate transitions. Pawnix uses the chance-loss thresholds as corroboration on comparable same-root centipawn scores, while keeping its own mate and special-grade rules. Chess.com describes a rating-dependent Expected Points model. Pawnix uses locally available Stockfish self-play estimates and a centipawn cross-check, so exact label parity with either service is outside this audit.

The Opera Game remains a verified sacrifice fixture at depth 12. The unrestricted depth-18 search found `Qc3` at +5.11 pawns, so the classifier can return Best for the played mate in two at that budget. The calibration test accepts this outcome only when a comparable deeper search demonstrates another decisive move.

To reproduce the audit, set `CHESS_NEXUS_TEST_STOCKFISH` to a local Stockfish binary and run `go test ./internal/intelligence -run 'TestStockfishClassificationAudit|TestStockfishCalibration|TestStockfishBrilliance' -v -count=1`.

Stockfish 19 covered 292 distinct roots and produced 291 comparable independent results. Corroboration reduced 25 raw WDL grades. At the severe threshold, 29 cases were flagged by the independent centipawn reference alone and two by Pawnix alone. These are disagreements between grading methods at different search depths. The full Go suite passed with Stockfish and KQvK Syzygy files. Go vet, all 72 frontend tests, TypeScript checking and the Windows x64 Wails build passed.

[Lichess advice](https://github.com/lichess-org/lila/blob/master/modules/tree/src/main/Advice.scala) · [Scalachess score model](https://github.com/lichess-org/scalachess/blob/master/core/src/main/scala/eval.scala) · [Chess.com classification documentation](https://support.chess.com/en/articles/8572705-how-are-moves-classified-what-is-a-blunder-or-brilliant-etc)

## 2026-12-06 — Game Review audit and UCI cancellation

The roadmap records ten modernization phases and their verification gates. Pawnix is the sole Git checkout. Removed three legacy ChessNexus executables from the local build directory. The existing SQLite data path still supports installed Pawnix libraries.

Canceling or superseding a move review during UCI preparation now finishes the readiness handshake before reusing the Stockfish process. The regression test cancels between `isready` and `readyok` and verifies that the acknowledgment is consumed and the canceled job sends no search command.

The complete Go suite passed with local Stockfish 19 after rerunning with loopback access for HTTP fixtures. Go vet, 72 frontend tests, TypeScript checking and the Windows x64 Wails build passed. Separate classification profiles, Lichess accuracy and external PGN calibration remain open.

## 2026-12-05 — Analysis Lab classification scheduling

Analysis Lab queues a classification for the displayed half-move when no grade has been loaded. It pauses position analysis while the grade is queued or running. The desktop bridge protects the move review from an overlapping position request, and a failed review displays the engine error beside the board. Browser fixtures verified the pending badge and its replacement by the final grade on the board and in history after playing a move. Go tests with Stockfish 19, Go vet, TypeScript and the Windows x64 Wails build passed.

## 2026-12-05 — Offline Expected Points classification

Pawnix now grades played moves from comparable Stockfish WDL estimates and records the expected-point loss, search depth, evidence and algorithm version. The classifier includes verified sacrifices, critical decisions, missed wins, single legal moves and a local Lichess opening index. Settings provide ordered expected-point thresholds, Fast, Balanced and Deep engine budgets, and Off, Minimal and Full badge animations.

Analysis Lab grades newly played moves after a short delay. Game Review shows counts by side and a filterable move timeline. My Games links saved highlights to the corresponding half-move. Play vs Engine can show provisional feedback beside the board. Opening Trainer identifies book moves already accepted by the exercise, and Training shows saved evidence after the solution is visible. SQLite schema 10 stores standalone reviews and preserves previously saved reports.

The Go suite passed with Stockfish 19, local Syzygy KQvK files, Patricia, Lc0 on CPU and DirectML, and Maia models. Go vet, all 72 frontend tests, TypeScript checking and the Wails Windows x64 production build passed. The Go fixtures exercise configurable thresholds, both score perspectives, incomplete output, forced moves, opening transpositions, sacrifice verification, cache isolation and cancellation. The Syzygy regression used a queen-versus-king win with a verified expected score of 1.000. Chrome fixtures at 390, 680 and 1440 pixels exercised all 12 badges, both board orientations, the review filter, library links, delayed live replies and training reveal rules. The browser also verified that a newly completed live grade animates once and the saved badge remains still when revisiting the move.

Remaining calibration includes quiet sacrifices beyond the tested continuation, larger Syzygy endgames, and broader coverage of defensive and tactical motifs. The search remains bounded by the configured time and depth. Below-target results are marked provisional or unclassified according to the available evidence.

## 2026-12-05 — Classification visibility follow-up

Analysis Lab can request a played-move review directly below the board. Opening Trainer shows the verified departure on a board, and Training can show the original classified move after the solution is revealed. The 70 frontend tests, targeted Go tests and Windows x64 build passed. Chrome verified the Training badge after reveal at 390, 680 and 1440 pixels.

## 2026-12-05 — Move classification indicators

Analysis Lab, move history and Coach reuse completed comparison reviews. The shared board opens evidence from a badge click or Alt+Enter on its destination square and replays a legal recommended continuation when available. Offline play adds an opt-in live review under Offline play settings. The opponent and requested hints take priority. History and the board use the same reviews, with dashed provisional badges until the completed game review is available.

Windows x64 Wails packaging reused the compiled TypeScript frontend and existing bindings. Go tests with Stockfish 19, Go vet and 70 frontend tests passed. The Battery Saver regression checks the depth and time limits passed to move review. Chrome fixture checks at 390, 680 and 1440 pixels covered both orientations, all supported badges, history navigation, castling, en passant, promotion, reduced motion and the evidence dialog. Delayed replies exercised pending and cancelled offline reviews and hidden training answers. Physical battery consumption and desktop WebView interaction were not measured.

## 2026-12-04 — Restore the full database

In **Settings → Storage**, inspect a backup, choose **Restore entire database**, and confirm. Close and reopen Pawnix to apply the restore. Startup saves a timestamped safety copy alongside the live database and restores the games, analyses, linked records and database settings in one transaction.

Full restore accepts the current SQLite schema. Separate import and review recovery remain available. Preferences held outside SQLite are independent of database backups.

Go tests with Stockfish 19, Go vet, all 69 frontend tests, TypeScript and the Windows x64 build passed. Storage tests exercised a disk-backed restore and rollback after a row failed a live constraint. Chrome verified the confirmation, cancellation, retry and startup messages with fixtures at 390, 680 and 1440 pixels.

## 2026-12-04 — Delete selected games

My Games can remove a single game or several selected games from the current page after confirmation. The confirmation warns about saved analysis and linked records. The app refreshes the filtered library after success and offers a retry when the operation fails.

SQLite removes the games, review reports, checkpoints, metrics and linked records atomically. A stale selection rolls back the transaction. Saved profiles that reference a deleted game are invalidated, and future imports and backup recovery cannot reuse deleted game IDs.

Go tests with Stockfish 19, Go vet, all 69 frontend tests, TypeScript and the Windows x64 Wails build passed. A fixture-backed Chrome check covered cancel, retry, single deletion, and bulk deletion at 390, 680 and 1440 pixels in Romanian, Russian and English respectively.

## 2026-12-04 — Windows CI

Added a GitHub Actions workflow for pushes and pull requests targeting `main` and for manual runs. It builds the Windows x64 application with Wails 2.17.1, including binding generation, a lockfile-based desktop frontend install, and TypeScript compilation. The build supplies the embedded frontend for the Go test and vet steps. Frontend tests run with Node.js 24.

Updated `AGENTS.md` to focus future increments on local storage, game management, engine analysis, and Windows reliability. The repository has no configured remote, so the hosted workflow still needs its first run.

Verified the complete build and test sequence on Windows from a Git archive with no generated bindings, built frontend, or installed JavaScript dependencies. The Wails build, Go tests without external engines, Go vet, and all 69 frontend tests passed.

## 2026-12-04 — Offline Coach localization

The Offline Coach renders its questions, legal board-state guidance, board controls and Stockfish evidence controls in English, Romanian and Russian. Shared move demonstrations translate piece names and special-move instructions while preserving SAN. Backend evidence and task errors retain their original text.

Chrome verified guided questions, replay of a fixture-backed Stockfish reply and language persistence after reload at 390, 680 and 1440 pixels. The frontend suite covers a Romanian underpromotion and a Russian en passant instruction.

Go tests with Stockfish 19, Go vet, 69 frontend tests, TypeScript and the Windows x64 Wails build passed. The build reused the existing Wails bindings.

## 2026-12-04 — Analysis Lab layout and localization

Analysis Lab keeps position navigation under the board. The side panel switches between engine, moves, saved-game review and comparison. An eligible saved game opens on review, while a free position opens on the engine. Hidden panels retain their existing analysis and review state while switching. Game and position actions are grouped in a disclosure below the board. At narrower widths the active panel follows the board in one column.

The panel selector, board toolbar, replay controls, game-tool actions and engine controls follow the saved language. Some board explanations, review evidence, comparison copy and backend messages still use English.

Chrome verified the layout at 390, 680 and 1440 pixels, including saved-review defaults, panel switching, replay, import dialog access and localized engine controls. Go tests with Stockfish 19, Go vet, 68 frontend tests, TypeScript and the Windows x64 Wails build passed.

## 2026-12-04 — Playing style and workspace settings localization

The global playing-style picker, appearance and offline play settings, and Brilliant detection settings now follow the saved English, Romanian or Russian interface language. Translated options submit the original style IDs, theme IDs and numeric preference values. The success message for saving analysis preferences renders in the active language.

Chrome verified language changes, stored playing style after reload, and the analysis preferences form with a fixture-backed save at 390, 680, and 1440 pixels.

Go tests with Stockfish 19, Go vet, 68 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Lessons and shared board accessibility localization

English, Romanian and Russian cover the nine lesson sections, lesson navigation, rules, exercise instructions and explanations, and the check, mate and stalemate quiz. Lesson rendering resolves message keys through the saved language. Board accessibility labels also follow that language for piece names, keyboard guidance, legal destinations, checks, and move highlights. The positions, answers, and coordinates retain their original chess data.

Chrome verified Settings language persistence, lesson navigation, the rook exercise and check/stalemate feedback at 390, 680, and 1440 pixels in each language. Go tests with Stockfish 19, Go vet, 68 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Localized repertoire review and move classifications

Opening Trainer localizes the first departure comparison, Stockfish review controls, evaluation loss and recommended line. Shared move classifications have localized names and explanations in badge tooltips, board accessibility labels, move history, saved reviews, training and Coach. Classification identifiers, Stockfish scores and move notation are preserved. Backend task errors continue to use their original messages.

Chrome verified the departure and classification on a fixture-backed game in all three languages at 390, 680, and 1440 pixels. The Go suite with Stockfish 19, Go vet, 68 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Localized opening catalog

All 35 built-in opening names and study plans are available in English, Romanian and Russian. The same catalog translation is displayed in the variation picker, recommendations, repertoire, and results. Catalog IDs, moves and recognition anchors are shared across languages. User-authored variation names are displayed as entered. The frontend suite checks translation coverage and verifies that translated lines keep their original chess data.

Chrome verified the catalog selector, an opening plan, and a saved repertoire entry after switching languages at 390, 680, and 1440 pixels. The Go suite with Stockfish 19, Go vet, 68 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Global language preference in lessons and opening practice

Settings → General → Appearance continues to save the interface language locally. English, Romanian and Russian now cover top-level page descriptions, shared exercise feedback, both promotion exercises, the promotion chooser, and the primary controls, practice feedback and results summaries in Opening Trainer. Practice feedback stores the move or message key so it can render in the active language without changing the chess notation.

Opening names and plans, older lesson instructions, and portions of other workspaces still use their existing English copy.

Chrome verified selection in Settings and persistence after reload, promotion feedback, and opening practice in all three languages at 390, 680, and 1440 pixels. The Go suite with Stockfish 19, Go vet, 67 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Promotion lesson and opening repertoire expansion

The promotion lesson adds a second exercise in which a rook promotion keeps a forced mate and a queen promotion immediately stalemates. It reuses the shared promotion picker, now labeled with piece names as well as notation, and existing retry feedback.

Opening Trainer adds 12 original study lines for a total of 35. The additions include the Petrov, Philidor, Queen's Gambit Accepted, Tarrasch Defense, Modern Benoni, and Accelerated Dragon. Each line includes a plan. Tests replay the whole catalog and check that opening detection identifies every line at its defining move.

Chrome headless verified all 35 catalog options, Petrov practice, a rejected queen promotion with stalemate feedback, a successful rook promotion, and lesson restart at widths of 390, 680, and 1440 pixels.

The Go suite with Stockfish 19, Go vet, 67 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, rook underpromotion

Two calibration cases compare promotions from the same endgame position. At reached depths 8 and 14, Stockfish 19 found mate in two after promoting to a rook and scored the immediate stalemate after promoting to a queen as a draw. The application classified the moves as Best and Missed Opportunity, respectively.

An independent replay confirmed that queen promotion is immediate stalemate and that the only reply to rook promotion is followed by checkmate. The Go suite with Stockfish 19, Go vet, 66 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, Black back-rank defense

Two calibration cases compare Black capturing the checking rook with retreating the king and exposing the defending rook. Stockfish 19 classified the capture Great at reached depths 12 and 18 and the retreat Blunder at reached depths 8 and 14.

The serial Go suite with Stockfish 19, Go vet, 66 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, winning-to-losing move grades

The shared classifier now reserves Missed Opportunity for a surrendered win within the defensible evaluation range. A move that drops below −160 centipawns from a winning alternative is a Blunder. The same floor applies when the best move forces mate and the played move leaves a clear centipawn disadvantage. Regression coverage includes both colors, the floor boundary, and the queen blunder in the two-budget Stockfish calibration.

The serial Go suite with Stockfish 19, Go vet, 66 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, queen safety in the middlegame

Two calibration cases share a middlegame position with an extra White rook. At reached depths 8 and 14, the queen retreat retained a White advantage of 660 and 806 centipawns and received Inaccuracy and Best. Advancing the queen exposed it to a knight capture and gave Black a 200 and 244 centipawn advantage. The classifier called the latter Missed Opportunity at both budgets, exposing a case where that label takes precedence over a swing to a clearly worse position.

The Opera Game calibration now accepts the expected mate in two with a Best grade when reached depth falls below the Brilliant requirement. The dedicated Brilliant integration test retains its strict verification assertion.

The serial Go suite with Stockfish 19, Go vet, 66 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, preserved winning advantage

The shared classifier labels a moderate centipawn loss as Inaccuracy when the mover retains a clear winning advantage. Deterministic tests cover both colors, the advantage floor, a larger loss, and a surrendered win. Stockfish 19 calibration gives the queen promotion Good at reached depth 8 and Inaccuracy at reached depth 14. The knight promotion and stalemate are Missed Opportunity at both budgets.

Go tests with Stockfish 19, Go vet, 66 frontend tests, TypeScript, and the Windows x64 Wails build passed.

## 2026-12-04 — Product Maturity 7.3, endgame calibration

The calibration set adds four legal endgame cases covering queen promotion, knight promotion that draws by insufficient material, stalemate, and king opposition. A direct Stockfish 19 check at depths 12 and 18 found mate in one instead of the stalemate move and preferred taking the opposition as Black at both depths. The queen promotion was preferred in the unrestricted search at depth 18.

At the two application budgets, the classifier marked both drawing moves as Missed Opportunity. It labeled the winning queen promotion Good at reached depth 8 and Mistake at reached depth 14, even though both evaluations still favored White substantially. Investigate how centipawn differences in already-winning positions affect labels before adjusting classification thresholds.

Go tests with Stockfish 19, Go vet, 66 frontend tests, TypeScript and the Windows x64 Wails build passed. The changes affect the calibration suite and documentation.

## 2026-12-03 — Product Maturity 7.3, saved review evidence

Completed-game review presents the move classification and replay actions first. The Analysis evidence panel shows actual search depths, saved targets when available, scores and variations. Assessments below the saved initial depth target are marked provisional. Older reports remain readable without target metadata.

Go tests with Stockfish, Go vet, 66 frontend tests and the Windows x64 Wails build passed. Chrome headless verified the evidence panel and provisional label at 390, 680 and 1440 pixels using a saved-review fixture.

## 2026-12-03 — Product Maturity 7.3, calibration baseline

Ten legal positions can now be run at two Stockfish depth budgets. The report records both scores, the reached depths and the classification. In the initial Stockfish 19 run, the quiet knight development lost 7 and 13 centipawns and stayed Excellent, while the premature bishop sacrifice lost 453 and 564 and stayed a Blunder. The Opera Game queen sacrifice remained Brilliant. Classification thresholds are unchanged.

Go tests with Stockfish, Go vet, 65 frontend tests and the Windows x64 Wails build passed. The calibration set is small and intended for regression checks and comparison of budgets.

## 2026-12-03 — Product Maturity 7.2, localized setup instructions

The setup wizard's prompts and coordinate lesson follow the selected language. Interpolated messages display the step number and the target square while preserving chess coordinates and engine profile identifiers. Embedded service forms still use their existing English copy.

Go tests with Stockfish, Go vet, 65 frontend tests and the Windows x64 Wails build passed. In Chrome headless, the wizard switched to Russian and Romanian, resumed in Romanian, accepted the requested square, and finished at 390, 680 and 1440 pixels.

## 2026-12-03 — Product Maturity 7.2, first-launch setup

New workspaces open a skippable setup wizard for language, experience, Stockfish, Chess.com username, PGN or Chess.com import, performance, LM Studio and a coordinate lesson. Existing preferences suppress automatic setup in returning workspaces. Progress is local and Settings → General can resume or restart setup.

Go tests with Stockfish, Go vet, 64 frontend tests and the Windows x64 Wails build passed. Chrome headless verified first launch, resuming after reload, skipping optional steps, reaching the offline lesson, finishing and restarting at 390, 680 and 1440 pixels. The optional service forms reuse existing integrations. This smoke test skipped their external calls. Wizard instructions and embedded lesson text are currently English.

## 2026-12-03 — Product Maturity 7.2, navigation localization

Settings → General saves English, Romanian or Russian on this device. The selected language applies to sidebar navigation, page titles, breadcrumbs and Settings categories. English is the fallback for unsupported language settings and missing messages. Page descriptions, coaching text and other controls remain in English.

Go tests with Stockfish, Go vet, 62 frontend tests and the Windows x64 Wails build passed. Chrome headless verified all three languages and persistence after reloading at 390, 680 and 1440 pixels. The frontend production build reports a bundle-size advisory.

## 2026-12-03 — Classification indicators in offline play and training

Completed offline matches can show the saved review's badge for the selected ply. Training shows the original move's badge alongside the explanation after the solution is revealed. Opening Trainer shows a badge for a checked departure matching the current game, move and position.

Go tests with Stockfish, Go vet, 60 frontend tests and the Windows x64 Wails build passed. Browser fixtures checked the offline board after resignation and the training reveal at 390, 680 and 1440 pixels. Opening departure badges were type-checked in the build. Live grading remains pending.

## 2026-12-03 — Reviewed moves in Coach

When opened from a saved review, Coach shows the original position's move classification and can demonstrate the saved reply. Playing a new move clears the original badge. Reset restores it. No new search is needed.

Go tests with Stockfish, Go vet, 60 frontend tests and the Windows x64 Wails build passed. Chrome headless checked the badge handoff, exploration and reset at 390, 680 and 1440 pixels.

## 2026-12-03 — Move classification indicators in game review

Analysis Lab puts a classification badge on the destination of the selected reviewed move and matching badges in history. The comparison panel reuses the same icon. Appearance settings persist visibility and animation preferences. The badge is an overlay and the destination square exposes the classification and explanation to keyboard and pointer users.

Go tests with Stockfish, Go vet, 60 frontend tests and the Windows x64 Wails build passed. A browser fixture checked ten classes, synchronized history navigation, badge size and board flipping at 390, 680 and 1440 pixels. Integration in other modes and opt-in live classification remain pending.

## 2026-12-03 — Product Maturity 7.1, coaching evidence categories

Coach now prioritizes tactical threats, plans and verified sacrifices by category. The detectors assign the categories as they identify the evidence. Existing callers still receive their evidence text. A regression test checks that Romanian wording and unrelated English chess terms do not affect selection.

Go tests with Stockfish, Go vet, 59 frontend tests and the Windows x64 Wails build passed.

## 2026-12-03 — Product Maturity 7.1, dedicated Coach

Coach opens an interactive practice board and answers three guided questions offline. Analysis Lab can pass completed Stockfish evidence or a saved review recommendation. After the learner tries the demonstrated move, Coach shows the verified reply when available. Verified comparison candidates can request the existing Offline Coach's plan from cached evidence. LM Studio configuration moved to Settings → Coach.

Go tests with Stockfish, Go vet, 59 frontend tests, TypeScript, and the Windows x64 Wails build passed. Chrome headless checked navigation, the guided reply and Settings at 390, 680 and 1440 pixels with a local bridge fixture. Position snapshots are session-local. Persistent conversations and typed backend coaching facts remain future tasks.

## 2026-12-03 — Opening Trainer catalog expansion

The catalog contains 23 lines, with 14 Black defenses and 9 White openings grouped separately. The trainer starts with Black and the Caro-Kann, changes board orientation when a catalog line from the other group is selected, and keeps recommendations within the chosen color. Existing repertoires and custom variations remain available. [Lichess opening names](https://github.com/lichess-org/chess-openings)

The Go suite with Stockfish 19, Go vet, 59 frontend tests, and Windows x64 build passed. Chrome headless verified both groups and color switching at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment A.15

The Training sidebar links to a single Lessons chapter. Its catalog groups nine lesson entries into board and rules, tactics, and openings and endgames. Each lesson opens inside the chapter and links back to the catalog. Existing lesson bookmarks still resolve.

The Go suite with Stockfish 19, Go vet, 59 frontend tests, and Windows x64 build passed. Chrome headless opened all nine entries and returned to the catalog at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment E.8

Backup recovery can copy saved analysis reports and their phase statistics for matching local games. The import preserves existing local analyses and reports when a game needs to be recovered first.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. Storage tests cover missing games, successful report recovery and repeated imports.

## 2026-12-03 — Increment E.7

After inspecting a backup, Settings → Storage can recover its game records into the current library. Recovery uses the existing fingerprints to skip duplicates, preserves the current annotations, and commits the imported rows together. Saved analyses, exercises, and settings remain part of the full backup file.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. Storage tests covered repeat recovery, a rejected live database, and rollback for an invalid game record. Chrome headless checked the recovery action and result at 390, 680, and 1440 pixels with a bridge fixture.

## 2026-12-03 — Increment E.6

Settings → Storage can inspect a backup read-only and show the number of games, saved reports and exercises. Inspection checks the supported schema range, required tables and SQLite integrity. This is a preview step for future restoration.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. The storage tests verify an unchanged backup, invalid files and missing tables. Chrome headless verified the summary at 390, 680, and 1440 pixels with a simulated file picker.

## 2026-12-03 — Increment E.5

Settings → Storage exports a dated SQLite backup of the local library, reviews, training and database settings. The output is staged before publication and the export requires an unused filename.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. The storage test reopened the backup and checked its integrity, existing file protection, and cancellation. Chrome headless verified the export action and success status with a simulated native dialog at three viewport widths.

## 2026-12-03 — Increment D.5

Statistics compares device-wide practice in the last 14 calendar days with the previous 14. It shows attempts with known assistance, independent and assisted solutions, and revealed answers. The comparison uses local day boundaries and leaves older unknown assistance in the lifetime totals.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. Storage checks covered cutoff times and unknown assistance. Chrome headless verified both periods at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment E.4

The shared board describes keyboard controls and includes legal captures, check and the previous move in its square labels. Read-only boards keep keyboard navigation and describe the available controls. The lesson board also highlights a king in check.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. Chrome headless played the rook mate using arrow keys and Enter, then checked the square labels and read-only interaction hint at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment A.14

Opening Principles teaches how a knight controls the center and how a developing bishop can attack along an open diagonal while clearing the path for castling. Both exercises work without imported games.

The Go suite with Stockfish 19, Go vet, 58 frontend tests, and Windows x64 build passed. Chrome headless verified both exercises, result arrows, and restart at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment A.13

Rook and Queen Endgames adds a queen checkmate exercise with a legal stalemate trap. The lesson board explains a stalemate attempt and allows a retry from the same position.

The Go suite with Stockfish 19, Go vet, 56 frontend tests, and Windows x64 build passed. Chrome headless verified stalemate feedback, the mating arrow, and restart at 390, 680, and 1440 pixels.

## 2026-12-03 — Increment A.12

King and Rook Mate teaches two one-move finishes on different board edges. The board marks the rook's checking line and the lesson explains how the learner's king covers the escape squares.

The Go suite with Stockfish 19, Go vet, 55 frontend tests, and Windows x64 build passed. The rules test verifies the unique mating move in each position. Chrome headless validated both solutions, arrows, advancement, and restart at 390, 680, and 1440 pixels. The pin and skewer exercises passed the same viewport checks for answers, arrows, and restart.

## 2026-12-03 — Increment C.7

Verified move reviews distinguish skewer geometry from a capture that remains legal after every reply to check. Offline Coach surfaces the confirmed capture as threat evidence.

The Go suite with Stockfish 19, Go vet, 54 frontend tests, and Windows x64 build passed. The geometry test covers a working skewer and the same alignment with a legal blocking move.

## 2026-12-03 — Increment C.6

Basic Tactics includes an offline skewer exercise. The learner checks the king with a rook and sees how every legal king reply exposes the queen behind it.

The Go suite with Stockfish 19, Go vet, 54 frontend tests, and Windows x64 build passed. The rules test verifies the queen capture after every legal reply.

## 2026-12-03 — Increment C.5

Stockfish-verified move explanations identify the squares of the attacking piece, the pinned piece, and its king. The wording explains the restriction on leaving the line, which also applies when a pinned piece can still move along it. Style scoring continues to count the motif once.

The Go suite with Stockfish 19, Go vet, 53 frontend tests, and Windows x64 build passed. A geometry test checks the explanation for a legal pin and its absence after an unrelated move.

## 2026-12-03 — Increment C.4

Basic Tactics includes an offline pin-to-the-king exercise. After the learner moves the bishop, an arrow marks the pinned knight and the lesson explains why moving it would expose its king.

The Go suite with Stockfish 19, Go vet, 53 frontend tests, and Windows x64 build passed. The rules test verifies that the knight has legal moves after a different bishop move and has none after the pin.

## 2026-12-03 — Increment A.11

Completed-game reviews replay the recommended Stockfish line and, when different, the line for the played move on a separate board. Playback uses saved SAN checked against the position before the move and follows the main board's orientation. Saved reviews support replay offline.

The Go suite with Stockfish 19, Go vet, 52 frontend tests, and Windows x64 build passed. Replay tests verify a single-move line, castling, and rejection of illegal or mismatched evidence.

## 2026-12-03 — Increment D.4

The Analysis filter under My Games → More filters can find games with saved reports, saved progress, older statistics, or no analysis. It combines with existing filters and applies before pagination.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. Storage tests combine each analysis state with search and result filters and verify that publishing a report removes the game from saved-progress results.

## 2026-12-03 — Increment D.3

My Games shows whether each completed game awaits analysis, has saved progress, has statistics from an older review, or has a saved report. The labels come from SQLite and work offline.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. The library test verifies all four states.

## 2026-12-03 — Increment D.2

Statistics shows full analysis coverage for the selected player and filters. It counts unfinished analyses with saved progress and links to the next game, prioritizing unfinished work and then newer games. Each game counts once even when it has saved progress under several settings.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. The storage test verifies filter scope and prioritization.

## 2026-12-03 — Increment E.3

The completed-game review panel shows how many half-moves it can resume under the current Stockfish settings. It offers Resume analysis for compatible progress. Offline Play waits for the player to resume a saved run.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. The resume integration verified that the progress endpoint reports the saved count after reopening and zero after publication.

## 2026-12-03 — Increment E.2

Completed-game analysis can pause and resume in Analysis Lab and Offline Play. Each verified half-move is saved in SQLite. Reopening the game with matching settings resumes at the next unfinished half-move. Changing the engine or verification settings starts a new analysis under those settings. Existing completed reports remain available during reanalysis.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. The integration test paused a four-move analysis after two half-moves, reopened SQLite, recreated the engine manager, then verified the remaining steps and checkpoint cleanup.

## 2026-12-03 — Increment E.1

Analysis Lab and Offline Play reopen completed reviews from SQLite without Stockfish. Schema v8 saves the report, engine settings, and phase statistics together. Earlier reviews keep their statistics and gain a report after a new successful analysis. Interrupted analyses still require a new run.

The Go suite with Stockfish 19, Go vet, 51 frontend tests, and Windows x64 build passed. The persistence test closes and reopens SQLite, checks that a failed replacement preserves the report, and loads the original move evidence without an engine.

## 2026-12-01 — Increment D.1

Statistics shows independent solutions, correct answers after help or a retry, and revealed solutions separately. SQLite schema v7 preserves earlier attempts with unknown assistance. Older reveals cannot be recovered from the previous data.

The Go suite with Stockfish 19, Go vet, 51 frontend tests and Windows x64 build passed. A schema v6 upgrade preserved earlier history and stored the new outcomes correctly. Chrome headless verified the breakdown at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment C.3

Basic Tactics offers a knight fork and back-rank mate on the shared lesson board. It shows the result and explains which pieces or squares make each tactic work.

The Go suite with Stockfish 19, Go vet, 51 frontend tests and Windows x64 build passed. The rules tests verify the queen capture is available after every legal reply to the fork and confirm checkmate in the second exercise. Chrome headless completed both lessons at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment C.2

Verified move explanations identify newly opened lines from an unmoved rook, bishop or queen to an opposing rook or queen. Evidence describes the geometry and the squares involved. Existing attacks and attacks by the piece that moved are excluded.

The Go suite with Stockfish 19, Go vet, 49 frontend tests and Windows x64 build passed. Geometry tests covered the new line, an existing attack and a direct attack by the moved piece.

## 2026-12-01 — Increment C.1

Verified move explanations identify back-rank checkmate when a rook or queen checks along the king’s home rank, the king’s own pieces block the inward squares, and no legal reply exists.

The Go suite with Stockfish 19, Go vet, 49 frontend tests and Windows x64 build passed. Geometry fixtures covered both colors and rejected positions with a legal escape or capture, and a Stockfish review confirmed the evidence reaches the coach.

## 2026-12-01 — Increment B.4

Mistake Replay and Daily Training can continue a solved or revealed exercise along its saved Stockfish line. Each opponent reply appears on the board and the learner plays the next move. This optional practice is available for complete legal lines with at least one later learner move. Scheduled scoring still uses the initial exercise.

The Go suite with Stockfish 19, Go vet, 49 frontend tests and Windows x64 build passed. Chrome headless verified two learner moves, a legal alternative, restart and unchanged attempt recording at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment B.3

Daily Training shows a weekly objective from the top priority in the saved Player Profile when it has evidence from at least two games. The objective includes a practice instruction and a link to an example when available. It follows the saved profile and may change after a profile refresh.

The Go suite with Stockfish 19, Go vet, 48 frontend tests and Windows x64 build passed. Chrome headless verified the objective, example link and insufficient-evidence behavior at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment B.2

Completed game analysis can save a selected mistake or missed opportunity as a Best exercise in Daily Training. Stockfish verifies that decision again from the stored PGN. The SQLite exercise queue deduplicates repeated saves and keeps prior review history.

The Go suite with Stockfish 19, Go vet, 48 frontend tests and Windows x64 build passed. The Stockfish integration covered targeted verification, duplicate saves, due review and invalid move indexes. Chrome headless verified saving the selected move and opening Daily Training.

## 2026-12-01 — Increment B.1

Completed game analysis lists up to five important moments selected from the existing Stockfish classifications. The list is shown in game order. Each entry opens the played position and its review evidence.

The Go suite with Stockfish 19, Go vet, 48 frontend tests and Windows x64 build passed. Chrome headless verified filtering and board navigation at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.10

Engine comparison and played-move reviews default to Offline Coach. This path uses the existing verified evidence and skips LM Studio and GPU-resource release. Advanced AI Coach is an explicit selection and retains the evidence fallback.

The Go suite with Stockfish 19, Go vet, 47 frontend tests and Windows x64 build passed. A local HTTP test verified that the offline mode made zero model requests and the advanced mode fell back when its configured model returned an error. Chrome headless verified both selectors and result modes with fixtures.

## 2026-12-01 — Increment A.9

Stockfish settings offer Battery Saver, Balanced and Maximum Performance. Selecting Battery Saver sets one thread, a one-second search budget and one line. Automatic engine selection uses Stockfish while the Battery Saver profile is active, and the analysis panel warns that short searches can miss deeper continuations. Legacy Quick and Deep configurations retain their saved numeric limits under the new profile names.

The Go suite with Stockfish 19, Go vet, 47 frontend tests and Windows x64 build passed. Chrome headless verified profile selection, saving and the analysis notice. Battery consumption was not measured.

## 2026-12-01 — Increment A.8

Training hints start with a legal board fact or a guidance prompt. Later hints name the piece and select it on the board. The original move may be replayed locally to check whether the opponent could legally capture the moved piece. Any hint still marks the attempt as assisted.

The Go suite with Stockfish 19, Go vet, 47 frontend tests and the Windows x64 build passed. Chrome headless verified all three hints and assisted submission at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.7

Analysis Lab opens the selected verified Stockfish continuation, or the top verified line by default, on a separate board. Learners step forward and back with the next move highlighted and explained. Playback keeps the original position and move history intact.

The Go suite with Stockfish 19, Go vet, 45 frontend tests and the Windows x64 build passed. Chrome headless verified forward and backward steps and the unchanged analysis position with a three-move fixture at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.6

Check, Mate & Stalemate asks learners to classify three positions. Chess.js verifies each answer. After a correct answer the board marks the checked king and any legal escape, and the lesson explains the result.

The Go suite with Stockfish 19, Go vet, 45 frontend tests and the Windows x64 build passed. Chrome headless verified incorrect answers, the escape marker, all three correct answers and restart at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.5

Special Moves practices castling on both sides, choosing a promotion piece, and capturing en passant. The shared MoveBoard applies each legal move and shows the resulting position.

The Go suite with Stockfish 19, Go vet, 44 frontend tests and the Windows x64 build passed. Chrome headless verified both castles, promotion to a knight and the en passant capture at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.4

More Piece Lessons adds two exercises each for knight, queen, king and pawn. The lessons show knight jumps, straight and diagonal queen moves, safe king moves, and pawn advances and captures. Switching lessons resets the exercise.

The Go suite with Stockfish 19, Go vet, 41 frontend tests and the Windows x64 build passed. Chrome headless completed all eight exercises at 390, 680 and 1440 pixels.

## 2026-12-01 — Increment A.3

Bishop Lesson teaches diagonal movement, square color, captures, and blocked paths. The rook and bishop lessons share the PieceLesson component and MoveBoard.

The Go suite with Stockfish 19, Go vet, 37 frontend tests, and the Windows x64 build passed. Chrome headless verified both bishop exercises and restart at 390, 680, and 1440 pixels.

## 2026-12-01 — Increment A.2

Rook Lesson adds three offline exercises under Training. Learners move a rook along a column and a row, then capture a knight in a position with a blocked path. The shared MoveBoard highlights legal destinations. Lessons advance when the requested move is played and can be restarted after completion. Progress is local to the open lesson.

The Go suite with Stockfish 19, Go vet, all 36 frontend tests, and the Wails Windows x64 build passed. Chrome headless checks covered legal alternatives, target highlights, captures, blocked squares, progression, and restart at widths of 390, 680, and 1440 pixels.

## 2026-12-01 — Increment A.1

Board Coordinates adds an offline beginner exercise under Training. Learners find a named square on the shared board, get feedback, and advance after a correct answer. They can flip the board or hide its edge labels. The current round lives in the open lesson and requires no imported game or engine.

The Go suite with Stockfish 19, Go vet, all 35 frontend tests, and the Wails Windows x64 build passed. Chrome headless checks covered wrong and correct guesses, board flipping, coordinate labels, and advancing at widths of 390, 680, and 1440 pixels.

## 2026-12-01 — Shared board arrow redesign

The board has separate layers for squares and highlights, the SVG arrows, and the pieces. Arrows use square-relative dimensions, an amber primary path and muted alternatives. Knight moves have rounded L-shaped routes. Coach previews, game reviews, exercise reveals and opening hints use the shared board renderer.

Reviewed browser screenshots at 390, 680 and 1440 pixels with both orientations, both piece colors, short moves, a long diagonal capture and simultaneous arrows. Verified pointer selection and dragging through the overlay. The Go suite with Stockfish 19, Go vet, all 35 frontend tests, and the Windows x64 build passed.

## 2026-12-01 — Visual Teaching refinement

Analysis Lab now keeps all returned MultiPV alternatives visible with Visual teaching enabled, even if style ranking produces a shorter shortlist. The green arrow and Best label identify the raw Stockfish leader. The instruction still focuses on one move, and teaching and regular engine arrows are thin, translucent and drawn beneath the pieces.

Stockfish 19 returned three starting-position candidates and one in a forced-move fixture. All 34 frontend tests and the Windows x64 build passed. Browser checks at 390, 680 and 1440 pixels confirmed three visible arrows, the preserved shortlist alternatives and the best move color.

## 2026-11-30 — Increment 6.1

Analysis Lab highlights the starting square in yellow and the destination in green for a Stockfish-verified recommendation. It shows a directional arrow and a piece-name instruction before the SAN. The instruction handles captures, en passant, castling, promotions, checks and mate. Knight arrows follow an L shape. The persistent teaching toggle is on by default, and guidance runs without LM Studio.

The Go suite with Stockfish 19, Go vet, 33 frontend tests and the Windows x64 build passed. Browser checks exercised board flips, candidate changes, delayed verification, stale cues and preference persistence at 390, 680 and 1440 pixels.

Guidance covers the first move of a verified line in Analysis Lab. Training, Game Review and AI Coach can reuse the cue and instruction components in later increments.

## 2026-11-30 — Settings follow-up

Settings now groups appearance and offline play, brilliance thresholds, engine limits, and storage. The app has three workspace themes and four board palettes, with saved coordinates and animation preferences. The optional offline premove stores one move and rechecks legality after Stockfish replies. Engine selectors use bounded values, while style budgets and weights use sliders.

Go tests with Stockfish 19, Go vet, 28 frontend tests, and the Windows x64 build passed. Browser smoke tests with controlled engine responses verified setting navigation, theme changes, the depth limit, algorithm form submission, and an offline premove. The next roadmap phase remains audit, performance, and distribution.

## 2026-11-30 — Phase 9

Overview now shows completed and reviewed game counts, recent games, daily progress and the next practice action. Statistics shows filtered results by color, Stockfish precision and blunder rates by phase, interactive imported Elo history, public rating snapshots, opening results, profile weaknesses and training activity. SQLite schema v6 saves side-and-phase summaries from full reviews.

Refined the graphite-purple workspace with responsive navigation, better focus outlines, consistent controls, clearer board and clock layouts, and visible training progress. Go tests with Stockfish 19, Go vet, 24 frontend tests and the Windows x64 build passed. Chrome headless checks with fixture data covered eight routes at widths of 390, 680 and 1440 pixels and exercised the rating chart keyboard controls and report filters.

Previously reviewed games need a new full review to populate the statistics. Opening results use the separate 40-game sample. PubAPI rating refresh was verified with HTTP fixtures, and a live public response confirmed the rating fields. The next phase covers audit, performance, cross-platform checks and distribution.

## 2026-11-30 — Phase 8

Play vs AI supports complete offline games against local Stockfish, five difficulty tiers, an adaptive opponent, both colors, untimed or increment clocks, and optional training hints. Completed games with moves are saved in My Games and analyzed automatically. A position can be replayed with a fresh clock without editing the saved game.

Opening Trainer includes 13 original lines, position-based detection with transpositions, recent personal win/draw/loss counts by color, experience-based suggestions, and interactive practice. Each side has a local repertoire that accepts custom PGN lines. Stockfish can grade a recorded first departure from a catalog line.

Verification covered both Stockfish colors and forced mates, clock accounting, adaptive tier bounds, PGN round-trips, legal opening lines, transpositions, and player-side statistics. The Go suite with Stockfish 19, Go vet, 22 frontend tests, and the Windows x64 production build passed.

Opening statistics use up to 40 completed standard games per player and the first 24 half-moves. An in-progress offline game pauses when leaving Play vs AI and lasts for the application session. The next phase is the dashboard, actual statistics, and visual refinement.

## 2026-11-30 — Phase 7

Mistake Replay now gives progressive hints, accepts legal alternatives verified by Stockfish, shows the continuation and available evidence, and supports offline replay from the exercise position. Daily Training prioritizes due exercises by style and adapts exercise selection to recorded mastery. Opening and endgame exercises use mistakes from completed games. SQLite schema v5 preserves attempts and adds scheduled reviews, mastery and daily and weekly progress.

The Go suite with Stockfish 19, go vet, 16 frontend tests and the Windows x64 production build passed. The Stockfish integration covered exercise generation, an alternative mate, rejection of stalemate and illegal input, and a forced replay reply. Storage tests covered review intervals, mastery, early retries and assisted attempts.

Exercise generation checks up to eight eligible half-moves per search. Older exercises enter the review queue without retroactive mastery. The next phase adds complete offline games against Stockfish and Opening Trainer.

## 2026-11-30 — Training side selection

Mistake Replay and Daily Training select the side from the saved Player Profile name, or the Chess.com username when no profile exists. The selector labels both colors with their players, supports a manual override and asks for a choice when the match is ambiguous or missing.

## 2026-11-30 — Live Qwen 3.5 9B verification

The loaded Qwen 3.5 9B model initially returned a selection Pawnix rejected, and the offline evidence appeared. The structured-selection request now disables thinking for Qwen 3.5. Two live explanations through the Pawnix backend used Stockfish 19 evidence and returned valid selections in 2.7 and 1.2 seconds for the reply and plan questions. These are single-run timings. [Qwen 3.5 model settings](https://lmstudio.ai/models/unsloth/qwen3.5-9b)

## 2026-11-30 — Phase 6

Analysis Lab asks focused questions about verified recommendations and played moves. The local coach supports the selected experience level, optional recurring training priorities, context size, temperature and response length. The application keeps all chess claims grounded in Stockfish and deterministic evidence.

The LM Studio CLI could not find a running service or valid app installation in the verification environment. The loopback API contract and offline responses were verified with local fixtures. The Go suite, go vet, 14 frontend tests and Windows x64 production build passed. The next milestone is Phase 7, Mistake Replay and adaptive training.

## 2026-11-30 — Phase 5

Player Profile analyzes one player's moves from up to 40 recent completed games. The SQLite snapshot stores frequencies, severity, evidence from the original games, confidence labels, up to three recurring training priorities and a 20-game comparison when enough data exists. Examples reopen the original decision in Analysis Lab. Refresh is cancelable and reuses matching per-game engine evidence.

The Go suite, go vet, 14 frontend tests and Windows x64 production build passed. A local Stockfish 19 test verified a missed mate, SQLite persistence after reopening and reuse on refresh.

Motifs depend on bounded Stockfish lines and board geometry. Short searches can miss deeper motifs. Clock coverage comes from completed PGNs with usable annotations. The next base-project milestone is Phase 6, expanding the LM Studio coach with personalized, verified context.

## 2026-11-30 — Phase 4

My Games imports recent completed standard games from Chess.com, walks older monthly archives as needed and deduplicates them in SQLite. The library filters by player color, date, result, PGN Elo and archive game type. Optional syncing runs every 12 hours while the desktop app is open.

Analysis Lab reviews every half-move in a saved completed game with Stockfish. It shows progress, supports cancellation, and provides a linked evaluation graph, move-by-move classifications, candidate continuations and a documented precision score.

Conditional requests, rate limiting, archive validation, database upgrades, filters and completed-game cancellation are covered by regression tests. A full four-ply checkmate fixture was reviewed with the local Stockfish 19 executable on Windows. The Go suite, go vet, 13 frontend tests and the Windows x64 production build passed. The PubAPI integration was verified with HTTP fixtures.

PGN-only games have no Chess.com time class, and missing Elo tags are excluded by rating filters. Review reports are session-local. Search uses individual FEN positions, so historical repetition beyond the root is not encoded in the engine request. The next milestone is Phase 5, player profiles and recurring weakness detection.

## 2026-11-30 — Navigation fix

Removed the duplicate React key shared by the page heading and training view. Verified repeated navigation between Daily Training, Mistake Replay and AI Coach in the Windows executable.

## 2026-11-30 — Multi-engine stage 10

All Go tests and 13 frontend tests passed. Go vet and race checks for the engine, intelligence, and coach packages passed. Windows x64 production build verified. The opt-in regression exercised local Stockfish, Patricia, Lc0, and Maia together and checked cancellation, verification depth, SAN and the evaluation-loss budget.

On the i5-12600HX, an engine-cold four-engine CPU comparison from the starting position took 984 ms. Thirty repeated comparisons of the same cached position averaged 0.95 ms per call. The fixture used probe depth 6 and verification depth 10. A live LM Studio model and actual Syzygy files were unavailable for this verification. The next base-project milestone remains completed-game import and full-game review.

## 2026-11-30 — Multi-engine stage 9

Mistake Replay and Daily Training create verified exercises from completed PGNs on the chosen side. The search checks up to eight eligible moves per request and supports general, attacking, defensive, tactical, and missed-brilliance exercises. SQLite schema v3 records exercises and legal attempts.

AI Coach configures optional loopback LM Studio explanations. In Analysis Lab's comparison, Explain uses the stored verified evidence. LM Studio selects evidence for the user's level, and the application renders only validated items. Verified explanations remain available without LM Studio. GPU engine processes release their allocations before a configured model request. The API contract was verified with a local HTTP fixture. A live LM Studio model was unavailable in the verification environment. [LM Studio structured output](https://lmstudio.ai/docs/developer/openai-compat/structured-output)

## 2026-11-30 — Multi-engine stage 8

Analysis Lab compares enabled engines, expands verified move evidence, previews recommendations on the board, and reviews a played move with its classification. The comparison supports all built-in styles, the objective loss budget and saved custom profiles. Stockfish settings expose the optional Syzygy folder.

Build and verification passed on Windows x64 with the Go suite, vet and 13 frontend tests. Comparative searches are cancelable, and changing the board position removes their results. The next stage connects completed-game training and local explanations.

## 2026-11-30 — Multi-engine stage 7

Added positional, tactical, brilliant, human-like, endgame and custom ranking. A bounded comparison merges legal roots from local engines and verifies the shortlist at a common Stockfish depth. Results include scores, source engines, SAN, evidence and the reached depth. Custom weights and objective loss budgets can be saved in SQLite. Stockfish can use a local Syzygy directory.

The score estimates use board geometry and verified continuations. They are heuristic and the five-root search can miss alternatives. The next stage exposes the comparison and preferences in Analysis Lab.

## 2026-11-30 — Multi-engine stage 6

Added Maia v1 to the Analysis Lab engine selector. Maia uses the local Lc0 executable, predicts one move with a one-node search, and shows that prediction separately from Stockfish scores. Settings persists the target Lichess rating and can resolve the matching installed weight automatically.

Verified the official models for ratings 1100, 1500, and 1900 on Windows with Lc0 v0.32.1, plus model discovery, invalid rating handling, and cache separation. The Go suite, vet, frontend tests, and Windows x64 build passed. The local UCI adapter supplies a single move prediction per position. Stage 7 adds the Human-like ranking profile and the broader consensus system. [Maia v1 release](https://github.com/CSSLab/maia-chess/releases/tag/v1.0)

## 2026-11-30 — Analysis Lab engine selection

Analysis Lab now selects the search engine independently of the playing style. Stockfish, Patricia and Lc0 are selectable. Automatic uses ready optional engines when the style calls for them and falls back to Stockfish. The last manual engine choice is remembered. Selecting a local optional engine enables it for the session without a trip to Settings.

Discovery includes the normal engine directories and the project's local development binaries. Lc0 can use the single network file next to its executable or in its weights folder. Multiple files require an explicit selection. The panel labels the selected engine's analysis separately from Stockfish-verified scores.

Patricia and Lc0 now show dashed board arrows alongside their local variations during Stockfish verification. The verified arrows are solid. A selected arrow follows the move when the verified order changes.

## 2026-11-30 — Global playing style

Added a playing-style selector in the workspace header. Automatic is the default, and manual choices persist across launches. Analysis Lab applies the selected style to verified Stockfish candidates without starting a second search. The result shows the style that was applied. Stage 8 still covers the full comparison interface.

The Stockfish panel in Analysis Lab also exposes the same selector. Both controls stay in sync and apply to the current position.

## 2026-11-30 — Multi-engine stage 5

Integrated optional Lc0 analysis with separate executable, weights and backend settings. In **Settings → Lc0 engine**, enable Lc0, select the executable and local weights, choose the matching backend, and click **Save & check**. The connection tests the loaded model before reporting ready.

Verified official Lc0 v0.32.1 Windows CPU BLAS and ONNX DirectML with the packaged `791556.pb.gz` network. DirectML required the official Microsoft DLL alongside the executable. The Lc0 release includes its GPL-3.0-or-later license. CUDA remains unverified. [Windows packages and compatibility](https://lczero.org/play/download/) · [Official release](https://github.com/LeelaChessZero/lc0/releases/tag/v0.32.1)

Tests cover network loading, missing and invalid weights, unsupported backends, cached MultiPV results and independent settings. The Windows x64 build, Go suite, vet and frontend tests passed. Lc0 candidates are available in the backend. Positional ranking and engine comparison are scheduled for stages 7 and 8. Stage 6 integrates Maia.

## 2026-11-30 — Multi-engine stage 4

Added Best, Aggressive, Hyper Aggressive, and Defensive recommendations for independent study positions. Stockfish verifies the candidate shortlist and filters objective loss. Patricia can supply attacking candidates. The Go API returns SAN, variations, source engines, score loss where comparable, and ranking evidence, including Stockfish's strongest reported reply for defensive moves.

Verified the four profiles with Stockfish 19 and Patricia 5.1, the objective filter for both colors and forced mates, and the Windows x64 production build. The profiles rank a bounded shortlist and use local positional heuristics. Analysis Lab presentation is scheduled for stage 8. The next stage integrates Lc0.

## 2026-11-30 — Multi-engine stage 3

Integrated the local Patricia 5.1 UCI adapter for attacking candidates. In **Settings → Patricia engine**, enable Patricia, choose the UCI executable or leave the path blank for automatic discovery, and select **Save & check**. Patricia is disabled by default. Its configuration is saved independently of Stockfish.

Tested the official Windows v3 executable (AVX2) after checking its release SHA-256. The binary ran offline with its embedded networks. Use the official v2 (SSE) executable on systems without AVX2. [Patricia 5.1 release](https://github.com/Adam-Kulju/Patricia/releases/tag/5.1) · [MIT license](https://raw.githubusercontent.com/Adam-Kulju/Patricia/5.1/LICENSE)

Verified `go test ./...` with both engines, `go vet ./...`, all 11 frontend tests, and the Windows x64 production build. An isolated desktop smoke test checked the default disabled state, activation with auto-detection, deactivation, and Stockfish analysis in Analysis Lab after Patricia was turned off.

Tests cover legal MultiPV lines, Black's mate score, cached searches, enable and disable, missing executables, and persistent settings. Patricia 5.1 ignores targeted root restrictions. Stockfish handles those searches and remains the objective verifier. Stage 4 adds Best, Aggressive, Hyper Aggressive, and Defensive recommendations.

## 2026-11-30 — Multi-engine stage 2

Added the Go move classifier, configurable Brilliance Score, and Stockfish verification of sacrifice acceptance and rejection. Completed-game review can generate an exercise from a missed brilliant move. The detector also recognizes a single strong defense, tracks centipawn losses, and evaluates mate transitions separately.

Verified `go test ./...` with Stockfish 19, `go vet ./...`, all 11 frontend tests, and the Windows x64 production build. Regression coverage includes the Opera Game sacrifice, a missed opportunity and its exercise, ordinary exchanges, unsound sacrifices, forced mates, defensive resources, and both score perspectives.

The detector uses a bounded search for immediate legal offers. Long-horizon sacrifices can escape detection. Analysis Lab presentation is scheduled for stage 8. The next development stage is Patricia integration.

## 2026-11-30 — Multi-engine stage 1

Added a shared Go analyzer contract and a reusable UCI adapter. Stockfish supports cancelable, root-restricted verification searches with independent depth and time limits. The cache separates unrestricted results from each root set and effective search configuration. The existing Analysis Lab workflow continues to use Stockfish.

Verified `go test ./...` with Stockfish 19, `go vet ./...`, all 11 frontend tests, and the Windows x64 production build. Tests cover targeted searches, cache isolation, cancellation, and a protocol fixture without MultiPV. Stockfish is the deployed adapter. The next stage adds deterministic Brilliant Move detection.

## 2026-11-30 — Phase 3

Analysis Lab now runs local Stockfish for the current FEN, including automatic analysis during move review. The engine returns three candidate moves by default with SAN variations, centipawn or mate scores, and board arrows. The evaluation bar switches the displayed score between White and Black. Stop keeps the last complete iteration and Cancel clears it. Position and configuration changes invalidate the displayed result.

Settings detects Stockfish on PATH and in local engine directories. To set it manually, extract the official Windows release, choose its executable under **Settings → Stockfish engine**, and click **Save & check**. Balanced defaults to 4 threads, 128 MiB, depth 18, and 5 seconds. Quick and Deep are available alongside manual overrides. Settings survive restart and up to 256 completed searches are cached for the current session. [Official Stockfish 19 release](https://github.com/official-stockfish/Stockfish/releases/tag/sf_19)

Verified with `go test ./...` against Stockfish 19, `go vet ./...`, `npm test`, and the Wails Windows x64 production build. The native smoke test used an isolated library and covered missing-engine setup, manual path configuration, profile changes, automatic analysis, stale-result removal, cached review, Start, Stop, Cancel, board flip, perspective switching, and a Black mate-in-one from imported FEN. Go tests also cover forced replies, settings after restart, engine crashes, and search and stop timeouts.

Position analysis uses the displayed FEN. The board continues to track repetition from the study history. Time-limited searches may return a depth below the configured target. Linux remains unverified.

Phase 4 adds completed-game Chess.com import and full-game analysis.

## 2026-11-29 — Phase 2

Analysis Lab now has a reusable board with click-to-move, pointer drag, legal destinations, promotion, SAN history, position navigation, rotation, undo, reset, and coordinate labels. It supports local PGN files and clipboard PGN, FEN import and clipboard export, and PGN file export. My Games stores imports in SQLite schema v2 and supports search, result filtering, and reopening. Imports skip duplicates and preserve the original PGN.

Verified with `go test ./...`, `go vet ./...`, `npm test` in `frontend`, and the Wails Windows x64 production build. The Windows desktop smoke test used a separate SQLite library. It covered both move gestures, move review, rotation and coordinates, undo and reset, promotion, checkmate, FEN import and export, PGN file and clipboard import, duplicate rejection, library search and filtering, saved-game reopening, and PGN export.

Game review follows the PGN mainline. Original comments and variations are retained for re-export. Automatic dead-position detection covers the library's insufficient-material cases. Imports accept standard chess, up to 500 games and 4 MiB per batch.

The next phase adds Stockfish UCI and engine-backed position analysis.

## 2026-11-29 — Phase 1

Implemented the Go and Wails desktop host, React navigation, and SQLite initialization with schema v1. Settings displays live database status and location. Windows stores the database at `%LOCALAPPDATA%\ChessNexus\chess-nexus.db`.

### Verification

- Windows 11 x64 environment with Git 2.54, Go 1.26.5, Node.js 24.18, npm 11.18, and WebView2 158.0.4370.45. The project-local Wails CLI is v2.17.1. SQLite is bundled through the Go driver.
- The TypeScript and Vite production build, `go test ./...`, and `go vet ./...` passed. Storage coverage includes first launch, persisted data after reopening, concurrent initialization, and rejection of blocked paths and newer schemas.
- The native end-to-end checks passed on Windows 11. Launch the release executable, confirm Overview and **Database ready**, then open the sidebar sections and verify their headings. Use **Open My Games** and **Storage settings** to verify both shortcuts. In Settings, confirm **Schema v1** and the actual database path. Resize the window below 760 pixels and verify the compact sidebar and readable Overview.

### Known issues and next phase

An incomplete npm install was recovered with `npm ci --no-audit --no-fund` in `frontend`. Native WebView2 launch was verified from the Windows desktop because the restricted command sandbox prevented native window creation. Linux verification remains pending.

Phase 2 adds the interactive board, chess rules, and local PGN/FEN import. Stockfish integration follows in Phase 3. The LM Studio CLI was detected locally and is reserved for the Phase 6 coach integration.

### Windows launch

```powershell
# Run from the repository root.
.\build\bin\Pawnix.exe
```

To install the pinned CLI into the project and rebuild from source, run the following in PowerShell from the repository root.

```powershell
$env:GOBIN = Join-Path $PWD '.tools'
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
.\.tools\wails.exe build -platform windows/amd64
.\build\bin\Pawnix.exe
```

### Overview artwork

Built-in imagegen created [knight.webp](frontend/src/assets/knight.webp), which is bundled in the executable.

> Create a wide, high-end editorial hero photograph for a graphite and indigo desktop chess app. A single glossy obsidian Staunton knight in three-quarter profile occupies the right third on a charcoal chessboard, with soft, sparse out-of-focus chess pieces in the far background. Indigo and periwinkle studio rim lighting define the knight, with deep violet shadows, subtle atmospheric haze, and a near-black lower edge. The left half is soft near-black negative space for application text. Cinematic low-angle composition, clean and restrained, strong silhouette, no text, logos, interface, or watermark. Landscape 3:2.
