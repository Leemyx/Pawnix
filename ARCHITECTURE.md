# Chess Nexus architecture

## Phase 1

- **Desktop host** — Wails v2.17.1 uses Windows WebView2 and embeds the production frontend in the Go executable. The checked-in module and npm lockfiles pin dependencies. Wails v2 has a maintained Windows build flow and does not require a C compiler on Windows.
- **Interface** — React and TypeScript provide the responsive shell. Vite builds the bundle and Tailwind CSS provides layout utilities alongside the application's own styles. Navigation uses URL fragments so every section works from the embedded asset server without a server-side router. Artwork is bundled locally.
- **Backend** — The main package wires desktop startup to `internal/storage`. The Wails bridge exposes storage status and keeps SQL behind the Go boundary. The frontend uses generated, typed bridge bindings.
- **Persistence** — `database/sql` with the pure-Go `modernc.org/sqlite` driver avoids CGO and an external SQLite installation. Windows stores data in `%LOCALAPPDATA%\ChessNexus\chess-nexus.db`. Startup applies embedded migrations and advances SQLite's `user_version` in one transaction. Initialization serializes concurrent writers, checks schema compatibility, and leaves existing files intact on error.
- **Offline** — The release embeds its scripts, styles, and image. Normal Phase 1 use only needs the executable, WebView2, and writable local application data.

## Phase 2

- **Chess rules** — chess.js 1.4.0 supplies legal moves, SAN, FEN, and PGN parsing. A study keeps its initial FEN, validated mainline, and a separate position cursor. Reviewing a position leaves the game intact. Playing a different move from the cursor branches the workspace. The rules layer also distinguishes claimable draws from automatic termination.
- **Reusable board** — The board receives pieces, orientation, highlights, and callbacks. It owns mouse and keyboard interaction and movement animation. Analysis Lab owns the study, move history, promotion choice, and import or export flow.
- **Game library** — Migration 2 adds the game table. The frontend validates each PGN mainline before sending the batch through the Wails bridge. Go stores the original notation and searchable metadata in one transaction. A SQLite uniqueness constraint uses a hash of the normalized initial position, UCI moves, result, and identifying tags. Formatting and annotations are excluded from the identity. Library search and result filtering use bound SQL parameters and paginated results.
- **Game deletion** — My Games confirms an explicit selection from the current page. One SQLite transaction checks the deletion count, removes dependent records, and invalidates a saved profile only when it references a deleted game. Profile writes verify that their source games still exist. PGN import and backup recovery allocate IDs above the largest deleted ID so old game links cannot open a replacement game.
- **Full database restore** — Settings validates and stages a standalone SQLite copy. Startup claims it before initializing engine settings, exports the current library to a timestamped safety backup, and copies the known tables and columns through an attached read-only database. One transaction replaces the data using the live schema's constraints. A failed import is rolled back and is not retried automatically. Restore preserves the game ID allocation floor. WebView preferences stored outside SQLite keep their current values.
- **Local artwork** — Chessnut pieces by Alexis Luengas are bundled from revision `2b8eaf14a31edad7e9deb53b1473e1d4857868a9`. The Apache 2.0 notices and chess.js BSD 2-Clause notice are available in Settings.

[chess.js](https://github.com/jhlywa/chess.js/tree/v1.4.0) · [FIDE draw rules](https://handbook.fide.com/chapter/E012023) · [Chessnut artwork and notices](https://github.com/LexLuengas/chessnut-pieces/tree/2b8eaf14a31edad7e9deb53b1473e1d4857868a9)

## Phase 3

- **Engine process** — A dedicated Go worker owns one local Stockfish process and serializes UCI commands. It waits for readiness after option changes, consumes `bestmove` after stopping, and retires the process if a handshake, search, or stop stalls. A new request replaces the previous job. Windows launches the engine without a console window.
- **Position analysis** — Each request uses the displayed FEN. The backend publishes complete MultiPV sets at a common depth and normalizes centipawn and mate scores to White. The frontend replays the UCI lines through chess.js for SAN. The board matches result snapshots to the requested position and configuration. The evaluation bar can switch the displayed score to Black's perspective.
- **Resources** — Quick uses depth 13, 2 threads, 64 MiB, and 1.5 seconds. Balanced defaults to depth 18, 4 threads, 128 MiB, and 5 seconds. Deep uses depth 24, 6 threads, 256 MiB, and 20 seconds. Each defaults to 3 lines and caps its preset threads at the available CPU count. Searches end at the first configured limit reached. Automatic analysis debounces navigation.
- **Settings and cache** — SQLite stores the engine path, profile, and overrides in the existing settings table. A bounded, in-memory cache holds up to 256 completed searches keyed by FEN, executable identity, and configuration. Stopped and canceled searches do not populate it. Stockfish is installed separately and analysis runs offline.

[Stockfish UCI protocol](https://github.com/official-stockfish/Stockfish/wiki/UCI-Protocol-and-Stockfish-Commands) · [Stockfish 19](https://github.com/official-stockfish/Stockfish/releases/tag/sf_19)

## Multi-engine stage 1

- **Engine contract** — Go analysis consumers request a FEN and optional legal UCI root moves through `engine.Analyzer`. They can override the configured depth or time for verification and cancel with a context. The request uses the existing worker, cache, and process lifecycle. A new request supersedes outstanding work on that engine. Analysis Lab continues using its existing asynchronous bridge.
- **UCI adapters** — Each adapter defines executable discovery, engine identification, and required UCI options. The process sends only advertised options, and engines without MultiPV return one line. Stockfish still requires Threads, Hash, and MultiPV. Targeted searches use `searchmoves`. The worker only publishes restricted results whose first move matches a requested root and keys the cache by that root set and the effective search limits. Engine-specific weights and dedicated protocols belong to their integration stages.

## Multi-engine stage 2

- **Move review** — The Go detector uses `corentings/chess/v2` v2.6.1 for legal moves, PGN and FEN, and SAN replay. Stockfish supplies the evaluations. The detector compares a MultiPV shortlist and the played move at a common depth, then searches promising offers and defensive resources more deeply. It handles forced mates separately from centipawn loss. A review of a completed PGN can return an exercise with the original FEN, played move, verified solution, and SAN continuation.
- **Sacrifice evidence** — A candidate must be near the top Stockfish move, hold an acceptable evaluation, and offer a legal capture of a non-pawn piece. An unmoved piece must become newly capturable. The strongest tested acceptance must leave a net material investment after up to four continuation plies. The detector tests up to sixteen alternatives to accepting, prioritizing checks, then captures. It withholds the label when a tested response refutes the offer or when another move already forces mate. By default, the alternative winning threshold is +250 centipawns from the mover's perspective, doubled when the candidate forces mate.
- **Brilliance score** — Verified offers start at 60, gain one point per 30 centipawns of committed material up to 24 points, and gain 16 points for forced mate or 8 for a forcing check by the mover in the verified continuation. The label requires `70 + 4 × experience + floor(max(0, rating − 1600) / 200)` points. Experience is a setting from 0 to 2. The score measures this heuristic evidence on a 0–100 scale. A zero indicates no qualifying verified offer. Quiet offers beyond the checked horizon can be missed.
- **Sources** — The implementation uses project-specific grading and scoring. Chess.com documentation and the GPL-3.0 Chess-Review calibration notes were consulted as references. The Go chess library uses the MIT license, with its notice included in Settings. [Chess.com classification](https://support.chess.com/en/articles/8572705-how-are-moves-classified-what-is-a-blunder-or-brilliant-etc) · [Chess-Review notes](https://github.com/T-Julsgaard/Chess-Review/blob/main/tools/calibration/BRILLIANT_MOVES.md) · [Go chess library license](https://github.com/CorentinGS/chess/blob/v2.6.1/LICENSE)

## Multi-engine stage 3

- **Patricia** — A separate instance of the existing UCI worker validates the Patricia identity and required options. It accepts Patricia's MultiPV field order and normalizes score perspective. Patricia 5.1 ignores `searchmoves`, so its adapter rejects restricted searches. Its MultiPV lines supply attacking candidates for later ranking. Stockfish supplies objective evaluations and restricted verification.
- **Setup and resources** — A separate SQLite settings entry stores enabled state, executable path, and resource limits. The default is disabled. The Balanced preset uses up to 2 threads, 64 MiB of hash, 3 lines, and a 1.5-second limit at depth 14. Disabling the engine cancels pending work and closes its process. The configured executable supplies the embedded networks and identifies the cached results along with its UCI name and search settings. Chess Nexus uses a separately installed CPU executable. [Patricia 5.1 release](https://github.com/Adam-Kulju/Patricia/releases/tag/5.1) · [MIT license](https://raw.githubusercontent.com/Adam-Kulju/Patricia/5.1/LICENSE)

## Multi-engine stage 4

- **Verification** — The Go recommender searches up to five distinct roots. Aggressive styles take up to three legal Patricia proposals and add Stockfish candidates. A single restricted Stockfish search compares the merged roots at a common depth. Shallower verification falls back to the unrestricted Stockfish result. Stylistic ranking follows a configurable 0–150 centipawn loss filter and preserves forced mates. Stockfish alone supplies the objective score.
- **Ranking** — Best uses Stockfish order. Aggressive weighs checks, attacks on the king zone, attacks by the moved piece on enemy pieces, restricted legal replies, and material offers. Hyper Aggressive increases the weight of threats and offers. Defensive penalizes available enemy checks, material captured and king-zone pressure in Stockfish's leading reply. These bounded heuristics use the verified continuation and geometric attacks. They can miss longer threats, and their scores are ordinal heuristics.

## Multi-engine stage 5

- **Lc0** — An optional UCI worker stores its executable, network, backend, and limits separately. The default backend is CPU BLAS. GPU backends are opt-in and must be advertised by the selected executable. The connection runs a depth-one probe because Lc0 can acknowledge readiness before loading weights. GPU processes exit after five idle seconds to release their allocations.
- **Cache** — Lc0 checks the configured weights before reusing a process. The session cache includes the network path, size, modification time, backend, executable identity, and search settings. Lc0 supplies positional candidates through the local analyzer contract. Stockfish remains the objective verifier. [Lc0 release](https://github.com/LeelaChessZero/lc0/releases/tag/v0.32.1) · [Engine parameters](https://lczero.org/play/configuration/flags/)

## Multi-engine stage 6

- **Maia** — A separate optional UCI worker uses the installed Lc0 executable with a Maia v1 rating model. Models cover Lichess target ratings from 1100 through 1900 in steps of 100. The adapter uses one node and one line for prediction. Cache identity includes the network and rating. Analysis Lab shows the predicted move separately from Stockfish evaluation. The UCI integration exposes one prediction per position. [Maia instructions](https://github.com/CSSLab/maia-chess#how-to-run-maia)
- **Model distribution** — Chess Nexus loads separately installed official weights. Test downloads remain in the ignored development directory. Maia's repository is GPL-3.0. The upstream discussion refers to upstream licenses for model redistribution. [Official release](https://github.com/CSSLab/maia-chess/releases/tag/v1.0) · [License discussion](https://github.com/CSSLab/maia-chess/issues/76)

## Multi-engine stage 7

- The comparison runs enabled engines sequentially, merges equal UCI roots, and retains proposal provenance. Up to five roots share a Stockfish search. A common objective filter precedes all style weights. Mate scores remain separate. Quiet positional and endgame scores use board features, while tactical evidence distinguishes verified lines from geometric motifs.
- Custom profiles store nine integer weights and a centipawn budget in SQLite. Stockfish can receive an optional local Syzygy directory. The weights are relative ranking heuristics.

## Multi-engine stage 9

- Training analyzes completed local PGNs through the same verifier, stores source game and ply in SQLite, and checks legal answers before counting attempts. The most recent eight eligible moves bound one exercise search.
- SQLite schema v5 adds append-only review events alongside existing attempts. The latest event provides the due date and mastery level. An incorrect move, hint-assisted solution or reveal resets the level and schedules a review in ten minutes. Unassisted successes advance to 1, 3, 7 and 14 days when the review is due. Attempts and scheduling updates share a transaction. Earlier exercises without a schedule are available for review.
- Training uses targeted Stockfish searches for alternative answers and compares centipawn and forced-mate scores separately. Offline replay validates the full move history from a saved exercise before asking Stockfish for a reply. Replay uses cancelable study tasks and does not alter mastery or attempt counts.
- Offline matches reuse the study board, game rules, PGN library and completed-game review. Stockfish play uses the existing single-process scheduler with per-request depth, time and MultiPV limits. Lower tiers choose among comparable legal lines within a centipawn-loss budget. The frontend uses a monotonic clock and rejects responses after the match or position changes.
- Premove is scoped to offline matches and stores one pending move in the active frontend match. Chess.js validates it against the board after the engine reply. Appearance, coordinates, animations and the premove toggle use validated desktop local storage preferences. The brilliance thresholds and player level are validated and persisted in SQLite. New study detectors take a snapshot of those preferences and retain the configured Stockfish verification rules.
- Opening Trainer uses an original catalog of 35 legal lines with study plans and matches imported games by board position, turn, castling and en passant rights. English, Romanian and Russian names and plans are presentation data keyed by the stable catalog ID. The statistics reuse the player profile's 40-game sample. Repertoire membership, user-authored lines and adaptive opponent tier live in desktop local storage. Completed games remain in SQLite.
- SQLite schema v6 records summary rows per completed game, side and phase after a full Stockfish review succeeds. A new review replaces the previous rows in one transaction. Precision combines saved quality sums and scored-move counts, while blunder rates use all reviewed moves. Earlier analyses gain summary rows when reviewed again.
- The Statistics read transaction scopes W/D/L, move evidence and imported Elo tags to one player and filter set. Rating history uses at most 60 dated observations per time class. Current ratings are fetched only on request via the shared serial PubAPI client, and the last successful snapshot is saved for offline reading. The app identifies the source and its independent affiliation status. [Chess.com PubAPI](https://support.chess.com/en/articles/9650547-what-is-the-pubapi-and-how-do-i-use-it)
- The optional coach calls LM Studio over loopback. It supplies server-held evidence and accepts only validated indexes into that evidence. Refused redirects, bounded requests, cancellation, and deterministic fallback preserve offline operation. GPU workers release their processes before requesting a model.

## Phase 4

- A separate PubAPI client reads the completed monthly archives over HTTPS. It validates archive paths, declines redirects, serializes sync requests, bounds its in-memory validator cache and honors HTTP 429 backoff. The local game library owns transactional PGN deduplication. Schema v4 records the archive time class and retains the original deduplication key. Rating filters read existing PGN Elo tags. [Chess.com Published Data API](https://www.chess.com/announcements/view/published-data-api)
- Completed-game review parses the saved PGN once, grades each legal half-move through the existing Stockfish verifier, and streams request-scoped progress. Review holds priority over automatic position searches. The UI drops canceled or superseded results. SQLite schema v8 saves the completed report, Stockfish settings, and phase metrics in one transaction. Analysis Lab and Offline Play can load the report without starting an engine. Earlier reviews retain their statistics and gain a report on the next successful analysis.
- SQLite schema v9 saves each verified half-move before advancing the progress indicator. Resuming uses the saved sequence when the game, detected Stockfish executable, engine settings, and verification options match. The detector recalculates phase metrics from the full sequence. Publishing a completed report removes the game's checkpoints in the same transaction.

## Phase 5

- The profile scans up to 40 completed local games by exact player name and determines the side from the library. It searches only that player's moves, comparing the played move against Stockfish's leading candidate under a common MultiPV search when the moves differ. Search targets depth 8–12, with a maximum of 600 ms per search. Decisions below depth 8 and positions with one legal move are excluded from rate denominators.
- Pattern detection is deterministic. It uses legal Stockfish lines and board geometry for material, tactics, development, king safety, and phase-aware grouping. The endgame threshold is 2,600 combined non-pawn material points, and opening positions otherwise run through move 12. Clock findings use the previous recorded clock for the same side. Broad phase categories follow recurring specific motifs in training priorities.
- SQLite stores one completed profile snapshot and its per-game evidence in the existing settings table. Refresh reuses matching game and side evidence under the same Stockfish executable fingerprint, options and configuration. The previous snapshot stays available while refresh runs. A profile example links to the saved position immediately before the analyzed move.

## Phase 6

- Analysis Lab routes guided questions through the same coach for Stockfish-verified candidates and played-move reviews. The bridge constructs the evidence from cached backend results and the legal continuations. Strategic notes describe measurable changes to development, central control and king pressure.
- The loopback LM Studio request includes the chosen focus and experience. When enabled, it includes just the saved profile's recurring priority labels and a relevant practice prompt. The model response is constrained to distinct indexes into the supplied evidence. The offline response uses the same evidence ordering and response length. Context size, temperature and reply length are persisted with the existing coach settings.

### Increment 6.1 — Visual Teaching

- Analysis Lab selects a completed Stockfish line or a verified comparison candidate for the current position, then resolves its UCI move against the board's legal moves. The instruction formats chess.js move facts. It does not call the coach or a model.
- Chessboard separates hit targets and highlights, the pointer-transparent SVG overlay, and the piece grid into explicit layers. The shared arrow renderer projects from board order in square units, rounds knight bends, and groups coincident paths such as promotion alternatives. The primary recommendation is amber and alternatives share muted blue. Analysis Lab retains the remaining MultiPV lines when a style produces a shortlist and colors the raw Stockfish leader independently of style order. The WebView retains the teaching toggle. The instruction explains one move at a time, and Show arrows controls arrow visibility in Analysis Lab.
- Analysis Lab and its coach preview, Game Review, Training, and Opening Trainer all use the shared board renderer. Game Review can show the best move from saved review results at the current position. Opening practice draws the hint only after the learner chooses Show move.
- The dedicated Coach uses the shared interactive board and teaching cues. Analysis Lab passes a position snapshot with a completed Stockfish line or a legal move from a saved review. Coach shows a continuation only while the learner follows the supplied line. A verified comparison candidate can also request its cached plan through the existing Offline Coach bridge. LM Studio setup lives in Settings → Coach.
- Review and comparison now tag coaching facts at the point where they detect an observation. The coach prioritizes threats, plans and sacrifices by category regardless of the wording. Existing comparison and training views still receive their evidence strings in the original format.
- The offline Coach renders guided questions and board-state explanations through the shared locale catalogs. Shared move instructions interpolate localized piece labels from legal moves and preserve SAN. Stockfish evidence text and task errors still come from the backend.
- Analysis Lab uses the saved review's classification only when its game, half-move and UCI match the displayed study. The shared indicator renders in the board's piece grid and in move history. It needs no engine search and its board placement follows the board orientation.
- The setup wizard stores experience and step progress in workspace preferences on the device. Existing browser preferences identify a returning workspace. Engine setup, performance, imports and LM Studio still use their existing persistence and validation paths.

### Analysis calibration

The calibration cases in `internal/intelligence/calibration_test.go` load legal FEN and PGN positions. The dataset includes the Opera Game, Fool's Mate, and short test positions. One middlegame position compares a safe queen retreat with an advance that leaves the queen open to capture. Its endgames cover queen promotion, knight promotion that draws by insufficient material, a stalemate trap, and king opposition. The default test suite checks legality. To measure on Windows, set `CHESS_NEXUS_TEST_STOCKFISH` to a local Stockfish 19 executable and run:

```powershell
go test ./internal/intelligence -run TestStockfishCalibration -count=1 -v
```

The run uses one thread, a 32 MiB hash, depth targets 8/12 and 14/18 for probing and verification, and time limits of 1.5 and 5 seconds per corresponding search. The report records reached depth and White-perspective scores for the played and preferred moves. Mate scores use their own scale. Tests pin the classification for selected forced mates. The Opera Game calibration accepts Best with the expected mate in two if the search finishes below the Brilliant depth requirement. The dedicated brilliance integration test still requires verified Brilliant. For the remaining cases, the logged results help compare search settings. This small set cannot establish general-purpose classification thresholds.

Completed-game review summarizes the move and its replay actions first. Analysis evidence expands to show evaluation scores, continuations and the reached search depths. Saved initial and targeted verification depths appear when present. A reached depth below the saved initial target is labeled provisional.

For two centipawn scores, the shared classifier labels a loss of 111–215 centipawns Inaccuracy when the move retains at least 500 centipawns of advantage for the mover and meets any higher configured winning threshold. The review still records the raw loss for evidence and downstream metrics.

When a winning alternative exists and the played move leaves the mover below −160 centipawns, the shared classifier reports Blunder. The rule also covers abandoning a forced mate for a clearly unfavorable centipawn score. A move that gives up the win while remaining within the defensible range can receive Missed Opportunity.

## Boundaries for later phases

- Analysis Lab tracks the selected engine and its request ID together. Switching the position or engine cancels the prior search and verification. Stockfish compares the optional engine's root proposals together with its own leading move. Local variation rows and provisional dashed arrows appear together. The verified lines drive the evaluation bar and replace the provisional arrows with solid arrows.
- The global playing-style preference is stored in the desktop WebView. Analysis Lab ranks each completed Stockfish snapshot with the selected style while the evaluation bar keeps the original objective score. Automatic selects Defensive in check, Aggressive when the top move is a check with at least 75 centipawns of advantage, and Best otherwise.

- Keep chess rules, notation parsing, and game validation independent of Wails, database access, and engine processes.
- Stockfish remains the authoritative analysis engine. Persist the engine version and settings with future durable evaluations.
- Keep imported PGN as data. Online integration remains restricted to completed games.
- Use LM Studio exclusively for local LLM integration. The coach consumes verified analysis and produces explanations and personalized coaching. Give it loopback connectivity by default and keep it separate from evaluation, command execution, and persistence.
- Add reports, training, and statistics as separate domains backed by versioned migrations after their data contracts are defined.

## Dependencies and risks

- Build on Windows 11 with Go 1.26+, Node.js 22.12+ or 24 LTS, npm, and the matching Wails v2 CLI. An initial dependency download requires registry access.
- WebView2 is a runtime dependency. Verify it on each Windows machine used for distribution. Linux has a different WebKit toolchain and is a later verification target.
- Every new schema change needs a migration and upgrade coverage. Database export uses a staged SQLite snapshot and publishes it under an unused filename. [SQLite VACUUM INTO](https://www.sqlite.org/lang_vacuum.html#vacuum_with_an_into_clause)

[Wails release](https://github.com/wailsapp/wails/releases/tag/v2.17.1) · [Wails Windows requirements](https://v2.wails.io/docs/gettingstarted/installation/) · [SQLite driver](https://pkg.go.dev/modernc.org/sqlite) · [Vite requirements](https://vite.dev/guide/)
