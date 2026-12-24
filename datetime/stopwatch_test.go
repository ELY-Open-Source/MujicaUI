package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStopwatchStartLapPauseReset(t *testing.T) {
	sw := ui.NewSignalFunc(StopwatchState{}, nil)
	at := ui.NewSignal(time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC))
	n, off := 0, ui.NewSignal(false)
	tt := pickerOpen(t, 500, 500, func() {
		pickerProbe(Stopwatch(sw, StopwatchOptions{Now: at.Get}), &n, []*ui.Signal[bool]{off})
	})
	_ = tt.Click("Start")
	at.Set(at.Peek().Add(12*time.Second + 340*time.Millisecond))
	tt.Frame()
	if !tt.HasText("00:12.3") || !sw.Peek().Running() {
		t.Fatalf("running %v", tt.Texts())
	}
	_ = tt.Click("Lap")
	at.Set(at.Peek().Add(5 * time.Second))
	_ = tt.Click("Lap")
	if len(sw.Peek().Laps) != 2 || !tt.HasText("Lap 2") || !tt.HasText("00:05.0") {
		t.Fatalf("laps %v %v", sw.Peek().Laps, tt.Texts())
	}
	_ = tt.Click("Pause")
	at.Set(at.Peek().Add(time.Minute))
	tt.Frame()
	if sw.Peek().Running() || sw.Peek().Elapsed(at.Peek()) != 17340*time.Millisecond || !tt.HasText("Resume") {
		t.Fatalf("paused at %v", sw.Peek().Elapsed(at.Peek()))
	}
	tt.Key(0, ui.KeyEnter)
	at.Set(at.Peek().Add(time.Hour))
	tt.Frame()
	if !tt.HasText("1:00:17.3") {
		t.Fatalf("resumed by keyboard: %v", tt.Texts())
	}
	_ = tt.Click("Pause")
	_ = tt.Click("Reset")
	if sw.Peek().Elapsed(at.Peek()) != 0 || len(sw.Peek().Laps) != 0 || n != 7 {
		t.Fatalf("reset %v laps %v changes %d", sw.Peek().Elapsed(at.Peek()), sw.Peek().Laps, n)
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Start")
	if sw.Peek().Running() {
		t.Fatal("disabled stopwatch started")
	}
}

func TestStopwatchSnapshot(t *testing.T) {
	now := time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC)
	sw := ui.NewSignalFunc(StopwatchState{base: 83*time.Second + 400*time.Millisecond, Laps: []time.Duration{31 * time.Second, 62*time.Second + 500*time.Millisecond}}, nil)
	snapshot(t, "stopwatch", 420, 260, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { Stopwatch(sw, StopwatchOptions{Now: func() time.Time { return now }}) })
	})
}
