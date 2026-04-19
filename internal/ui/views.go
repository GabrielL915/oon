package ui

import (
	"fmt"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/gabriell915/oon/internal/config"
)

func (a *App) buildIdleView() fyne.CanvasObject {
	micNames := make([]string, len(a.mics))
	for i, m := range a.mics {
		micNames[i] = m.Name
	}
	micSel := widget.NewSelect(micNames, func(name string) {
		a.cfg.Mic = name
		_ = config.Save(a.cfg)
	})
	if a.cfg.Mic != "" {
		micSel.SetSelected(a.cfg.Mic)
	} else if len(micNames) > 0 {
		micSel.SetSelected(micNames[0])
	}

	langSel := widget.NewSelect(
		[]string{"Portuguese", "English", "Spanish", "French", "German", "Italian"},
		func(name string) {
			a.cfg.Language = langCode(name)
			_ = config.Save(a.cfg)
		},
	)
	langSel.SetSelected(langLabel(a.cfg.Language))

	recordBtn := widget.NewButton("● Record", func() {
		a.toggleRecord()
	})
	recordBtn.Importance = widget.HighImportance

	var lastSavedWidget fyne.CanvasObject
	if a.lastSavedPath != "" {
		link := widget.NewHyperlink(
			fmt.Sprintf("Last saved: %s", a.lastSavedPath),
			fileURL(a.lastSavedPath),
		)
		lastSavedWidget = link
	} else {
		lastSavedWidget = widget.NewLabel("")
	}

	return container.NewVBox(
		widget.NewLabel("Microphone:"),
		micSel,
		widget.NewLabel("Language:"),
		langSel,
		widget.NewSeparator(),
		recordBtn,
		widget.NewLabel("Press Space to toggle recording."),
		lastSavedWidget,
	)
}

func (a *App) buildRecordingView() fyne.CanvasObject {
	vu := widget.NewProgressBar()
	vu.Min = 0
	vu.Max = 1

	timer := widget.NewLabel("00:00")

	stopBtn := widget.NewButton("■ Stop", func() {
		a.toggleRecord()
	})
	stopBtn.Importance = widget.HighImportance

	discardBtn := widget.NewButton("Discard (Esc)", func() {
		a.discardRecording()
	})

	go a.animateVU(vu, timer)

	return container.NewVBox(
		widget.NewLabel("Recording..."),
		vu,
		timer,
		widget.NewSeparator(),
		container.NewHBox(stopBtn, discardBtn),
	)
}

func (a *App) buildTranscribingView() fyne.CanvasObject {
	progress := widget.NewProgressBarInfinite()
	return container.NewVBox(
		widget.NewLabel("Transcribing..."),
		progress,
	)
}

func (a *App) buildPreviewView() fyne.CanvasObject {
	entry := widget.NewMultiLineEntry()
	entry.SetText(a.transcript)
	entry.Wrapping = fyne.TextWrapWord

	saveBtn := widget.NewButton("Save", func() {
		a.savePreview(entry.Text)
	})
	saveBtn.Importance = widget.HighImportance

	rerecordBtn := widget.NewButton("Re-record", func() {
		a.rerecord()
	})

	scroll := container.NewScroll(entry)

	return container.NewBorder(
		widget.NewLabel("Transcript (editable):"),
		container.NewHBox(saveBtn, rerecordBtn),
		nil, nil,
		scroll,
	)
}

func (a *App) animateVU(bar *widget.ProgressBar, timer *widget.Label) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		if a.getState() != StateRecording {
			return
		}
		rms := a.recorder.RMS()
		elapsed := formatDuration(time.Since(a.recStartTime))
		fyne.Do(func() {
			bar.SetValue(rms)
			timer.SetText(elapsed)
		})
	}
}

func fileURL(p string) *url.URL {
	return &url.URL{Scheme: "file", Path: p}
}

func langCode(label string) string {
	switch label {
	case "Portuguese":
		return "pt"
	case "English":
		return "en"
	case "Spanish":
		return "es"
	case "French":
		return "fr"
	case "German":
		return "de"
	case "Italian":
		return "it"
	}
	return "pt"
}

func langLabel(code string) string {
	switch code {
	case "pt":
		return "Portuguese"
	case "en":
		return "English"
	case "es":
		return "Spanish"
	case "fr":
		return "French"
	case "de":
		return "German"
	case "it":
		return "Italian"
	}
	return "Portuguese"
}
