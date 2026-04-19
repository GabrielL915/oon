package transcribe

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed assets/whisper/*
var whisperFS embed.FS

//go:embed assets/ggml-base.bin
var modelFS embed.FS

const whisperBinary = "whisper-cli.exe"

type Transcriber struct {
	binaryPath string
	modelPath  string
}

type ExtractProgress func(status string)

func New(appDataDir string, progress ExtractProgress) (*Transcriber, error) {
	whisperDir := filepath.Join(appDataDir, "whisper")
	if err := os.MkdirAll(whisperDir, 0755); err != nil {
		return nil, err
	}

	binPath := filepath.Join(whisperDir, whisperBinary)
	modelPath := filepath.Join(appDataDir, "ggml-base.bin")

	if !fileExists(binPath) {
		if progress != nil {
			progress("Extracting whisper binaries...")
		}
		if err := extractDir("assets/whisper", whisperDir); err != nil {
			return nil, fmt.Errorf("extract whisper: %w", err)
		}
	}

	if !fileExists(modelPath) {
		if progress != nil {
			progress("Extracting speech model (~150MB)...")
		}
		data, err := modelFS.ReadFile("assets/ggml-base.bin")
		if err != nil {
			return nil, fmt.Errorf("read embedded model: %w", err)
		}
		if err := os.WriteFile(modelPath, data, 0644); err != nil {
			return nil, fmt.Errorf("write model: %w", err)
		}
	}

	return &Transcriber{
		binaryPath: binPath,
		modelPath:  modelPath,
	}, nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func extractDir(srcDir, dstDir string) error {
	return fs.WalkDir(whisperFS, srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(srcDir, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, readErr := whisperFS.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, data, 0755)
	})
}

func (t *Transcriber) Transcribe(wavPath, lang string) (string, error) {
	cmd := exec.Command(
		t.binaryPath,
		"-m", t.modelPath,
		"-l", lang,
		"-t", fmt.Sprintf("%d", runtime.NumCPU()),
		"-bs", "5",
		"-otxt",
		"-nt",
		"-f", wavPath,
	)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("whisper exec failed: %w: %s", err, stderr.String())
	}

	txtPath := wavPath + ".txt"
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", fmt.Errorf("read transcript: %w", err)
	}
	_ = os.Remove(txtPath)
	return strings.TrimSpace(string(data)), nil
}
