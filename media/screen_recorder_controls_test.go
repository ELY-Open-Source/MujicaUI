package media

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

type recorderCalls struct{ start, pause, resume, stop int }

func (r *recorderCalls) opts() ScreenRecorderControlsOptions {
	return ScreenRecorderControlsOptions{OnStart: func() { r.start++ }, OnPause: func() { r.pause++ },
		OnResume: func() { r.resume++ }, OnStop: func() { r.stop++ }}
}

func TestScreenRecorderControlsFlow(t *testing.T) {
	st := ui.NewSignal(RecorderState{})
	var r recorderCalls
	tt := snaptest.Open(t, 500, 120, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() { ScreenRecorderControls(st.Get, r.opts()) })
	})
	if !tt.HasText("Ready") || tt.HasText("Stop") {
		t.Fatalf("idle shows %v", tt.Texts())
	}
	if err := tt.Click("Record"); err != nil {
		t.Fatal(err)
	}
	st.Set(RecorderState{Status: RecorderRecording, Elapsed: 65 * time.Second})
	tt.Frame()
	if !tt.HasText("1:05") || !tt.HasText("Recording") {
		t.Fatalf("recording shows %v", tt.Texts())
	}
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	st.Set(RecorderState{Status: RecorderPaused, Elapsed: 65 * time.Second})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if r != (recorderCalls{1, 1, 1, 1}) {
		t.Fatalf("calls %+v", r)
	}
}

func TestScreenRecorderControlsDisabledAndBad(t *testing.T) {
	var r recorderCalls
	idle := ui.NewSignal(RecorderState{})
	tt := snaptest.Open(t, 500, 120, core.Settings{}, ui.TesterOptions{}, func() { ScreenRecorderControls(idle.Get, r.opts()).Disabled(true) })
	_ = tt.Click("Record")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if r.start != 0 {
		t.Fatal("disabled recorder started")
	}
	mediaPanics(t, "no callbacks", func() {
		ScreenRecorderControls(func() RecorderState { return RecorderState{} }, ScreenRecorderControlsOptions{})
	})
	mediaPanics(t, "bad status", func() { ScreenRecorderControls(func() RecorderState { return RecorderState{Status: 9} }, r.opts()) })
}

func TestScreenRecorderControlsSnapshot(t *testing.T) {
	var r recorderCalls
	idle := ui.NewSignal(RecorderState{})
	rec := ui.NewSignal(RecorderState{Status: RecorderRecording, Elapsed: 3*time.Minute + 7*time.Second})
	snapshot(t, "screen_recorder_controls", 420, 140, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			ScreenRecorderControls(idle.Get, r.opts())
			ScreenRecorderControls(rec.Get, r.opts())
		})
	})
}
