# Chess Nexus architecture

## Phase 1

- **Desktop host** — Wails v2.17.1 uses Windows WebView2 and embeds the production frontend in the Go executable. The checked-in module and npm lockfiles pin dependencies. Wails v2 has a maintained Windows build flow and does not require a C compiler on Windows.
- **Interface** — React and TypeScript provide the responsive shell. Vite builds the bundle and Tailwind CSS provides layout utilities alongside the application's own styles. Navigation uses URL fragments so every section works from the embedded asset server without a server-side router. Artwork is bundled locally.
- **Backend** — The main package wires desktop startup to `internal/storage`. The Wails bridge exposes storage status and keeps SQL behind the Go boundary. The frontend uses generated, typed bridge bindings.
- **Persistence** — `database/sql` with the pure-Go `modernc.org/sqlite` driver avoids CGO and an external SQLite installation. Windows stores data in `%LOCALAPPDATA%\ChessNexus\chess-nexus.db`. Startup applies embedded migrations and advances SQLite's `user_version` in one transaction. Initialization serializes concurrent writers, checks schema compatibility, and leaves existing files intact on error.
- **Offline** — The release embeds its scripts, styles, and image. Normal Phase 1 use only needs the executable, WebView2, and writable local application data.

## Boundaries for later phases

- Keep chess rules, notation parsing, and game validation independent of Wails, database access, and engine processes.
- Keep Stockfish UCI process management behind a dedicated Go package. Stockfish is the authoritative analysis engine. Persist the engine version and settings with any future cached evaluations.
- Put Chess.com Published Data API access in a separate importer for completed games. Keep imported PGN as data. Never assist with ongoing competitive online games.
- Use LM Studio exclusively for local LLM integration. The future coach consumes verified analysis and produces explanations and personalized coaching. Give it loopback connectivity by default and keep it separate from evaluation, command execution, and persistence.
- Add reports, training, and statistics as separate domains backed by versioned migrations after their data contracts are defined.

## Dependencies and risks

- Build on Windows 11 with Go 1.26+, Node.js 22.12+ or 24 LTS, npm, and the matching Wails v2 CLI. An initial dependency download requires registry access.
- WebView2 is a runtime dependency. Verify it on each Windows machine used for distribution. Linux has a different WebKit toolchain and is a later verification target.
- Every new schema change needs a migration and upgrade coverage. Backups and restoration belong to the persistence work accompanying future user data.

[Wails release](https://github.com/wailsapp/wails/releases/tag/v2.17.1) · [Wails Windows requirements](https://v2.wails.io/docs/gettingstarted/installation/) · [SQLite driver](https://pkg.go.dev/modernc.org/sqlite) · [Vite requirements](https://vite.dev/guide/)
