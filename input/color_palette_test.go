package input

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func paletteSwatches() []ColorSwatch {
	var all []ColorSwatch
	for i, c := range colorPickerPresets {
		all = append(all, ColorSwatch{Color: c, Name: "Tone " + string(rune('A'+i))})
	}
	return all
}

func TestColorPaletteChooseAndKeyboard(t *testing.T) {
	sw := paletteSwatches()
	v, off, n := ui.NewSignal(sw[0].Color), ui.NewSignal(false), 0
	tt := open(t, 500, 400, func() {
		ColorPalette(v, sw, ColorPaletteOptions{Columns: 4, Custom: true, Label: "Tag color"}).Disabled(off).OnChange(func() { n++ })
	})
	if err := tt.Click("Tone C"); err != nil || v.Peek() != sw[2].Color || n != 1 {
		t.Fatalf("click: %v %v %d", err, v.Peek(), n)
	}
	keys(tt, ui.KeyDown, ui.KeyEnter) // focus stays on C: down a row is G
	if v.Peek() != sw[6].Color {
		t.Fatalf("Down then Enter chose %v, want %v", v.Peek(), sw[6].Color)
	}
	keys(tt, ui.KeyRight, ui.KeyUp, ui.KeySpace)
	if v.Peek() != sw[3].Color {
		t.Fatalf("Right, Up, Space chose %v", v.Peek())
	}
	if _, ok := tt.Find("Custom color"); !ok {
		t.Fatal("no custom color entry")
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Tone A")
	if v.Peek() != sw[3].Color || n != 3 {
		t.Fatalf("disabled palette changed: %v %d", v.Peek(), n)
	}
}

func TestColorPaletteCustomIsHeardOnce(t *testing.T) {
	sw := paletteSwatches()
	v, n := ui.NewSignal(sw[0].Color), 0
	tt := open(t, 500, 560, func() {
		ColorPalette(v, sw[:3], ColorPaletteOptions{Custom: true}).OnChange(func() { n++ })
	})
	must(t, tt.Click("Custom color"))
	must(t, tt.Click("#355E80"))
	if v.Peek() != s.Hex("#355E80") || n != 1 {
		t.Fatalf("custom color %v, heard %d times", v.Peek(), n)
	}
}

func TestColorPaletteFollowsValueAndSwatches(t *testing.T) {
	all := paletteSwatches()
	v, sw, n := ui.NewSignal(all[0].Color), ui.NewSignalFunc(all[:3], nil), 0
	tt := open(t, 500, 400, func() { ColorPalette(v, sw, ColorPaletteOptions{}).OnChange(func() { n++ }) })
	v.Set(all[1].Color)
	tt.Frame()
	if tt.Checked("Tone A") || !tt.Checked("Tone B") || n != 0 {
		t.Fatalf("outside change: A %v B %v heard %d", tt.Checked("Tone A"), tt.Checked("Tone B"), n)
	}
	sw.Set([]ColorSwatch{{Color: all[1].Color, Name: "Second"}, all[4]})
	tt.Frame()
	if _, ok := tt.Find("Tone A"); ok || !tt.Checked("Second") {
		t.Fatalf("new swatches do not show: %v", ok)
	}
	panicsLater(t, tt, "mujica: ColorPalette swatch needs a Name", func() { sw.Set([]ColorSwatch{{Color: all[0].Color}}) })
}

func TestColorPaletteRejects(t *testing.T) {
	v := ui.NewSignal(s.Hex("#000000"))
	const empty = "mujica: ColorPalette needs a value and swatches"
	panics(t, "mujica: ColorPalette swatch needs a Name", func() { ColorPalette(v, []ColorSwatch{{Color: v.Peek()}}, ColorPaletteOptions{}) })
	twins := []ColorSwatch{{Color: v.Peek(), Name: "Ink"}, {Color: v.Peek(), Name: "Black"}}
	panics(t, fmt.Sprintf(`mujica: ColorPalette "Tag" duplicate key %v (keys must be unique)`, v.Peek()), func() { ColorPalette(v, twins, ColorPaletteOptions{Label: "Tag"}) })
	panics(t, "mujica: ColorPalette Columns -1 is negative", func() { ColorPalette(v, paletteSwatches(), ColorPaletteOptions{Columns: -1}) })
	panics(t, "mujica: ColorPalette requires a fixed color (not theme-dependent)", func() {
		ColorPalette(v, []ColorSwatch{{Color: s.Palette.Accent, Name: "Accent"}}, ColorPaletteOptions{})
	})
	panics(t, empty, func() { ColorPalette(v, []ColorSwatch(nil), ColorPaletteOptions{}) })
	panics(t, empty, func() { ColorPalette(nil, paletteSwatches(), ColorPaletteOptions{}) })
}

func TestColorPaletteSnapshot(t *testing.T) {
	snapshot(t, "color_palette", 300, 150, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ColorPalette(ui.NewSignal(colorPickerPresets[2]), paletteSwatches(), ColorPaletteOptions{Columns: 6, Custom: true})
		})
	})
}
