package layout

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func block(w, h float32) ui.Element { return ui.Box().Style(s.Size(s.Length(w), s.Length(h))) }

func TestStackVerticalGap(t *testing.T) {
	var ae, be ui.Element
	open(t, 300, 300, func() {
		Stack(StackOptions{}, func() {
			ae = ui.Box().Style(s.Height(20))
			be = ui.Box().Style(s.Height(20))
		})
	})
	a, b := ae.Bounds(), be.Bounds()
	if b.Y-(a.Y+a.H) != 8 {
		t.Fatalf("gap %v, want 8", b.Y-(a.Y+a.H))
	}
	if a.W != 300 {
		t.Fatalf("vertical stack did not stretch: width %v", a.W)
	}
}

func TestStackHiddenItemTakesNoGap(t *testing.T) {
	var first, last ui.Element
	shown := ui.NewSignal(true)
	tt := open(t, 300, 300, func() {
		Stack(StackOptions{Horizontal: true, Gap: SpaceL}, func() {
			first = block(30, 10)
			ui.Show(shown, func() { block(30, 10) })
			last = block(30, 10)
		})
	})
	for _, on := range []bool{true, false} {
		shown.Set(on)
		tt.Frame()
		want := first.Bounds().X + 30 + 16
		if on {
			want += 30 + 16
		}
		if got := last.Bounds().X; got != want {
			t.Errorf("shown=%v: last at %v, want %v", on, got, want)
		}
	}
}

func TestStackAlign(t *testing.T) {
	// A 50 wide child of a 200 wide vertical stack, and a 10 high one of a 40 high horizontal stack.
	for align, want := range map[StackAlign][2]float32{
		StackAlignAuto: {0, 15}, StackAlignStart: {0, 0}, StackAlignCenter: {75, 15}, StackAlignEnd: {150, 30}, StackAlignStretch: {0, 0},
	} {
		var v, h ui.Element
		open(t, 300, 300, func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				Stack(StackOptions{Align: align}, func() { v = block(50, 10) })
			})
			Stack(StackOptions{Horizontal: true, Align: align}, func() { h = block(50, 10) }).Style(s.Height(40))
		})
		if got := v.Bounds().X; got != want[0] {
			t.Errorf("align %d: child of a column at x %v, want %v", align, got, want[0])
		}
		if got := h.Bounds().Y - 10; got != want[1] {
			t.Errorf("align %d: child of a row at y %v, want %v", align, got, want[1])
		}
	}
}

func TestStackJustifyAndWrap(t *testing.T) {
	var fe, te ui.Element
	open(t, 300, 300, func() {
		ui.Column().Style(s.Width(250)).Children(func() {
			Stack(StackOptions{Horizontal: true, Wrap: true, Gap: SpaceNone, Justify: s.End}, func() {
				fe = block(100, 20)
				block(100, 20)
				te = block(100, 20)
			})
		})
	})
	first, third := fe.Bounds(), te.Bounds()
	if third.Y != first.Y+20 {
		t.Fatalf("third at y=%v, want the next line at %v", third.Y, first.Y+20)
	}
	if first.X != 50 || third.X != 150 {
		t.Fatalf("end-justified lines start at %v and %v, want 50 and 150", first.X, third.X)
	}
}

// TestOneElementEach catches a component that leaves a second, empty element in its parent.
func TestOneElementEach(t *testing.T) {
	none := func() {}
	for name, make := range map[string]func(vertical bool){
		"Stack":     func(v bool) { Stack(StackOptions{Horizontal: !v}, none) },
		"Divider":   func(v bool) { Divider(DividerOptions{Vertical: v, Ornament: true}) },
		"SplitPane": func(v bool) { SplitPane(ui.NewSignal(SplitPaneState{}), SplitPaneOptions{Vertical: v}, none, none) },
	} {
		for _, vertical := range []bool{false, true} {
			var box, last ui.Element
			open(t, 300, 300, func() {
				ui.Column().Style(s.Gap(10)).Children(func() {
					box = ui.Column().Children(func() { make(vertical) })
					make(vertical)
					last = block(10, 10)
				})
			})
			if got, want := last.Bounds().Y, 2*(box.Bounds().H+10); got != want {
				t.Errorf("%s vertical=%v: what follows is at %v, want %v", name, vertical, got, want)
			}
		}
	}
}

func TestStackRejects(t *testing.T) {
	refuses(t, "mujica: Stack Wrap needs Horizontal", func() { Stack(StackOptions{Wrap: true}, func() {}) })
	refuses(t, "mujica: Stack needs children", func() { Stack(StackOptions{}, nil) })
	refuses(t, "mujica: invalid StackAlign", func() { Stack(StackOptions{Align: 9}, func() {}) })
}

func TestStackSnapshot(t *testing.T) {
	snapshot(t, "stack", 420, 150, func() {
		k := core.Tokens()
		chip := func(text string) {
			ui.Box().Style(s.Padding(6, 12), s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(2)).
				Children(func() { ui.Text(text) })
		}
		ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
			Stack(StackOptions{Horizontal: true}, func() {
				for _, text := range []string{"Overture", "Aria", "Recitative"} {
					chip(text)
				}
			})
			Stack(StackOptions{Horizontal: true, Justify: s.SpaceBetween}, func() {
				chip("Start")
				chip("Between")
				chip("End")
			})
		})
	})
}
