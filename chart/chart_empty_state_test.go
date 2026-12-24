package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func TestChartEmptyStateKeepsSizeAndRetries(t *testing.T) {
	status := ui.NewSignal(data.DataReady)
	disabled := ui.NewSignal(false)
	retries := 0
	var heights []float32
	var box ui.Element
	tt := ui.NewTester(used(func() {
		ui.Column().Style(s.Width(400)).Disabled(disabled).Children(func() {
			box = ChartEmptyState(status.Get, ChartEmptyStateOptions{Height: 180,
				Empty: func() string { return "No hymns this week" }, Error: func() string { return "The choir did not answer" },
				OnRetry: func() { retries++ }})
		})
	}), 440, 300)
	tt.Frame() // Bounds reads the previous frame
	heights = append(heights, box.Bounds().H)
	if !tt.HasText("No hymns this week") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	status.Set(data.DataLoading)
	tt.Frame()
	tt.Frame()
	heights = append(heights, box.Bounds().H)
	if !tt.HasText("Loading") {
		t.Fatalf("loading: %q", tt.Texts())
	}
	status.Set(data.DataFailed)
	tt.Frame()
	tt.Frame()
	heights = append(heights, box.Bounds().H)
	if err := tt.Click("Retry"); err != nil || retries != 1 || !tt.HasText("The choir did not answer") {
		t.Fatalf("retry: %v %d", err, retries)
	}
	if heights[0] != 180 || heights[1] != 180 || heights[2] != 180 {
		t.Fatalf("heights %v", heights)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Retry")
	if retries != 1 {
		t.Fatal("disabled retry fired")
	}
}

func TestChartEmptyStateSnapshot(t *testing.T) {
	snapshot(t, "chart_empty_state", 640, 220, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			for _, st := range []data.DataStatus{data.DataReady, data.DataLoading, data.DataFailed} {
				ui.Column().Style(s.Width(192), s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Children(func() {
					ChartEmptyState(func() data.DataStatus { return st }, ChartEmptyStateOptions{Height: 180})
				})
			}
		})
	})
}
