# Chess Nexus — AGENTS.md

## 1. Product Vision

Chess Nexus is a free, offline-first desktop application for chess analysis, game management, and local play.

Provide reliable analysis of chess positions and completed games, with evidence that users can inspect on the board.

Prioritize:
- Correctness over apparent intelligence.
- Product reliability over unnecessary complexity.
- Visual explanations over technical notation.
- Report statistics from recorded data and disclose insufficient samples.

## 2. Technical Requirements

Preserve the existing stack:
- Go + Wails.
- React + TypeScript.
- SQLite.
- Local chess engines.
- Git.

Target hardware: Intel i5-12600HX, RTX 3050 6 GB, 24 GB RAM, Windows 11.

Essential functionality must work without internet, external accounts, or GPU-intensive processing.

Do not introduce subscriptions, unnecessary dependencies, cloud requirements, API costs, or artificial usage limits.

Linux support must not be claimed until independently verified.

## 3. Accessibility and Onboarding

Use clear labels and progressive disclosure for engine evaluations, variations, search depth, and comparisons.

Keep onboarding skippable. Provide keyboard navigation and accessible labels for board controls.

## 4. Chess Engines and Intelligence

Maintain a modular multi-engine architecture:
- **Stockfish:** primary objective verification.
- **Patricia:** aggressive and attacking alternatives.
- **Leela Chess Zero:** positional and strategic alternatives.
- **Maia Chess:** human-like, skill-adapted alternatives.

Use only available, compatible engines.

Support meaningful playing styles: Best, Aggressive, Hyper Aggressive, Defensive, Positional, Tactical, Brilliant, Human-like, Endgame, and Custom.

Stockfish must verify recommendations without unnecessarily suppressing stylistic alternatives. Preserve configurable verification modes, bounded candidate counts, caching, and adaptive search budgets.

Never classify an objectively poor move as excellent solely because it matches a preferred style.

Detect tactical and strategic concepts including hanging pieces, forks, pins, skewers, discovered attacks, overloaded defenders, trapped pieces, sacrifices, checkmate patterns, king safety, development, center control, pawn structure, and endgames.

Distinguish board facts, heuristics, engine-verified conclusions, provisional assessments, and insufficient evidence.

## 5. Move Classification and Brilliant Moves

Maintain one shared, evidence-based move classification system.

Brilliant Move detection may be inspired by Chess.com but must never claim to reproduce its proprietary algorithm.

Consider sacrifice correctness, tactical difficulty, alternative moves, compensation, defensive resources, forced continuations, and positional benefits.

Distinguish brilliant moves, great moves, mistakes, missed opportunities, and unsound sacrifices.

Use stricter verification for Brilliant Moves than exploratory stylistic recommendations. Calibrate classifications using real engine evidence, evaluation perspective, mate scores, position context, search stability, and representative test positions.

Display move classification indicators across relevant boards throughout the application:
- Reuse existing classification results and shared components.
- Use original icons and accessible visual feedback.
- Show the evidence for classifications and provide visual replay.
- Distinguish pending, provisional, completed, and unavailable classifications.
- Prevent stale asynchronous results.
- Avoid redundant engine searches.
- Support opt-in live classification in offline games.
- Respect reduced-motion preferences.

Never display fabricated classifications.

## 6. Board Visualization and UI/UX

Preserve the professional dark-purple visual identity.

Use shared board visualization components with:
- Directional arrows.
- Highlighted starting and destination squares.
- Threat indicators.
- Attacked and defended pieces.
- Controlled squares.
- Alternative moves.
- Step-by-step continuation playback.

Visual semantics:
- Green: recommendations.
- Red: threats and mistakes.
- Yellow: relevant pieces.
- Blue: controlled or defended squares.
- Purple: alternatives.

Use icons and labels in addition to colors. Avoid neon colors, excessive transparency, obscured pieces, and visual clutter.

Correctly handle board orientation, captures, promotions, castling, en passant, and rapid position navigation.

Prefer simplified navigation: Home, Analyze, My Games, Progress, Settings.

Preserve advanced functionality through subpages and expandable panels.

Verify actual rendered interfaces, not only automated tests.

## 7. Performance and Analysis

Maintain three resource profiles:
- **Battery Saver:** limited threads, short budgets, and cached results.
- **Balanced (default):** responsive analysis and targeted deeper verification.
- **Maximum Performance:** deeper analysis and multi-engine comparisons, primarily plugged-in operation.

Provide configurable Quick, Balanced, and Deep Analysis modes compatible with resource profiles.

Use intelligent caching, bounded concurrency, lazy loading, background throttling, configurable search budgets, and proper engine lifecycle management.

Support cancellation and never block the UI during engine processing.

Clearly distinguish provisional analysis from deeply verified conclusions.

Measure latency, CPU usage, memory, engine searches, cache effectiveness, and UI responsiveness before claiming improvements.

## 8. Data Management

Preserve local user data and backward compatibility.

Support:
- PGN import/export and duplicate detection.
- Individual and bulk game deletion with confirmation.
- Correct relationships between games, reviews, statistics, and their dependent records.
- Persistent and resumable analysis.
- Versioned SQLite backups and safe restoration.
- Automatic backup schedules and retention.
- Cancellable batch imports with progress reporting.
- Optional Chess.com synchronization and future Lichess imports.

Review restrictive import limits before changing them.

Never silently overwrite data or leave orphaned database records.

## 9. Localization

Maintain English, Romanian, and Russian localization across onboarding, settings, classifications, notifications, errors, and statistics.

Support pluralization, locale-aware formatting, persistent language preferences, English fallback, and translation coverage tests.

Do not translate internal identifiers, database keys, SAN notation, UCI commands, or engine protocols.

## 10. Architecture, Testing and Distribution

Reuse existing components and services. Keep UI, domain logic, persistence, engine communication, and Wails orchestration appropriately separated.

Investigate concurrency, cancellation, shared state, database access, and large components when evidence justifies improvements.

Avoid speculative rewrites or refactoring based solely on file size.

Prioritize meaningful regression tests covering:
- Engine lifecycle and concurrency.
- Imports, deletion, migrations, backups and restoration.
- Analysis persistence and classification.
- Board visualization and special moves.
- Navigation, localization and onboarding.

Maintain deterministic unit tests without external engines, separate real-engine integration tests, and appropriate E2E tests.

CI should verify Go tests, Go vet, frontend tests, TypeScript, compilation, and Windows builds.

Prepare reliable Windows distribution with installation documentation, troubleshooting, versioning, release notes, engine setup, and data-preserving upgrades.

Review redistribution licenses. Never select a project license without owner approval or claim unsigned builds are signed.

## 11. Development Roadmap

Prioritize product maturity over adding unrelated features.

Development direction:
1. Reliable local storage, backups, and game imports.
2. Calibrated analysis and chess engine integration.
3. Accessibility, performance, and Windows distribution.

Track implementation status, dependencies, and measurable acceptance criteria in ROADMAP.md.

These requirements describe development direction, not confirmed implementation status. Inspect the repository before assuming functionality is missing.

## 12. Mandatory Development Workflow

Before every task:
1. Read relevant project documentation.
2. Inspect existing functionality and relevant files.
3. Check Git status and relevant commits.
4. Identify existing implementations and avoid duplication.
5. Define the smallest meaningful scope and acceptance criteria.

During implementation:
- Reuse existing architecture and components.
- Preserve user data and compatibility.
- Avoid unrelated changes and unnecessary dependencies.
- Handle errors explicitly.
- Never introduce placeholder functionality or fabricated results.
- Keep token and resource consumption reasonable.

After implementation:
1. Run relevant backend and frontend tests.
2. Perform appropriate manual and visual verification.
3. Verify the Windows build where applicable.
4. Update relevant documentation.
5. Create a descriptive Git commit after successful verification.
6. Report limitations and unmet acceptance criteria.

Never implement the entire roadmap in one session. Stop after the authorized increment.

Use PROJECT.md, ARCHITECTURE.md, ROADMAP.md, and PROGRESS.md as project memory. Keep AGENTS.md focused on permanent principles.

## 13. Implementation Report

After each increment, report concisely:
- Implemented functionality.
- Important architectural decisions.
- Affected files.
- Test and build results.
- Manual or visual verification.
- Known limitations.
- Git commit hash.
- Recommended next increment.

Clearly distinguish verified results from assumptions.

## 14. Fair Play

Chess Nexus is intended for local play and analysis of completed games.

Do not implement unauthorized real-time assistance during competitive online games.

## Final Principle

Build incrementally. Verify continuously. Preserve local data and make analysis traceable to its evidence.