package files

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// remoteMono maps offsets onto 40-column, 8×20 DIP cells.
func remoteMono() RemoteCursorOptions {
	at := func(o int) (float32, float32) { return float32(o%40) * 8, float32(o/40) * 20 }
	return RemoteCursorOptions{
		Caret: func(o int) ui.Rect { x, y := at(o); return ui.Rect{X: x, Y: y, W: 2, H: 20} },
		Selection: func(from, to int) []ui.Rect {
			var out []ui.Rect
			for o := from; o < to; o++ {
				x, y := at(o)
				out = append(out, ui.Rect{X: x, Y: y, W: 8, H: 20})
			}
			return out
		},
	}
}

func remoteTester(t *testing.T, carets []RemoteCaret, button *int) *ui.Tester {
	return snaptest.Open(t, 340, 140, core.Settings{Mode: core.Light}, ui.TesterOptions{}, func() {
		ui.Box().Style(s.Size(320, 120)).Children(func() {
			input.Button("Underneath", func() { *button++ }, input.ButtonOptions{}).Style(s.Size(320, 120))
			RemoteCursor(carets, remoteMono())
		})
	})
}

func TestRemoteCursorDrawCaretAndSelection(t *testing.T) {
	carets := []RemoteCaret{{ID: "ada", Name: "Ada", Offset: 45, Anchor: 42}}
	tt := remoteTester(t, carets, new(int))
	col := remoteColor(theme.Light(), "ada")
	img := tt.Image()
	// Offset 45 places the caret at x=40, y=20..40.
	if got := img.RGBAAt(40, 35); got != (color.RGBA{col.R, col.G, col.B, 255}) {
		t.Fatalf("caret pixel %v, want %v", got, col)
	}
	if got := img.RGBAAt(28, 35); got == (color.RGBA{col.R, col.G, col.B, 255}) || got == img.RGBAAt(100, 35) {
		t.Fatalf("selection pixel %v not tinted", got)
	}
	if !tt.HasText("Also editing: Ada") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestRemoteCursorPassInput(t *testing.T) {
	n := 0
	tt := remoteTester(t, []RemoteCaret{{ID: "b", Name: "Blaise", Offset: 3, Anchor: 3}}, &n)
	tt.ClickAt(ui.Point{X: 30, Y: 10})
	if n != 1 {
		t.Fatal("the overlay took the click")
	}
}

func TestRemoteCursorInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("missing ID did not panic")
		}
	}()
	ui.NewTester(func() { core.Use(nil, func() { RemoteCursor([]RemoteCaret{{Name: "x"}}, remoteMono()) }) }, 340, 140)
}

func TestRemoteCursorSnapshot(t *testing.T) {
	snapshot(t, "remote_cursor", 360, 120, func() {
		k := core.Tokens()
		ui.Box().Style(s.Margin(12), s.Size(320, 80), s.Background(k.Surface)).Children(func() {
			ui.Column().Children(func() {
				for _, l := range []string{"The seal of the court is kept", "by the chancellor, who answers"} {
					ui.Text(l).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(13)), s.Height(20))
				}
			})
			RemoteCursor([]RemoteCaret{{ID: "ada", Name: "Ada", Offset: 48, Anchor: 43}, {ID: "blaise", Name: "Blaise", Offset: 8, Anchor: 8}}, remoteMono())
		})
	})
}
