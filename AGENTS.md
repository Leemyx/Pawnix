# Advanced Move Classification & Animated Visual Feedback

Implement a production-quality, fully offline move classification system inspired by Chess.com Game Review and Classification V2.

## 1. Project integration

Before implementation, inspect AGENTS.md, PROJECT.md, ARCHITECTURE.md, ROADMAP.md, PROGRESS.md and the existing source code.

Reuse the existing Go backend, Wails bindings, React/TypeScript components, SQLite database and Stockfish integration.

Improve existing classification features instead of duplicating them. Preserve all current functionality and avoid unrelated refactoring.

## 2. Supported classifications

Implement all of the following:

- BRILLIANT (!!)
- GREAT (!)
- BEST (★)
- EXCELLENT (✓)
- GOOD (✓)
- BOOK (book icon)
- INACCURACY (?!)
- MISTAKE (?)
- MISS (×)
- BLUNDER (??)
- FORCED (→)
- UNCLASSIFIED (pending or insufficient analysis)

Create one centralized classification engine shared by the entire application.

## 3. Expected Points algorithm

Do not rely exclusively on centipawn loss.

Use Stockfish with UCI_ShowWDL enabled to obtain win, draw and loss estimates.

Calculate:

ExpectedScore = (W + 0.5 × D) / 1000

ExpectedPointsLoss = clamp(BestExpectedScore − PlayedExpectedScore, 0, 1)

Evaluate the best move and the played move from the same root position, using comparable search settings and the perspective of the player making the move.

If the played move is absent from MultiPV results, evaluate it using UCI searchmoves.

Use these initial classification thresholds:

- Best: confirmed top move or genuinely equivalent evaluation.
- Excellent: loss below 0.02.
- Good: loss from 0.02 to below 0.05.
- Inaccuracy: loss from 0.05 to below 0.10.
- Mistake: loss from 0.10 to below 0.20.
- Blunder: loss of 0.20 or greater.

Keep thresholds configurable and versioned.

Correctly handle mate scores, tablebase results, draws, terminal positions, evaluation bounds, evaluation perspective and saturated WDL values.

If WDL is unavailable, use a documented evaluation-to-expected-score fallback. Mark it as approximate.

Never treat Stockfish self-play WDL estimates as exact human winning probabilities.

## 4. Advanced Brilliant Move detection

Implement a dedicated tactical sacrifice detector.

A move qualifies as Brilliant only when:

- It is objectively best or nearly best.
- It involves a genuine, meaningful material sacrifice.
- The sacrifice provides sufficient tactical or positional compensation.
- The resulting position remains objectively acceptable.
- The player was not already overwhelmingly winning regardless of the move.
- The classification survives deeper engine verification.

Use legal captures, material balance, opponent responses, principal variations and tactical continuation analysis.

Distinguish genuine sacrifices from:

- Ordinary exchanges.
- Temporary material losses with immediate recapture.
- Free captures.
- Already inevitable victories.
- Unsound sacrifices.
- Shallow-search evaluation errors.

Recognize tactical compensation involving mating combinations, deflections, decoys, interference, discovered attacks, clearance tactics and promotions.

Do not award Brilliant merely because a piece becomes attacked.

Return evidence explaining why the sacrifice works.

## 5. Special classifications

**Great Move**

Detect critical moves that preserve a winning advantage, save a difficult position, or represent the only objectively acceptable option among multiple legal moves.

Compare alternative candidates using MultiPV and verify significant differences through deeper analysis.

Do not classify a position with only one legal move as Great merely because it is forced.

**Book Move**

Use an offline opening database derived from the CC0 lichess-org/chess-openings dataset.

Index legal positions and corresponding opening moves, including transpositions.

Display the opening name and ECO code when available.

Do not classify an arbitrary early-game move as Book.

Do not let book membership conceal a confirmed serious tactical mistake.

**Miss**

Detect missed opportunities after an opponent's mistake, particularly when a winning opportunity was available but the played move failed to preserve it.

Distinguish missed opportunities from ordinary mistakes and blunders.

**Forced**

Use this classification when exactly one legal move exists. Do not confuse a forced move with the only good move among multiple legal alternatives.

Define and test deterministic precedence between all classifications. Avoid contradictory labels and retain secondary tactical tags separately.

## 6. Adaptive analysis pipeline

Implement three configurable analysis profiles:

- Fast: depth approximately 12–15.
- Balanced: depth approximately 16–20.
- Deep: depth approximately 22–26.

Treat these depths as targets rather than mandatory blocking requirements.

Perform additional verification only for:

- Potential Brilliant moves.
- Potential Great moves.
- Potential missed opportunities.
- Unstable evaluations.
- Mate transitions.
- Classifications close to a threshold.

Use MultiPV selectively, typically 2–4 candidate moves.

Use asynchronous analysis, cancellation, debouncing, engine queues and SQLite caching.

Cache by position and history, played move, engine version, engine settings, analysis budget and classification algorithm version.

Never restart Stockfish unnecessarily or allow stale analysis responses to overwrite newer positions.

Optimize for hardware with 24 GB RAM and an Intel Core i5-12600HX. Keep resource consumption configurable.

## 7. Global visual feedback

Display move classifications consistently wherever the user makes or reviews moves:

- Analysis Lab.
- Game Review.
- My Games.
- Play vs Engine.
- Opening Practice.
- Training and puzzles, where appropriate.
- Other existing chessboard-based sections.

Create reusable UI components:

- MoveClassificationBadge
- BoardMoveIndicator
- MoveFeedbackToast
- ClassifiedMoveList
- MoveExplanationPanel
- ClassificationSummary

Place a compact circular classification icon near the upper-right corner of the destination square.

Show the classification in the move history, evaluation panel and game summary.

Optionally display a compact feedback notification next to the chessboard.

Ensure correct positioning for both board orientations, resizing and promotion moves.

Never obscure the piece, intercept board interactions or disrupt drag-and-drop.

During exercises, respect training rules and do not reveal solutions prematurely.

## 8. Premium visual design

Use original SVG icons and centralized design tokens.

Suggested palette:

- Brilliant: #1BAAA6
- Great: #478AC6
- Best: #83AE51
- Excellent: #779C50
- Good: #97A976
- Book: #B7956D
- Inaccuracy: #D7BD43
- Mistake: #E58D39
- Miss: #CE626F
- Blunder: #D74C4C
- Forced: #89929E

Maintain a sophisticated, minimal and consistent design compatible with existing light and dark themes.

Avoid excessive gradients, oversized notifications, excessive transparency and distracting effects.

Use icons and labels in addition to colors for accessibility.

## 9. Classification-specific animations

Create smooth, lightweight animations using CSS transforms and opacity. Reuse existing animation libraries if already installed.

- Brilliant: animated badge reveal, subtle turquoise glow and a short expanding ring.
- Great: blue pulse and smooth scale-in.
- Best: green star reveal.
- Excellent: animated checkmark.
- Good: subtle fade-in.
- Book: small book icon reveal.
- Inaccuracy: yellow pulse.
- Mistake: brief orange highlight.
- Miss: muted pink indicator with a subtle fade.
- Blunder: short red pulse and optional gentle shake of the badge only.
- Forced: neutral arrow reveal.

Normal animations should last approximately 150–350 ms. Brilliant effects may last up to 900 ms.

Animations must never block gameplay, reduce board responsiveness or cause layout shifts.

Play animations once per newly completed move classification, not on every React re-render or navigation event.

Support prefers-reduced-motion and settings for Off, Minimal and Full animations.

If enabled, provisional classifications should update smoothly after deeper verification.

## 10. Explanations and AI integration

Generate understandable explanations from verified engine evidence.

Include:

- Why the move received its classification.
- Evaluation before and after the move.
- Best alternative.
- Expected points lost.
- Relevant tactical motifs.
- Principal variation.
- Analysis confidence and depth.

LM Studio may improve natural-language explanations, but it must never determine the authoritative classification or invent chess tactics.

The complete classification system must work without an LLM, internet connection or paid API.

## 11. Persistence and statistics

Persist classifications, evaluations, evidence, confidence, analysis settings and algorithm version in SQLite.

Display classification counts for each player, move filtering and a chronological timeline.

Allow the user to navigate directly to Brilliant moves, mistakes, missed opportunities and blunders.

Support reanalysis when engine settings or classification algorithms change.

## 12. Testing and acceptance criteria

Add automated Go and frontend tests covering:

- Every classification category.
- Exact threshold boundaries.
- White and Black evaluation perspective.
- Mate transitions and forced moves.
- Genuine and false-positive sacrifices.
- Opening transpositions.
- Missing or incomplete engine output.
- Cancellation and stale responses.
- Cache invalidation.
- Board orientation.
- Animation replay prevention.
- Offline operation without LM Studio.

Create reproducible FEN and PGN regression fixtures for tactical and positional situations.

Run all existing tests, go test, go vet, frontend type checking and the Wails build.

Do not claim implementation is complete unless the relevant features are connected to the actual application and verified.

Update ARCHITECTURE.md, ROADMAP.md and PROGRESS.md with implementation details, test results and remaining limitations.

## Official references

- https://support.chess.com/en/articles/8572705-how-are-moves-classified-what-is-a-blunder-or-brilliant-etc
- https://official-stockfish.github.io/docs/stockfish-wiki/Stockfish-FAQ.html
- https://lichess.org/page/accuracy
- https://github.com/lichess-org/chess-openings

Implement an original, reliable alternative to Chess.com Game Review. Do not copy proprietary assets or claim exact parity with its private classification algorithm.

## AI Development Workflow

ChatGPT acts as the project architect, researcher, technical planner and code reviewer.

Codex acts as the implementation agent.

- Follow technical specifications from TASKS.md.
- Respect architectural decisions documented in DECISIONS.md.
- Do not independently redesign established algorithms or architecture.
- Inspect the existing implementation before modifying it.
- Report contradictions, uncertainties and technical blockers.
- Never invent mathematical formulas or chess classification rules.
- Run all relevant tests after implementation.
- Update PROGRESS.md with completed changes, test results and unresolved issues.
- Keep implementations modular, maintainable and consistent with existing architecture.
- Never mark an unverified feature as completed.