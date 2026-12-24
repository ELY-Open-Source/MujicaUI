package devtools

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

func TestStatCardValueChangeTrend(t *testing.T) {
	change, has := ui.NewSignal(0.124), ui.NewSignal(true)
	trend := []float64{3, 5, 4, 8, 9}
	opts := StatCardOptions{Label: "Requests", Change: change.Get, HasChange: has.Get, Trend: func() []float64 { return trend }}
	tt := showClean(t, 400, 200, func() {
		StatCard("12,480", opts)
	})
	for _, s := range []string{"Requests", "12,480", "+12.4%"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	change.Set(-0.05)
	tt.Frame()
	if !tt.HasText("-5.0%") {
		t.Fatalf("fall: %q", tt.Texts())
	}
	has.Set(false)
	tt.Frame()
	if tt.HasText("-5.0%") {
		t.Fatal("change shown without HasChange")
	}
}

func TestStatCardLoadingErrorSameSize(t *testing.T) {
	status, retries := ui.NewSignal(data.DataReady), 0
	var h []float32
	tt := showClean(t, 400, 300, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			r := StatCard("42 ms", StatCardOptions{Label: "Latency", Status: status.Get, Error: func() string { return "timeout" }, OnRetry: func() { retries++ }})
			ui.AfterFrame(func() { h = append(h, r.Bounds().H) })
		})
	})
	tt.Frame()
	ready := h[len(h)-1]
	status.Set(data.DataLoading)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Loading") || h[len(h)-1] != ready {
		t.Fatalf("loading: %q height %v vs %v", tt.Texts(), h[len(h)-1], ready)
	}
	status.Set(data.DataFailed)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("timeout") || h[len(h)-1] != ready {
		t.Fatalf("failed: %q height %v vs %v", tt.Texts(), h[len(h)-1], ready)
	}
	_ = tt.Click("Retry")
	if retries != 1 {
		t.Fatalf("retries %d", retries)
	}
}

func TestStatCardSnapshot(t *testing.T) {
	snapshot(t, "stat_card", 720, 150, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
			StatCard("12,480", StatCardOptions{Label: "Requests", Change: fixedFunc(0.124), HasChange: fixedFunc(true), Trend: fixedFunc([]float64{3, 5, 4, 8, 6, 9})})
			StatCard("182 ms", StatCardOptions{Label: "p95 latency", Change: fixedFunc(0.08), HasChange: fixedFunc(true), LowerIsBetter: true, Trend: fixedFunc([]float64{120, 140, 130, 182})})
			StatCard("", StatCardOptions{Label: "Errors", Status: fixedFunc(data.DataFailed), Error: fixedFunc("Source unreachable")})
		})
	})
}

func TestStatCardDisabledRetryAndKeyboardTrend(t *testing.T) {
	status := ui.NewSignal(data.DataReady)
	disabled := ui.NewSignal(false)
	retries := 0
	tt := showClean(t, 400, 200, func() {
		ui.Column().Disabled(disabled).Children(func() {
			StatCard("42", StatCardOptions{Label: "CPU", Trend: fixedFunc([]float64{1, 4, 2}), Status: status.Get, Error: fixedFunc("offline"), OnRetry: func() { retries++ }})
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	announced := false
	for _, value := range tt.Announcements() {
		announced = announced || value == "2"
	}
	if !announced || !tt.HasText("2") {
		t.Fatalf("trend boundary readout: %q", tt.Texts())
	}
	status.Set(data.DataFailed)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Retry")
	tt.Key(0, ui.KeyEnter)
	if retries != 0 {
		t.Fatal("disabled retry")
	}
}

func TestStatCardTextScaleKeepsCardHeight(t *testing.T) {
	tt := showClean(t, 600, 350, func() { StatCard("42", StatCardOptions{Label: "CPU"}) })
	tt.SetPreferences(ui.Preferences{TextScale: 2, ReduceMotion: true})
	bounds, ok := tt.Find("CPU")
	if !ok || bounds.H < 232 {
		t.Fatalf("scaled card height %v", bounds.H)
	}
}

func fixedFunc[T any](v T) func() T { return func() T { return v } }

func TestStatCardFollowsValue(t *testing.T) {
	value := ui.NewSignal("1")
	tt := showClean(t, 400, 200, func() { StatCard(value, StatCardOptions{Label: "CPU"}) })
	value.Set("97")
	tt.Frame()
	if !tt.HasText("97") {
		t.Fatalf("new value: %q", tt.Texts())
	}
}
