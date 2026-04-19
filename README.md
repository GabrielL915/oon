# oon

Voice to Markdown. Record speech, get a `.md` file anywhere on disk (incl. WSL paths via `\\wsl.localhost\...`).

Windows desktop app. Go + Fyne. Offline transcription via bundled whisper.cpp tiny multilingual model.

## Build from source

Requirements:
- Go 1.25+
- MinGW-w64 gcc (for CGO — Fyne + malgo)
- PowerShell (for setup script)

```
winget install BrechtSanders.WinLibs.POSIX.UCRT.LLVM
./scripts/setup.ps1
go mod tidy
go build -ldflags "-H=windowsgui" -o oon.exe .
```

## Usage

1. Launch `oon.exe`
2. Pick mic + language (Portuguese default)
3. Click Record (or Space)
4. Click Stop (or Space)
5. Edit transcript if needed
6. Save — choose any path

## Keyboard

- `Space` — toggle record (when no text input focused)
- `Esc` — discard recording in progress

## Data locations

- Config: `%APPDATA%\oon\config.json`
- Logs: `%APPDATA%\oon\logs\app.log`
- Extracted whisper binary + model: `%APPDATA%\oon\`
- Temp WAV during recording: `%TEMP%`, deleted after transcribe
