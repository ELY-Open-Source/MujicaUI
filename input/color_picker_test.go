package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

const colorPickerInvalidEN = "Use HEX RGB, RRGGBB or RRGGBBAA; channels 0–255; opacity 0–100."

func colorPickerTester(t *testing.T, col *ui.Signal[s.Color], off *ui.Signal[bool], opts ColorPickerOptions, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 400, 560, func() {
		ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() {
			ColorPicker(col, opts).Disabled(off).OnChange(func() { *changes++ })
		})
	})
}

func TestColorPickerPresetAndHex(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#7D2034")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Accent"}, &n)
	must(t, tt.Click("Accent"))
	must(t, tt.Click("#355E80"))
	if col.Peek() != s.Hex("#355E80") || n != 1 {
		t.Fatalf("preset: %v changes %d", col.Peek(), n)
	}
	must(t, tt.Click("HEX"))
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ff000080")
	if col.Peek() != s.Hex("#ff000080") {
		t.Fatalf("hex: %v", col.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	if col.Peek() != s.Hex("#ff000080") || !tt.HasText(colorPickerInvalidEN) {
		t.Fatalf("invalid hex changed the color or showed no error: %v", col.Peek())
	}
}

func TestColorPickerRGBAndAlphaFields(t *testing.T) {
	col, n := ui.NewSignal(s.RGB(0, 0, 0)), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Ink"}, &n)
	must(t, tt.Click("Ink"))
	must(t, tt.Click("Green"))
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("200")
	must(t, tt.Click("Opacity percent"))
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("50")
	if col.Peek() != s.Hex("#00c80080") {
		t.Fatalf("rgb: %v", col.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("300")
	if col.Peek().A != 128 || !tt.HasText(colorPickerInvalidEN) {
		t.Fatalf("opacity 300 accepted: %v", col.Peek())
	}
}

func TestColorPickerKeyboardAndEscape(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#808080")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Shade"}, &n)
	keys(tt, ui.KeyTab, ui.KeyEnter)
	if !tt.Focused("Saturation and brightness") {
		t.Fatal("square not focused on open")
	}
	tt.Key(0, ui.KeyUp)
	if c := col.Peek(); c == s.Hex("#808080") || c.R != c.G || n != 1 {
		t.Fatalf("up arrow: %v changes %d", c, n)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Hue") {
		t.Fatal("hue slider not next")
	}
	keys(tt, ui.KeyEnd, ui.KeyEscape)
	if tt.HasText("HEX") || !tt.Focused("Shade") {
		t.Fatal("escape did not close and return focus")
	}
}

func TestColorPickerSquareDrag(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#ff0000")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Shade"}, &n)
	must(t, tt.Click("Shade"))
	r, ok := tt.Find("Saturation and brightness")
	if !ok {
		t.Fatal("no square")
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	mid := col.Peek()
	// The square holds the pointer past its edge: top left is white.
	tt.MoveTo(ui.Point{X: r.X - 5, Y: r.Y - 5})
	tt.Release(ui.Point{X: r.X - 5, Y: r.Y - 5})
	if mid.R < 126 || mid.R > 129 || mid.G < 62 || mid.G > 66 || col.Peek() != s.Hex("#ffffff") || n != 2 {
		t.Fatalf("middle %v, top left %v, changes %d", mid, col.Peek(), n)
	}
	tt.MoveTo(ui.Point{X: r.X + r.W, Y: r.Y + r.H})
	if col.Peek() != s.Hex("#ffffff") {
		t.Fatalf("a move after the release changed it to %v", col.Peek())
	}
}

func TestColorPickerFollowsColor(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#7D2034")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Accent"}, &n)
	must(t, tt.Click("Accent"))
	col.Set(s.Hex("#0a141e"))
	tt.Frame()
	if n != 0 || !tt.HasText("#0A141E") || access(t, tt, "Green").Value != "20" {
		t.Fatalf("outside change: heard %d, texts %q", n, tt.Texts())
	}
}

func TestColorPickerDisabledAndParse(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#7D2034")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(true), ColorPickerOptions{Label: "Accent"}, &n)
	_ = tt.Click("Accent")
	if tt.HasText("HEX") {
		t.Fatal("disabled picker opened")
	}
	for in, want := range map[string]s.Color{"#abc": s.Hex("#aabbcc"), "7D2034": s.Hex("#7D2034"), "#00000000": s.RGBA(0, 0, 0, 0)} {
		got, err := colorPickerParseHex(in)
		if err != nil || got != want {
			t.Errorf("%q: %v %v", in, got, err)
		}
	}
	for _, in := range []string{"", "#12", "#12345g", "#1234567"} {
		if _, err := colorPickerParseHex(in); err == nil {
			t.Errorf("%q parsed", in)
		}
	}
}

func TestColorPickerRejects(t *testing.T) {
	panics(t, `mujica: ColorPicker "Tint" requires non-nil value signal`, func() { ColorPicker(nil, ColorPickerOptions{Label: "Tint"}) })
	const themed = `mujica: ColorPicker "Tint" requires a fixed color (not theme-dependent)`
	panics(t, themed, func() { ColorPicker(ui.NewSignal(s.Palette.Accent), ColorPickerOptions{Label: "Tint"}) })
	panics(t, themed, func() {
		ColorPicker(ui.NewSignal(s.RGB(1, 2, 3)), ColorPickerOptions{Label: "Tint", Presets: []s.Color{s.Palette.Accent}})
	})
	panics(t, "mujica: ColorPickerHex requires a fixed color (not theme-dependent)", func() { ColorPickerHex(s.LightDark(s.RGB(0, 0, 0), s.RGB(1, 1, 1))) })
	col, n := ui.NewSignal(s.RGB(1, 2, 3)), 0
	panicsLater(t, colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Tint"}, &n), themed, func() { col.Set(s.Palette.Accent) })
}

func TestColorPickerSnapshot(t *testing.T) {
	snapshotAfter(t, "color_picker", 340, 560, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			ColorPicker(ui.NewSignal(s.Hex("#355E8099")), ColorPickerOptions{}).Disabled(true)
			ColorPicker(ui.NewSignal(s.Hex("#7D2034")), ColorPickerOptions{})
		})
	}, func(tt *ui.Tester) {
		must(t, tt.Click("#7D2034"))
		tt.MoveTo(ui.Point{X: 330, Y: 5})
	})
}

// Disabling an open picker closes it before keys can change the color.
func TestColorPickerDisabledWhileOpen(t *testing.T) {
	col, off, n := ui.NewSignal(s.Hex("#808080")), ui.NewSignal(false), 0
	tt := colorPickerTester(t, col, off, ColorPickerOptions{Label: "Shade"}, &n)
	keys(tt, ui.KeyTab, ui.KeyEnter)
	if !tt.Focused("Saturation and brightness") {
		t.Fatal("not open")
	}
	off.Set(true)
	keys(tt, ui.KeyUp, ui.KeyRight)
	if col.Peek() != s.Hex("#808080") || n != 0 || tt.HasText("HEX") {
		t.Fatalf("disabled picker changed to %v", col.Peek())
	}
}

func TestColorPickerSwatchHitArea(t *testing.T) {
	col, n := ui.NewSignal(s.Hex("#7D2034")), 0
	tt := colorPickerTester(t, col, ui.NewSignal(false), ColorPickerOptions{Label: "Accent"}, &n)
	must(t, tt.Click("Accent"))
	r, ok := tt.Find("#355E80")
	if !ok || r.W < 28 || r.H < 28 {
		t.Fatalf("swatch %v", r)
	}
}

func TestColorPickerSliderHitAreaCompact(t *testing.T) {
	tt := snaptest.Open(t, 400, 560, core.Settings{Density: theme.Compact}, ui.TesterOptions{}, func() {
		ColorPicker(ui.NewSignal(s.Hex("#7D2034")), ColorPickerOptions{Label: "Accent"})
	})
	must(t, tt.Click("Accent"))
	for _, name := range []string{"Hue", "Opacity"} {
		if r, ok := tt.Find(name); !ok || r.H < 28 {
			t.Fatalf("%s slider %v", name, r)
		}
	}
}
