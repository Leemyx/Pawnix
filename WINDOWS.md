# Pawnix for Windows x64

Extract both files into a new folder. The app needs Microsoft Edge WebView2 Runtime. This unsigned build includes neither an engine nor a runtime installer. Keep Windows security checks enabled. Verify the ZIP against the supplied SHA-256 checksum before launching Pawnix.exe.

## First session

1. Open Lessons to practice moving pieces. Daily Training offers hints for exercises from completed games. Neither requires a language model.
2. To enable analysis, choose a trusted local Stockfish executable in Settings → Engines and use Save & check. Start with Battery Saver for lighter CPU use. Additional engines and LM Studio are optional.
3. Import a completed PGN in My Games. Open it in Analysis Lab and start review. Save an exercise from the review and open Daily Training to practice it. Use local exercises or completed games only. Screenshot recognition is unavailable.

## Upgrading and rolling back

The game library stays under %LOCALAPPDATA%\ChessNexus, outside the extracted folder. Before upgrading, export a full backup in Settings → Storage. Keep that backup and your previous executable together. Close Pawnix before switching versions. Reanalyze older reports to apply updated grading.

To roll back, export a separate backup of any new work first. Close Pawnix, open the previous version and restore its matching pre-upgrade backup from Settings → Storage. Restoring replaces current library contents. Never overwrite a running database. Keep the backups if startup fails.
