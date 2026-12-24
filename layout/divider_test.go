package layout

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestDividerSizes(t *testing.T) {
	var he, ve ui.Element
	open(t, 400, 300, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			he = Divider(DividerOptions{})
			ui.Row().Style(s.Height(80)).Children(func() { ve = Divider(DividerOptions{Vertical: true}) })
		})
	})
	if h := he.Bounds(); h.W != 300 || h.H != 1 {
		t.Fatalf("horizontal %vx%v, want 300x1", h.W, h.H)
	}
	if v := ve.Bounds(); v.W != 1 || v.H != 80 {
		t.Fatalf("vertical %vx%v, want 1x80", v.W, v.H)
	}
}

func TestDividerNeverFocused(t *testing.T) {
	tt := open(t, 400, 300, func() {
		ui.Column().Children(func() {
			Divider(DividerOptions{Label: "Section", Ornament: true})
			Divider(DividerOptions{Ornament: true})
			input.Button("OK", func() {}, input.ButtonOptions{})
		})
	})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("OK") {
		t.Fatal("first Tab did not skip the dividers to the button")
	}
	if tt.Focused("Section") {
		t.Fatal("divider label took the focus")
	}
}

func TestDividerLabelCentered(t *testing.T) {
	tt := open(t, 400, 100, func() {
		ui.Column().Style(s.Width(400)).Children(func() { Divider(DividerOptions{Label: "Chapter II"}) })
	})
	r, ok := tt.Find("Chapter II")
	if !ok {
		t.Fatal("label missing")
	}
	if mid := r.X + r.W/2; mid < 199 || mid > 201 {
		t.Fatalf("label centered at %v, want 200", mid)
	}
}

func TestDividerOrnamentColor(t *testing.T) {
	want := theme.Light().Ornament
	tt := open(t, 201, 40, func() {
		ui.Column().Style(s.Width(201), s.Padding(10, 0)).Children(func() { Divider(DividerOptions{Ornament: true}) })
	})
	// The diamond's center sits on the line's middle.
	if got := tt.Image().At(100, 13); got != (color.RGBA{want.R, want.G, want.B, 255}) {
		t.Fatalf("diamond center %v, want ornament %v", got, want)
	}
}

func TestDividerVerticalLabelPanics(t *testing.T) {
	refuses(t, "mujica: a vertical Divider cannot have a Label", func() { Divider(DividerOptions{Vertical: true, Label: "x"}) })
}

func TestDividerSnapshot(t *testing.T) {
	snapshot(t, "divider", 420, 170, func() {
		ui.Column().Style(s.Padding(20), s.Gap(20)).Children(func() {
			Divider(DividerOptions{})
			Divider(DividerOptions{Ornament: true})
			Divider(DividerOptions{Label: "Chapter II"})
			Divider(DividerOptions{Label: "第二章", Ornament: true})
			ui.Row().Style(s.Height(28), s.Gap(12)).Children(func() {
				ui.Text("Left")
				Divider(DividerOptions{Vertical: true})
				ui.Text("Middle")
				Divider(DividerOptions{Vertical: true, Ornament: true})
				ui.Text("Right")
			})
		})
	})
}

func TestDividerLabelTextScale(t *testing.T) {
	tt := open(t, 400, 200, func() {
		ui.Column().Style(s.Width(300)).Children(func() { Divider(DividerOptions{Label: "Chapter II"}) })
	})
	plain, _ := tt.Find("Chapter II")
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	if big, _ := tt.Find("Chapter II"); big.H < 1.8*plain.H {
		t.Fatalf("label height %v at 200%%, was %v", big.H, plain.H)
	}
}
