# Chess Nexus progress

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
Set-Location 'C:\Personal\ProjectAI\Chess'
.\build\bin\ChessNexus.exe
```

To install the pinned CLI into the project and rebuild from source, run the following in PowerShell from the repository root.

```powershell
$env:GOBIN = Join-Path $PWD '.tools'
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
.\.tools\wails.exe build -platform windows/amd64
.\build\bin\ChessNexus.exe
```

### Overview artwork

Built-in imagegen created [knight.webp](frontend/src/assets/knight.webp), which is bundled in the executable.

> Create a wide, high-end editorial hero photograph for a graphite and indigo desktop chess app. A single glossy obsidian Staunton knight in three-quarter profile occupies the right third on a charcoal chessboard, with soft, sparse out-of-focus chess pieces in the far background. Indigo and periwinkle studio rim lighting define the knight, with deep violet shadows, subtle atmospheric haze, and a near-black lower edge. The left half is soft near-black negative space for application text. Cinematic low-angle composition, clean and restrained, strong silhouette, no text, logos, interface, or watermark. Landscape 3:2.
