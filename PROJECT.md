# Pawnix project guide

## Product scope

Build a local chess workspace for Windows 11. Support offline play, PGN management and analysis of completed games. Internet access is optional after installation. Keep personal games on the device. Target an Intel i5-12600HX, 24 GB RAM and an RTX 3050 with 6 GB VRAM. Keep engine searches responsive on CPU.

## Game library

Store original PGNs in SQLite. Validate their mainlines, detect duplicates, and support import, export, search and filtering. Optional Chess.com synchronization uses its public monthly archives. Use sequential requests, conditional HTTP caching and rate-limit handling. Never request account credentials or assist a player during a competitive online game.

## Position and game analysis

Use Stockfish as the objective verifier. Present legal variations in SAN, show centipawn evaluations from a consistent perspective, and handle mate scores separately. Offer bounded Quick, Balanced and Deep searches with configurable depth, time, threads, hash and MultiPV. Support cancellation, caching and saved review checkpoints.

Use deterministic evidence for move classifications. Examine the best reply, alternatives, compensation and search stability before classifying a sacrifice. Precision averages 100 × exp(−centipawn loss / 150) over comparable moves. Show sample sizes when reporting statistics.

Move indicators use the recorded review for the displayed move. Hover over the destination square or click its badge to inspect the explanation. With keyboard focus on that square, press Alt+Enter. A different recommended move can be replayed when its saved continuation is legal. Board, history and animation preferences are under Appearance.

Enable live grading under Offline play settings. While the player is thinking, Pawnix checks the engine reply and then the preceding player move. A dashed badge marks a provisional live review. Playing quickly, requesting a hint or leaving the game can interrupt the check. The completed game review supplies final grades.

## Local engines

Stockfish can run on its own. Optional Patricia candidates emphasize attacking play. Lc0 requires compatible local weights and a supported backend. Maia uses Lc0 with a rating-specific network. Use Stockfish to verify stylistic alternatives. Base cache identity on the position, engine and effective configuration.

## Board and interface

Support click-to-move, dragging, keyboard navigation, promotion, castling, en passant, board rotation and move replay. Show recommendations, threats and alternatives with visual markers and accessible labels. Keep English as the default language and preserve optional Romanian and Russian translations. Keep notation and protocol identifiers intact.

## Existing study tools

Daily Training restores saved positions from completed games. Track independent, assisted and revealed solutions separately. Opening practice uses legal lines and a local repertoire. Player profiles compare recent and prior samples and link recurring weaknesses to actual games. Optional LM Studio explanations select verified evidence through a loopback endpoint. Deterministic explanations work offline.

## Storage, verification and distribution

Use versioned SQLite migrations and transactional writes. Keep backups restorable and protect user data during upgrades. Test engine lifecycle, analysis cancellation, special moves, imports, duplicate detection and restoration. Verify production builds on Windows. Use the roadmap for increment status and the architecture guide for implementation details.

- [Build and setup](README.md)
- [Architecture and analysis rules](ARCHITECTURE.md)
- [Roadmap](ROADMAP.md)
- [Verification history](PROGRESS.md)
- [Development workflow](AGENTS.md)
