package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/gabriell915/oon/internal/audio"
	"github.com/gabriell915/oon/internal/config"
	"github.com/gabriell915/oon/internal/logger"
	"github.com/gabriell915/oon/internal/transcribe"
	"github.com/gabriell915/oon/internal/update"
)

type State int

const (
	StateIdle State = iota
	StateRecording
	StateTranscribing
	StatePreview
)

const (
	appName       = "oon"
	appVersion    = "0.1.0"
	softLimitSecs = 10 * 60
)

type App struct {
	fyneApp     fyne.App
	window      fyne.Window
	cfg         *config.Config
	recorder    *audio.Recorder
	transcriber *transcribe.Transcriber

	mu    sync.Mutex
	state State

	mics []audio.MicDevice

	currentWAVPath string
	transcript     string
	recStartTime   time.Time
	lastSavedPath  string

	contentHolder *fyne.Container
	statusLabel   *widget.Label
	updateLabel   *widget.Label
	tickerStop    chan struct{}
}

func NewApp(cfg *config.Config, rec *audio.Recorder, t *transcribe.Transcriber, mics []audio.MicDevice) *App {
	fa := fyneapp.NewWithID("com.gabriell915.oon")
	w := fa.NewWindow("oon — voice to markdown")
	w.Resize(fyne.NewSize(500, 400))

	a := &App{
		fyneApp:     fa,
		window:      w,
		cfg:         cfg,
		recorder:    rec,
		transcriber: t,
		mics:        mics,
		statusLabel: widget.NewLabel(""),
		updateLabel: widget.NewLabel(""),
		state:       StateIdle,
	}
	a.contentHolder = container.NewStack()
	a.window.SetContent(container.NewBorder(
		nil,
		container.NewVBox(a.statusLabel, a.updateLabel),
		nil, nil,
		a.contentHolder,
	))

	a.setupKeyboard()
	a.render()
	a.startUpdateCheck()
	return a
}

func (a *App) Run() {
	defer a.cleanup()
	a.window.ShowAndRun()
}

func (a *App) cleanup() {
	if a.recorder != nil {
		_ = a.recorder.Close()
	}
	logger.Info("oon exiting")
}

func (a *App) setState(s State) {
	a.mu.Lock()
	a.state = s
	a.mu.Unlock()
	fyne.Do(a.render)
}

func (a *App) getState() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *App) render() {
	a.contentHolder.Objects = nil
	switch a.getState() {
	case StateIdle:
		a.contentHolder.Add(a.buildIdleView())
	case StateRecording:
		a.contentHolder.Add(a.buildRecordingView())
	case StateTranscribing:
		a.contentHolder.Add(a.buildTranscribingView())
	case StatePreview:
		a.contentHolder.Add(a.buildPreviewView())
	}
	a.contentHolder.Refresh()
}

func (a *App) setStatus(msg string) {
	fyne.Do(func() { a.statusLabel.SetText(msg) })
}

func (a *App) setupKeyboard() {
	a.window.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		if _, isEntry := a.window.Canvas().Focused().(*widget.Entry); isEntry {
			return
		}
		switch ev.Name {
		case fyne.KeySpace:
			a.toggleRecord()
		case fyne.KeyEscape:
			if a.getState() == StateRecording {
				a.discardRecording()
			}
		}
	})
}

func (a *App) toggleRecord() {
	switch a.getState() {
	case StateIdle:
		a.startRecording()
	case StateRecording:
		a.stopRecording()
	}
}

func (a *App) startRecording() {
	mic := a.selectedMic()
	if err := a.recorder.Start(mic); err != nil {
		logger.Error("recording start failed: %v", err)
		a.setStatus("Error: " + err.Error())
		return
	}
	a.recStartTime = time.Now()
	a.currentWAVPath = filepath.Join(os.TempDir(),
		fmt.Sprintf("oon-%d.wav", time.Now().UnixNano()))
	a.setStatus("Recording...")
	logger.Info("recording started mic=%s lang=%s", micName(mic), a.cfg.Language)
	a.setState(StateRecording)
	a.startTicker()
}

func (a *App) stopRecording() {
	a.stopTicker()
	if err := a.recorder.Stop(); err != nil {
		logger.Error("stop failed: %v", err)
	}
	if err := a.recorder.SaveWAV(a.currentWAVPath); err != nil {
		logger.Error("save wav failed: %v", err)
		a.setStatus("Error saving audio: " + err.Error())
		a.setState(StateIdle)
		return
	}
	if a.recorder.SampleCount() == 0 {
		a.setStatus("No audio captured — check mic")
		a.setState(StateIdle)
		return
	}
	a.setStatus("")
	a.setState(StateTranscribing)
	go a.runTranscribe()
}

func (a *App) discardRecording() {
	a.stopTicker()
	_ = a.recorder.Stop()
	a.setStatus("Recording discarded")
	a.setState(StateIdle)
}

func (a *App) runTranscribe() {
	text, err := a.transcriber.Transcribe(a.currentWAVPath, a.cfg.Language)
	if err != nil {
		logger.Error("transcribe failed: %v", err)
		a.setStatus(fmt.Sprintf("Transcription failed — audio kept at %s", a.currentWAVPath))
		a.setState(StateIdle)
		return
	}
	a.transcript = text
	a.setStatus("")
	a.setState(StatePreview)
}

func (a *App) savePreview(edited string) {
	d := dialog.NewFileSave(func(wr fyne.URIWriteCloser, err error) {
		if err != nil {
			logger.Error("save dialog: %v", err)
			a.setStatus("Save error: " + err.Error())
			return
		}
		if wr == nil {
			return
		}
		defer wr.Close()
		if _, err := wr.Write([]byte(edited)); err != nil {
			logger.Error("write md: %v", err)
			a.setStatus("Write error: " + err.Error())
			return
		}
		path := wr.URI().Path()
		a.lastSavedPath = path
		a.cfg.LastDir = filepath.Dir(path)
		if err := config.Save(a.cfg); err != nil {
			logger.Error("config save: %v", err)
		}
		_ = os.Remove(a.currentWAVPath)
		a.transcript = ""
		a.setStatus("")
		a.setState(StateIdle)
	}, a.window)

	defaultName := fmt.Sprintf("recording-%s.md", time.Now().Format("2006-01-02-150405"))
	d.SetFileName(defaultName)
	if a.cfg.LastDir != "" {
		if lister, err := storage.ListerForURI(storage.NewFileURI(a.cfg.LastDir)); err == nil {
			d.SetLocation(lister)
		}
	}
	d.Show()
}

func (a *App) rerecord() {
	a.transcript = ""
	_ = os.Remove(a.currentWAVPath)
	a.setStatus("")
	a.setState(StateIdle)
}

func (a *App) selectedMic() *audio.MicDevice {
	for i := range a.mics {
		if a.mics[i].Name == a.cfg.Mic {
			return &a.mics[i]
		}
	}
	if len(a.mics) > 0 {
		return &a.mics[0]
	}
	return nil
}

func micName(m *audio.MicDevice) string {
	if m == nil {
		return "(default)"
	}
	return m.Name
}

func (a *App) startTicker() {
	a.tickerStop = make(chan struct{})
	go func(stop <-chan struct{}) {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if a.getState() != StateRecording {
					return
				}
				elapsed := time.Since(a.recStartTime)
				warn := ""
				if elapsed.Seconds() > softLimitSecs {
					warn = " (long recording)"
				}
				a.setStatus(fmt.Sprintf("Recording %s%s", formatDuration(elapsed), warn))
			}
		}
	}(a.tickerStop)
}

func (a *App) stopTicker() {
	if a.tickerStop != nil {
		close(a.tickerStop)
		a.tickerStop = nil
	}
}

func formatDuration(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func (a *App) startUpdateCheck() {
	go func() {
		rel, newer, err := update.Check(context.Background(), appVersion)
		if err != nil {
			logger.Info("update check failed: %v", err)
			return
		}
		if newer {
			fyne.Do(func() {
				a.updateLabel.SetText(fmt.Sprintf("Update available: %s — %s", rel.TagName, rel.HTMLURL))
			})
		}
	}()
}

func (a *App) SetInitialStatus(msg string) {
	a.setStatus(msg)
}

func (a *App) TestMicPermission() error {
	if len(a.mics) == 0 {
		return errors.New("no microphone detected")
	}
	if err := a.recorder.Start(&a.mics[0]); err != nil {
		return fmt.Errorf("mic access denied: %w", err)
	}
	time.Sleep(500 * time.Millisecond)
	rms := a.recorder.RMS()
	_ = a.recorder.Stop()
	if rms == 0 {
		return errors.New("no audio — mic may be muted or permission denied")
	}
	return nil
}
