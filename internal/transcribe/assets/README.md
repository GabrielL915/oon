# Transcribe Assets

This directory must contain two files before `go build`:

- `whisper-cpp.exe` — whisper.cpp Windows CLI binary
- `ggml-tiny.bin` — multilingual tiny whisper model

Run `scripts/setup.ps1` from repo root to download both.

These are embedded into the `oon.exe` binary via `go:embed`.
Gitignored — do not commit.
