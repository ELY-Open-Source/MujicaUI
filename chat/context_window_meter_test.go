package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var contextSegmentsSample = []ContextSegment{{ID: "sys", Label: "System", Tokens: 1200}, {ID: "hist", Label: "History", Tokens: 58000}, {ID: "att", Label: "Attachments", Tokens: 24000}}

func TestContextWindowMeterLegendAndWarning(t *testing.T) {
	segs := ui.NewSignalFunc(contextSegmentsSample, func(a, b []ContextSegment) bool { return false })
	tt := open(t, 600, 200, func() { ContextWindowMeter(segs, 128000, ContextWindowMeterOptions{}) })
	for _, s := range []string{"System 1,200", "History 58,000", "Attachments 24,000", "Free 44,800", "83,200 of 128,000 tokens (65%)"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	if tt.HasText("Context is") {
		t.Fatal("warning below the threshold")
	}
	segs.Set(append(segs.Peek()[:3:3], ContextSegment{ID: "draft", Label: "Draft", Tokens: 30000}))
	tt.Frame()
	if !tt.HasText("Context is 88% full") {
		t.Fatalf("warning missing: %q", tt.Texts())
	}
}

func TestContextWindowMeterPaletteContrast(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		for i, col := range internal.Palette(k) {
			if r := theme.Contrast(col, k.Surface); r < 3 {
				t.Errorf("dark %v series %d contrast %.2f", k.Dark, i, r)
			}
		}
	}
}

func TestContextWindowMeterBadOptions(t *testing.T) {
	mustPanic(t, "mujica: ContextWindowMeter needs limit > 0", func() {
		render(func() { ContextWindowMeter([]ContextSegment(nil), 0, ContextWindowMeterOptions{}) })
	})
}

func TestContextWindowMeterSnapshot(t *testing.T) {
	snapshot(t, "context_window_meter", 520, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ContextWindowMeter(append(contextSegmentsSample[:3:3], ContextSegment{ID: "draft", Label: "Draft", Tokens: 30000}), 128000, ContextWindowMeterOptions{})
		})
	})
}
