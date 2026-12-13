# Pawnix roadmap

## Product audit · 12 December 2026

**Implementation update · v7** — The scorecard below is the original baseline. See PROGRESS.md for the latest evidence. No perfect rating has been assigned.

| Item | Change delivered | Remaining verification or work |
| --- | --- | --- |
| 1 | Preserved-win grading and missed-mate lesson | Calibrate borderline and missing-WDL cases |
| 2 | Exercise hints for recaptures, pinned defenders and immediate mate threats | Longer tactical exchanges and quiet defensive priorities |
| 3 | Shared prior context for analyzed study prefixes and resumed games | Context for skipped plies and across restarts |
| 4 | Confidence gates for scores and practice, incomplete alternative checks stop before recording an attempt | Long-running profile and schedule reconciliation |
| 5 | Grading scale, approximation, expected points and accuracy distinguished | Further special-case calibration across models |
| 6 | Beginner cues, localized practice screens, consequence-based retry hints and a three-game PGN pack | Learner testing, localization of backend prose and adaptive progression |
| 7 | Decisive alternatives and incomplete sacrifice searches explained | Delayed refunds and comprehensive rejection reasons |
| 8 | Cold/warm review test and redundant single-root verification removed | Sustained profiling, queue latency and power measurements |
| 9 | Named compact navigation, one training destination, focused teaching arrow | Broader accessibility and theme testing |
| 10 | Verified local ZIP, checksum, setup guide and CI package step | Signing, clean-machine upgrade testing and image recognition |

### Evidence and scope

Working tree based on 84c90ec including local review, PGN, sync and UI edits. History reviewed through 015d1da (sync and Win%), 42e38fc (expected points), cd985b0 and 0690ccc (shared grades), 73e7e77 and 2fde050 (restore and deletion). PROJECT, AGENTS, ARCHITECTURE, ROADMAP and PROGRESS informed the checks. TASKS.md and DECISIONS.md were absent. The older completion labels below record delivery history. The assessments here cover this checkout and take precedence for release planning.

* Windows, Node 24.18, local Stockfish 19 and Patricia. Reproduce with CHESS_NEXUS_TEST_STOCKFISH and CHESS_NEXUS_TEST_PATRICIA set to local executables and `go test -count=1 -v ./...`. Initial sandbox denied local HTTP test connections. Rerun with loopback passed including mock sync, explicit offline Coach, real-engine analysis switching (0.58 s), review resume and reopening SQLite. Go vet passed. Real Lc0, DirectML, Maia and multi-engine consensus skipped. Syzygy test passed separately with CHESS_NEXUS_TEST_SYZYGY pointing to local KQvK tables. Frontend npm test passed 81/81 and npm run typecheck passed.
* Run TestStockfishClassificationAudit in internal/intelligence/classification_audit_test.go. Seeded opening, random-play and Opera positions, one thread, probe/verification targets 6/9 versus a second Stockfish process at depth 10, unrestricted then restricted. 333 roots, 331 equal-depth reference comparisons, 321 comparable cp accuracy samples, 4.64 percentage points mean absolute accuracy difference. 22 severe flags only on the reference side and one only on Pawnix's side. The reference uses ≥10 points while Pawnix excludes provisional grades and uses different boundaries. These are disagreements, not a measured error rate. 13 provisional, 109 Book, 87 Blunder, one Brilliant, no Miss. Position-only calls lack previous grades. Ordinary Win% bands were milder 46 times and harsher 65 times than WDL bands. No estimate of human win odds follows from either scale.
* TestStockfishCalibration in internal/intelligence/calibration_test.go used targets 12/18. Actual depths varied. After 1.d4 d5, Nf3 was Book twice despite c4 leading. After 1.e4 e5 2.Nf3 Nc6 3.Bc4 Nf6, Bxf7+ was Blunder at −509/−528 cp. Opera Game ply 31 Qb8+ was mate in two both times, Brilliant then Great. The test permits suppression for a decisive alternative. Capture the actual rejection reason before treating a change as a defect. In the extra-rook fixture Qe3 changed Good to Best as the principal move changed. In `8/k1P5/2K5/8/8/8/8/8 w - - 0 1`, c8=R was Best and c8=Q drew by stalemate and received Blunder both times. These samples support legal terminal handling, not all endgames.
* Code trace in internal/intelligence/{grade,expected_points,review}.go and internal/engine/engine_test.go shows White-relative storage, mover-relative loss, Black WDL reversal, equal-depth checks, same-root re-search including absent moves, and a shared approximate cp fallback when one WDL is missing. Forced precedes search. CP loss excludes tablebase and non-cp pairs. Win% v5 uses inclusive upper edges and a 0.005 Best tolerance. WDL uses strict upper edges and additional equivalence checks. The project brief and default model differ. Do not silently change saved scores.

### Priorities and acceptance gates

Order reflects teaching harm, exposure, dependencies and cost. S/M/L estimate implementation and test effort. Risk refers to regressions. P0 blocks a trustworthy grading claim. P1 addresses correctness or teaching, P2 improves validation and usability. None authorizes implementation.

1. **P0 · Preserve winning outcomes when mate is missed** (high impact, M, high risk, independent). After 1.f3 e5 2.g4, 2...Qh4# was Great and 2...Nc6 was Blunder at both targets, despite White scores −281 and −304 cp for Nc6. From that same root, fresh UCI ShowWDL, depth 18 searchmoves b8c6 gave Black +286 cp, 999/1/0, expected score 0.9995. Depth 14 MultiPV 2 twice found Qh4# and ...h5 +362, both 1000/0/0. Saturation hides mate distance. In grade.go winPercentGrade, losing a mate score with played fraction below .85 forces Blunder. Even ordinary logistic loss can be severe here. expected_points.go criticalMove also treats a Win% gap as critical without establishing that alternatives lose the win. Approve an outcome policy for both paths, separate tactical tags from severity and version cache semantics. Require Black and mirrored White tests preserving a clear win, losing the win, allowing mate and drawing by stalemate. Show the faster finish, avoid claiming a sole winning move, preserve real blunders and compare old/new counts before release.
2. **P1 · Rank useful observations first** (high, M, medium, independent). Run inspectAwareness(new Chess('6k1/8/8/3q4/3P1N2/2P5/8/6K1 w - - 0 1')) in frontend/src/chess/boardAwareness.ts. BoardAwarenessCoach.tsx takes index zero. Defended d4 scores 53 for hypothetical danger ahead of taking the queen on d5 at 51. Stockfish depth 14 MultiPV 2 gives Nxd5 +619 versus Kf2 −454. Switching only the turn and restricting ...Qxd4 gives cxd4 and −726 for Black. The prompt is literally possible but distracts from the decisive move. Check legal recaptures and pinned defenders before prioritizing danger. Pass when the first cue invites looking for a profitable capture without revealing the square, real checks still lead, and levels 1–4 remain engine-free in both orientations.
3. **P1 · Keep Miss context consistent** (high, M, high, after 1). internal/intelligence/game_review.go supplies prior non-provisional WinChance. review_history.go supplies moves and book state without prior grade. win_percent_test.go explicitly gets Miss versus Blunder for the same mate-to-equality evidence with and without prior loss .10. In grade.go ordinary losses through .20 return before the final Miss branch. Reuse verified previous evidence where available, distinguish unknown context and include it in study_analysis.go cache identity. Require identical outcomes for identical evidence across resumed review, Lab and saved games, plus absent/provisional prior and exact boundary tests. Cross-screen divergence is inferred from paths, not reproduced in a live session.
4. **P1 · Keep uncertain grades out of durable teaching decisions** (high, M, medium, independent). game_review.go excludes provisional blunders but adds any LossCP to precision. accuracy.go filters provisional moves. training.go checks material deterioration without an explicit confidence gate. Risk of uncertain samples influencing practice or metrics. Define eligibility once, show denominators and reverify before saving exercises. Inject changing probe/deep results and verify counts, checkpoints and assignments after reopening.
5. **P1 · Make model and evidence explicit** (high, M, high, after 1). grade.go and expected_points.go assign .20 Mistake in Win% versus Blunder in WDL bands. WDL special cases still consult winComparison. review.go uses WinChance for Brilliant. Separate intentional cross-model rules from unintended mixing, document both models and show active scale, approximation and evidence depth. Test both colors at .02/.05/.10/.20, bounds, missing WDL, saturation, mate and tablebase, with old reviews readable.
6. **P1 · Teach without coordinates offline** (high, M, low, after 2). internal/coach/local.go returns a prefix of facts before model selection. Level reaches the model request but does not rewrite that fallback. coach_test.go exposes SAN, depth and pawn score. Board awareness sets difficulty to basic throughout. Offer a piece-and-goal cue, optional highlight, response and retry before notation. Pass with LM Studio absent, distinct beginner and advanced output on identical evidence, no early answer and separate assisted versus independent retries. Verify learning on unseen positions with beginners before claiming improvement.
7. **P1 · Explain exceptional-grade changes** (medium, M, medium, after 5). sacrifice.go searches acceptance and refusal but measures investment over at most four continuation plies. Rating and experience adjust a score cutoff, not a learner model. review.go checks only the first two candidates. Log why a candidate failed and preserve alternative depth and PV. Test delayed refunds, ordinary recaptures, declined offers, promotions and Opera at repeated budgets. Require a reproducible reason for suppression and avoid naming motifs beyond verified geometry in sacrifice_motifs.go and style_metrics.go.
8. **P2 · Measure search amplification** (medium, M, medium, independent). review.go can issue probe, restricted probe, deep and restricted deep before sacrifice branches. analysis_engine.go performs unrestricted then joint verification. recommend.go also searches a baseline and combined roots. Instrument per-job searches, queue time, cancellation, cache hits and peak memory before sharing work. Require cold/warm fixed PGN traces, unchanged comparable evidence, no stale writes after navigation and no duplicate equivalent searches. Preserve unrestricted alternatives.
9. **P2 · Make the board the first readable task** (medium, S, low, independent). In archived 390 px capture the icon rail and controls leave approximately 236 px for the board. Settings and replay require discovery. Review frontend/src/chess/AnalysisLab.tsx, chess.css and navigation. Test named destinations, expandable secondary controls, one primary arrow and readable pending/verified states at 390/680/1440 px, flipped and promoted, keyboard, reduced motion, light and dark. Require no interception or clipping and a beginner able to locate Replay without instructions.
10. **P2 · Release and import validation** (medium, L, medium, after 8). wails.json, main.go, frontend/src and internal/storage. Existing development dependencies and test databases do not exercise clean installation. No screenshot-to-position workflow found in searched sources. Confirm scope before adding one. Require a clean offline install, upgrade and rollback on disposable data, plus accurate unsupported-feature disclosure. If approved later, test consented completed-game or training images with orientation and manual correction, reject uncertain positions, never capture live competitive play.

### Workflow assessment

“Fully functional” applies only to the named path under the tested conditions. A component test alone cannot certify an entire desktop workflow.

| Workflow | Status | Evidence and limits |
| --- | --- | --- |
| Analysis Lab → awareness → hints → flip → explicit replay → Mistake Replay route | Fully functional | Current production frontend passed .tools/awareness-smoke.cjs in headless Chrome with mocked Wails. No early engine call. Separate awareness_test.go used real Stockfish. Native end-to-end handoff still untested. |
| Board Awareness teaching | Partially implemented | Staged regions, piece and replay work. Static priority fails example 2. FEN handoff drops earlier repetition history. |
| Library, import, export, deletion, My Games | Functional with limitations | Storage validation, deduplication, pagination, reopen and deletion tests passed. File dialogs and large real libraries unverified. |
| Automatic public sync | Functional with limitations | Local archive, deduplication and 404 tests passed. No live account, service changes or long-running scheduling tested. |
| Position analysis, board, review, saved checkpoints | Functional with limitations | Real Stockfish, resume after DB reopen and saved review without engine passed. See 1–5 for inconsistent interpretations. Native drag, animation replay and promotion UI unverified. |
| Offline play | Functional with limitations | TestOfflinePlayWithStockfish and common-depth side checks passed. Fast human play with concurrent live grades unmeasured. |
| Opening recognition and practice | Functional with limitations | opening_index_test.go covers Najdorf, QGD transposition and deliberate no re-entry after departure. Legal en passant normalization and position indexing support transpositions. A later known position can differ from a continuous book line. Full repertoire UI session unverified. |
| Patricia and styled recommendations | Functional with limitations | Real switching and verification passed. recommend.go adds up to three legal proposals and retains a deeper baseline if joint search is shallow. rank_verified.go uses a 60 cp style gate and heuristic ranking. No measured proof of stronger attacking play. |
| Lc0, Maia, hardware acceleration and live consensus | Unverified | Real integration cases skipped. Do not infer playing strength from style names or network selection. |
| Offline Coach and optional LM Studio | Partially implemented | Verified facts work without a model. Loopback validation and mock selection passed. Level-specific offline instruction is weak. Real model quality unverified. |
| Mistake Replay, scheduling, personalized drills | Functional with limitations | Attempt history, assistance, mastery and reset tested. training.go examines up to eight eligible plies backwards. No retention or transfer study. |
| Lessons and puzzle curriculum | Unverified | Replay and hint tests do not establish completion, coverage or mastery of a course. |
| Profiles, dashboard and statistics | Functional with limitations | Player evidence persisted and was reused. Distinguish cp precision from volatility-weighted and harmonic accuracy. See 4. Dashboard reconciliation against a large library unverified. |
| Backup restore and rollback on fixtures | Fully functional | internal/storage/backup_restore_test.go verifies safety copy and incompatible-record rollback. No personal data restored. |
| Onboarding, settings and languages | Functional with limitations | Performance settings tests and orientation smoke passed. Full novice setup and three-language visual review unverified. |
| Screenshot recognition | Unverified | No image import or recognition path located, no real completed-game image run. Existing UI captures are not recognition tests. |
| Windows distribution | Partially implemented | Isolated npm run build then Wails 2.17.1 build -s with generated bindings produced amd64 Pawnix.exe. Reused installed dependencies because offline npm ci lacked Vite 8.4.0. No installer, signing or clean-machine validation performed. |

### Interaction, performance and architecture

Inspected archived renders .tools/arrow-redesign-visual/capture-390.png and .tools/expected-points-visual/classification-680.png separately from the current automated smoke. The narrow capture names both pieces and colors before SAN. Its amber bishop arrow tracks the diagonal and the secondary knight path bends correctly, though multiple arrows compete. In the flipped capture the pending marker sits beside the b5 pawn. Contrast is less clear for dark pieces on purple. The icon-only rail, repeated Lab heading and below-board actions compete for space. Against a professional review interaction standard, prioritize one visible decision, immediate replay and a named path back. No live competitor comparison or frame-rate measurement.

Direct Stockfish start position, one sample each, new game between presets, engine-reported time only. Battery Saver (1 thread, 32 MB, PV1, depth 14, 1 s cap) reached 14 in 102 ms and 43,275 nodes. Balanced (4 threads, 128 MB, PV3, depth 18, 5 s cap) reached 18 in 594 ms and 1,526,903 nodes. Both chose e4. Supports reduced work on this input only. Hash is a configured budget. Actual RAM, CPU/GPU utilization, watts, thermal throttling, SQLite latency, frontend frame time and target machine identity were not measured. Intelligence tests took 138.396 s and storage tests 0.925 s including setup. Neither is a user latency benchmark.

Retain the single-worker manager and SQLite. internal/engine/manager.go keeps 256 entries with binary, configuration, position command, lines and roots. engine_test.go exercises cancellation, replacement, crash recovery and ready handshake. AnalysisLab.tsx debounces 240 ms. study_analysis.go keys history and checks revision and task identity, excludes provisional writes but discards decode and save errors. Validate decoded payloads before reuse and surface nonfatal diagnostics. Test malformed or truncated cache entries and failed writes alongside item 8. game_review.go signatures use engine metadata, settings, algorithm version and content hash. No measured hit ratio, race-detector run, leak soak or independent security assurance. Local evidence selection and loopback-only configuration limit exposure. Keep public sync opt-in and training isolated from live competition.

### Scores out of ten

| Area | Score | Basis |
| --- | ---: | --- |
| Chess intelligence | 7 | Real sacrifice checks and alternative verification, shallow motif and threat ranking limits |
| Analysis correctness | 6 | Good perspective and terminal handling, misleading missed-mate severity and context dependence |
| Educational value | 5 | Graduated hints and independent attempt tracking, weak prioritization and transfer evidence |
| Beginner accessibility | 5 | Piece-color cues help, SAN-heavy fallback and hidden destinations hinder |
| UI/UX | 6 | Coherent board and replay, narrow layout and incomplete current visual coverage |
| Performance | 6 | Lower work in Saver, bounded cache, unmeasured multi-stage overhead |
| Reliability | 7 | Resume, rollback and cancellation tested, cache errors and stress gaps remain |
| Architecture | 7 | Reusable detector and workers, policy split across models and consumers |
| Feature completeness | 6 | Substantial offline workflows, partial adaptation and unverified image and network paths |
| Distribution readiness | 4 | Windows build passed with existing dependencies, clean provision and upgrade unproven |

## Historical delivery tracker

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


## History import follow-up

Reconcile live account totals against eligible public standard games. Check unusually large archive months, provider throttling and legacy records without source headers. Full import currently restarts its scan after interruption and retains committed games.

## Low-power devices

Measure native WebView2 cold starts and first visits to lazy-loaded routes. Before Android delivery, validate the native bridge, packaged assets, offline engine compatibility, lifecycle and memory on physical entry-level devices. Browser touch emulation covers only frontend behavior.

## Library thumbnails

Compare native WebView2 scroll frame times with the Chrome fixture using a real library of long games.

Check the full-page gallery with long names and saved classification lists at high native display scaling.

Verify the packaged worker on native WebView2 with a large local library and rapid filter changes.

## Player profile follow-up

Translate the optional technical report and its engine evidence. The simplified profile supports English, Romanian and Russian.

## Desktop layout follow-up

Check native WebView2 at 125% and 150% Windows scaling with long player names, populated review panels and keyboard navigation. Finish translating remaining English labels in older sections.

## Game review speed

Compare fast and configured modes across longer middlegames, endgames and tactical positions before considering a default change. Measure grade differences and time per half-move.

## Move previews

Verify hover behavior in native WebView2 across display scaling settings. Consider a keyboard or touch equivalent for users without a mouse. Keep unstructured text without reliable position data as plain notation.

## Training consolidation

Direct practice from Game Review is available. Include a native Windows check with two due exercises in release testing. Save a third decision, open it immediately and confirm the correct position and return to the daily plan.

The separate Board Awareness Coach and Mistake Replay pages were retired on 12 December 2026. Daily Training owns the existing exercise queue. Earlier references below and in the audit record historical behavior. The separate coach expansion plan is closed.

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
