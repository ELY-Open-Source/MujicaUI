package account

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestAccentColorPickerMarksLowContrast(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#7D2034")), 0
	cands := []s.Color{s.Hex("#7D2034"), s.Hex("#F0E68C")}
	tt := accountTester(t, 400, 200, func() {
		AccentColorPicker(col, AccentColorPickerOptions{Candidates: cands}).OnChange(func() { n++ })
	})
	k := theme.Light()
	if !accentPickerReadable(k, cands[0]) || accentPickerReadable(k, cands[1]) {
		t.Fatal("contrast check wrong")
	}
	if !tt.HasText("Marked colors are too faint for text on them.") {
		t.Fatalf("no low-contrast note: %q", tt.Texts())
	}
	if err := tt.Click("#F0E68C"); err != nil {
		t.Fatal(err)
	}
	if col.Peek() != cands[1] || n != 1 || !tt.HasText("#F0E68C has low contrast; text on it may be hard to read.") {
		t.Fatalf("pick: %v %d %q", col.Peek(), n, tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if col.Peek() != cands[0] || n != 2 {
		t.Fatalf("keys: %v", col.Peek())
	}
	col.Set(cands[1])
	tt.Frame()
	if n != 2 || !tt.HasText("#F0E68C has low contrast; text on it may be hard to read.") {
		t.Fatalf("outside set: %d %q", n, tt.Texts())
	}
}

// Built-in accents meet their promised light-theme contrast.
func TestAccentColorPickerDefaults(t *testing.T) {
	low := 0
	for _, col := range accentPickerColors {
		if !accentPickerReadable(theme.Light(), col) {
			low++
		}
	}
	if low != 2 {
		t.Fatalf("%d defaults fail; the palette shows two faint ones on purpose", low)
	}
}

func TestAccentColorPickerSnapshot(t *testing.T) {
	snapshot(t, "accent_color_picker", 420, 120, func() {
		col := ui.NewSignal(s.Hex("#355E80"))
		padded(func() { AccentColorPicker(col, AccentColorPickerOptions{}) })
	})
}

func TestAccentColorPickerDisabledAndEmptyCandidates(t *testing.T) {
	col := ui.NewSignal(s.Hex("#7D2034"))
	tt := accountTester(t, 600, 300, func() {
		ui.Column().Disabled(true).Children(func() { AccentColorPicker(col, AccentColorPickerOptions{}) })
	})
	if err := tt.Click("#355E80"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if col.Peek() != s.Hex("#7D2034") {
		t.Fatal("disabled swatch changes")
	}
	accountPanics(t, func() { AccentColorPicker(col, AccentColorPickerOptions{Candidates: []s.Color{}}) })
}
