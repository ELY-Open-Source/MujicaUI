package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestModeSelectorClickAndArrows(t *testing.T) {
	mode, n, off := ui.NewSignal(ModeChat), 0, ui.NewSignal(false)
	tt := open(t, 600, 100, func() {
		ModeSelector(mode, ModeSelectorOptions{}).Disabled(off.Get).OnChange(func() { n++ })
	})
	_ = tt.Click("Deep research")
	if mode.Peek() != ModeResearch || n != 1 {
		t.Fatalf("click: mode %d changes %d", mode.Peek(), n)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if mode.Peek() != ModeAgent {
		t.Fatalf("Right: mode %d", mode.Peek())
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Chat")
	if mode.Peek() != ModeAgent {
		t.Fatal("disabled selector changed")
	}
}

func TestModeSelectorFollowsMode(t *testing.T) {
	mode := ui.NewSignal(ModeChat)
	tt := open(t, 600, 100, func() { ModeSelector(mode, ModeSelectorOptions{}) })
	before := encode(t, tt.Image())
	mode.Set(ModeAgent)
	tt.Frame()
	if string(before) == string(encode(t, tt.Image())) {
		t.Fatal("set mode did not move the selection")
	}
	snaptest.Clean(t, tt)
}

func TestModeSelectorIconsOnlyAndBadMode(t *testing.T) {
	tt := open(t, 300, 100, func() { ModeSelector(ui.NewSignal(ModeSearch), ModeSelectorOptions{IconsOnly: true}) })
	if _, ok := tt.Find("Search"); !ok {
		t.Fatal("icon segments unnamed")
	}
	mustPanic(t, "mujica: unknown ChatMode", func() { render(func() { ModeSelector(ui.NewSignal(ChatMode(9)), ModeSelectorOptions{}) }) })
	mustPanic(t, "mujica: unknown ChatMode", func() { render(func() { ModeSelector(nil, ModeSelectorOptions{}) }) })
}

func TestModeSelectorSnapshot(t *testing.T) {
	mode := ui.NewSignal(ModeResearch)
	snapshot(t, "mode_selector", 520, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
			ModeSelector(mode, ModeSelectorOptions{})
			ModeSelector(mode, ModeSelectorOptions{IconsOnly: true})
		})
	})
}

func TestModeSelectorSelectionSurface(t *testing.T) {
	mode := ui.NewSignal(ModeResearch)
	tt := open(t, 600, 100, func() { ModeSelector(mode, ModeSelectorOptions{}) })
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	b, _ := tt.Find("Deep research")
	pixel := tt.Image().RGBAAt(int(b.X+4), int(b.Y+4))
	k := theme.Light()
	if pixel.R != k.Selection.R || pixel.G != k.Selection.G || pixel.B != k.Selection.B {
		t.Fatalf("selected surface %v, want Selection %v", pixel, k.Selection)
	}
}
