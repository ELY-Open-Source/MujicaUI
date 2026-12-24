package input

import (
	"bytes"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestButtonClickOnce(t *testing.T) {
	n := 0
	tt := open(t, 300, 200, func() { Button("Save", func() { n++ }, ButtonOptions{}) })
	must(t, tt.Click("Save"))
	if n != 1 {
		t.Fatalf("clicked %d times", n)
	}
}

func TestButtonKeyboard(t *testing.T) {
	n := 0
	tt := open(t, 300, 200, func() { Button("Save", func() { n++ }, ButtonOptions{}) })
	keys(tt, ui.KeyTab, ui.KeyEnter, ui.KeySpace)
	if n != 2 {
		t.Fatalf("keyboard clicks %d, want 2", n)
	}
}

// onlyButton is the one button of tt, whose name its spinner joins while loading.
func onlyButton(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton {
			return info
		}
	}
	t.Fatalf("no button in %q", tt.Texts())
	return ui.AccessInfo{}
}

func TestButtonBlockedStates(t *testing.T) {
	for _, disabled := range []bool{true, false} {
		n := 0
		tt := open(t, 300, 200, func() {
			Button("Pay", func() { n++ }, ButtonOptions{Loading: fixed(!disabled)}).Disabled(disabled)
		})
		must(t, tt.Click("Pay"))
		keys(tt, ui.KeyTab, ui.KeyEnter)
		if n != 0 {
			t.Fatalf("disabled %v: clicked %d times", disabled, n)
		}
		if !tt.HasText("Pay") {
			t.Fatalf("disabled %v: label lost", disabled)
		}
		if info := onlyButton(t, tt); info.Busy == disabled || info.Disabled != disabled {
			t.Fatalf("disabled %v reads busy %v disabled %v", disabled, info.Busy, info.Disabled)
		}
	}
}

func TestButtonLoadingKeepsFocusAndWidth(t *testing.T) {
	busy, n := ui.NewSignal(false), 0
	tt := open(t, 300, 200, func() {
		ui.Row().Children(func() { Button("Save", func() { n++ }, ButtonOptions{Loading: busy.Get}) })
	})
	tt.Key(0, ui.KeyTab)
	w := onlyButton(t, tt).Bounds.W
	busy.Set(true)
	tt.Frame()
	if got := onlyButton(t, tt); got.Bounds.W != w || !got.Focused {
		t.Fatalf("loading: width %v, was %v; focused %v", got.Bounds.W, w, got.Focused)
	}
	tt.Key(0, ui.KeyEnter)
	busy.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if n != 1 {
		t.Fatalf("clicks %d, want the one after loading", n)
	}
}

func TestButtonMinHeight(t *testing.T) {
	for _, tc := range []struct {
		density theme.Density
		min     float32
	}{{theme.Compact, 28}, {theme.Default, 36}, {theme.Comfortable, 44}} {
		tt := snaptest.Open(t, 300, 200, core.Settings{Density: tc.density}, ui.TesterOptions{}, func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() { Button("Go", func() {}, ButtonOptions{}) })
		})
		if h := access(t, tt, "Go").Bounds.H; h < tc.min {
			t.Errorf("%v: height %v < %v", tc.density, h, tc.min)
		}
	}
}

func TestButtonIconAndDanger(t *testing.T) {
	n := 0
	tt := open(t, 300, 200, func() {
		Button("", func() { n++ }, ButtonOptions{Variant: fixed(Danger), Icon: fixed(icons.Must("trash-2")), Label: "Delete"})
	})
	must(t, tt.Click("Delete"))
	if n != 1 {
		t.Fatalf("icon button clicked %d times", n)
	}
}

func TestButtonFollows(t *testing.T) {
	label, variant, icon := ui.NewSignal("Start"), ui.NewSignal(Primary), ui.NewSignal[*ui.SVG](nil)
	tt := open(t, 300, 100, func() {
		ui.Row().Children(func() { Button(label, func() {}, ButtonOptions{Variant: variant.Get, Icon: icon.Get}) })
	})
	seen := [][]byte{picture(t, tt)}
	for name, set := range map[string]func(){
		"variant": func() { variant.Set(Danger) },
		"icon":    func() { icon.Set(icons.Must("plus")) },
		"label":   func() { label.Set("Stop") },
	} {
		set()
		now := picture(t, tt)
		for _, was := range seen {
			if bytes.Equal(was, now) {
				t.Errorf("the %s did not follow", name)
			}
		}
		seen = append(seen, now)
	}
	if !tt.HasText("Stop") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestButtonPanics(t *testing.T) {
	const unnamed = "mujica: Button without a label needs Label to name it"
	panics(t, unnamed, func() { Button("", func() {}, ButtonOptions{}) })
	panics(t, unnamed, func() { Button[func() string](nil, func() {}, ButtonOptions{}) })
	panics(t, `mujica: Button "Save" requires non-nil onClick`, func() { Button("Save", nil, ButtonOptions{}) })
	variant := ui.NewSignal(Danger)
	tt := ui.NewTester(func() {
		core.Use(nil, func() { Button("Save", func() {}, ButtonOptions{Variant: variant.Get}) })
	}, 300, 200)
	panicsLater(t, tt, `mujica: Button "Save" invalid Variant 9`, func() { variant.Set(9) })
}

// buttonDensitySnapshots snapshots view at Compact and Comfortable as name-<density>.
func buttonDensitySnapshots(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	for _, d := range []theme.Density{theme.Compact, theme.Comfortable} {
		snaptest.Run(t, name+"-"+strings.ToLower(d.String()), w, h, func() { core.Use(fixed(core.Settings{Density: d}), view) }, nil)
	}
}

func TestButtonSnapshot(t *testing.T) {
	snapshot(t, "button", 640, 140, buttonSnapshotView)
	buttonDensitySnapshots(t, "button", 640, 160, buttonSnapshotView)
}

func buttonSnapshotView() {
	none := func() {}
	ui.Row().Style(s.Padding(24), s.Gap(12), s.Wrap(true)).Children(func() {
		Button("Primary", none, ButtonOptions{})
		Button("Secondary", none, ButtonOptions{Variant: fixed(Secondary)})
		Button("Outline", none, ButtonOptions{Variant: fixed(Outline)})
		Button("Ghost", none, ButtonOptions{Variant: fixed(Ghost)})
		Button("Delete", none, ButtonOptions{Variant: fixed(Danger)})
		Button("Saving", none, ButtonOptions{Loading: fixed(true)})
		Button("Disabled", none, ButtonOptions{}).Disabled(true)
		Button("Add", none, ButtonOptions{Variant: fixed(Secondary), Icon: fixed(icons.Must("plus"))})
	})
}
