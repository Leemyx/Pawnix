# Pawnix

Pawnix is an offline-first Windows desktop workspace for reviewing chess games. Import a PGN, step through its moves on the board, and use a local Stockfish engine to explore what each side could have played.

## Build on Windows

Install Go 1.26, Node.js 24 with npm, Git and the Microsoft Edge WebView2 Runtime. From the repository root, run these commands in PowerShell.

```powershell
$env:GOBIN = Join-Path $PWD '.tools'
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
.\.tools\wails.exe build -platform windows/amd64
.\build\bin\Pawnix.exe
```

Wails installs the locked frontend dependencies, generates the Go bindings and embeds the compiled interface in the executable.

## Review your first game

1. Open **My Games → Import PGN**. Select a file or paste a game and confirm the import.
2. Open the saved game to replay its moves in **Analysis Lab**.
3. For engine analysis, unpack a Windows build of Stockfish, open **Settings → Engines**, select its executable and choose **Save & check**.
4. Open the engine panel in **Analysis Lab** and start analysis. Select a variation to follow it on the board.

Use **Settings → Storage** to export a SQLite backup. Existing installations continue using the original database directory at `%LOCALAPPDATA%\ChessNexus`. English is the default interface language. Romanian and Russian are available in Settings.

## Development

After the first Wails build, run the checks from the repository root.

```powershell
go test ./...
go vet ./...
npm --prefix frontend test
npm --prefix frontend run build
```

See [project scope](PROJECT.md), [architecture](ARCHITECTURE.md), [roadmap](ROADMAP.md) and [contributor instructions](AGENTS.md). Third-party notices are available in **Settings → Storage**.
