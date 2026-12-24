package layout

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestTitleBarDefaultHeight(t *testing.T) {
	var e ui.Element
	open(t, 400, 300, func() { e = TitleBar("Archive", TitleBarOptions{}) })
	if r := e.Bounds(); r.H != 44 || r.W != 400 {
		t.Fatalf("bar %vx%v, want 400x44", r.W, r.H)
	}
}

func TestTitleBarClearsWindowControls(t *testing.T) {
	var e ui.Element
	tt := open(t, 400, 300, func() {
		e = TitleBar("Archive", TitleBarOptions{Trailing: func() {
			input.Button("Share", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}})
	})
	tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, Right: 40})
	tt.Frame()
	if h := e.Bounds().H; h != 52 {
		t.Fatalf("bar height %v, want the controls' 52", h)
	}
	title, _ := tt.Find("Archive")
	if title.X != 78+12 {
		t.Fatalf("title at %v, want 90 past the controls", title.X)
	}
	share, ok := tt.Find("Share")
	if !ok || share.X+share.W > 400-40-12+0.5 {
		t.Fatalf("trailing tool ends at %v, inside the right controls", share.X+share.W)
	}
}

func TestTitleBarSlotsStayClickable(t *testing.T) {
	n := 0
	tt := open(t, 400, 300, func() {
		TitleBar("Archive", TitleBarOptions{Leading: func() {
			input.Button("Menu", func() { n++ }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}})
	})
	must(t, tt.Click("Menu"))
	if n != 1 {
		t.Fatalf("leading tool clicked %d times, want 1", n)
	}
}

func TestTitleBarLongTitleKeepsTools(t *testing.T) {
	tt := open(t, 240, 100, func() {
		TitleBar("A very long window title that cannot possibly fit in the bar", TitleBarOptions{Trailing: func() {
			input.Button("Share", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}})
	})
	share, ok := tt.Find("Share")
	if !ok || share.X+share.W > 240-12+0.5 {
		t.Fatalf("tool pushed out: %+v", share)
	}
}

func TestTitleBarTitleFollows(t *testing.T) {
	title := ui.NewSignal("Archive")
	tt := open(t, 400, 100, func() { TitleBar(title, TitleBarOptions{}) })
	title.Set("Letters")
	tt.Frame()
	if !tt.HasText("Letters") || tt.HasText("Archive") {
		t.Fatalf("title did not follow: %q", tt.Texts())
	}
}

func TestTitleBarRejects(t *testing.T) {
	refuses(t, "mujica: TitleBar requires non-nil title", func() { TitleBar((*ui.Signal[string])(nil), TitleBarOptions{}) })
}

func TestTitleBarSnapshot(t *testing.T) {
	snapshot(t, "title_bar", 420, 60, func() {
		TitleBar("Chronicle of the Court", TitleBarOptions{Trailing: func() {
			input.Button("Share", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
		}})
	})
}

func TestTitleBarTextScale(t *testing.T) {
	var e ui.Element
	tt := open(t, 400, 300, func() { e = TitleBar("Archive", TitleBarOptions{}) })
	plain, _ := tt.Find("Archive")
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	big, _ := tt.Find("Archive")
	if big.H < 1.8*plain.H {
		t.Fatalf("title height %v at 200%%, was %v", big.H, plain.H)
	}
	if h := e.Bounds().H; h < big.H {
		t.Fatalf("bar %v shorter than its title %v", h, big.H)
	}
}
