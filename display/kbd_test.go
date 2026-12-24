package display

import (
	"runtime"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKbdKeyPlatforms(t *testing.T) {
	for _, tc := range []struct {
		key           string
		mac           bool
		shown, spoken string
	}{
		{"Mod", true, "⌘", "Command"},
		{"Mod", false, "Ctrl", "Ctrl"},
		{"shift", true, "⇧", "Shift"},
		{"Alt", false, "Alt", "Alt"},
		{"Alt", true, "⌥", "Option"},
		{"Up", false, "↑", "Up"},
		{"k", false, "K", "K"},
		{"F5", true, "F5", "F5"},
	} {
		shown, spoken := KbdKey(tc.key, tc.mac)
		if shown != tc.shown || spoken != tc.spoken {
			t.Errorf("%q mac=%v: %q %q", tc.key, tc.mac, shown, spoken)
		}
	}
}

func TestKbdShowsPlatformCombo(t *testing.T) {
	tt := open(t, 300, 100, func() { Kbd([]string{"Mod", "Shift", "p"}) })
	tt.Frame()
	spoken, mod := "Ctrl+Shift+P", "Ctrl"
	if runtime.GOOS == "darwin" {
		spoken, mod = "Command+Shift+P", "⌘"
	}
	if _, ok := tt.Find(spoken); !ok {
		t.Fatalf("not read as %q", spoken)
	}
	if !tt.HasText(mod) || !tt.HasText("P") {
		t.Fatalf("texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused(spoken) {
		t.Fatal("Kbd took focus")
	}
}

func TestKbdFollowsKeys(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"Shift", "A"}, slices.Equal)
	tt := open(t, 300, 100, func() { Kbd(keys) })
	keys.Set([]string{"Shift", "Shift", "B"})
	tt.Frame()
	if _, ok := tt.Find("Shift+Shift+B"); !ok || !tt.HasExactText("B") || tt.HasExactText("A") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestKbdEmptyPanics(t *testing.T) {
	panics(t, "mujica: Kbd needs at least one key", func() { Kbd([]string(nil)) })
	panics(t, "mujica: Kbd needs at least one key", func() { Kbd((*ui.Signal[[]string])(nil)) })
	panics(t, "mujica: Kbd key must not be empty", func() { Kbd([]string{"Mod", ""}) })
}

func TestKbdLaterBadKeysPanic(t *testing.T) {
	keys := ui.NewSignalFunc([]string{"A"}, slices.Equal)
	tt := open(t, 300, 100, func() { Kbd(keys) })
	panicsLater(t, tt, "mujica: Kbd needs at least one key", func() { keys.Set([]string{}) })
	panicsLater(t, tt, "mujica: Kbd key must not be empty", func() { keys.Set([]string{"Shift", ""}) })
	keys.Set([]string{"B"})
	tt.Frame()
	if !tt.HasExactText("B") {
		t.Fatalf("good keys after the bad ones: %v", tt.Texts())
	}
}

func TestKbdSnapshot(t *testing.T) {
	snapshot(t, "kbd", 360, 80, func() {
		ui.Row().Style(s.Padding(24), s.Gap(16), s.Align(s.Center)).Children(func() {
			Kbd([]string{"Mod", "K"})
			Kbd([]string{"Mod", "Shift", "P"})
			Kbd([]string{"Esc"})
			Kbd([]string{"Alt", "Up"})
		})
	})
}

func TestKbdTextScale(t *testing.T) {
	one, two := scaled(t, func() ui.Element { return Kbd([]string{"Mod", "K"}) })
	if one.H <= 0 || two.H < one.H*1.5 {
		t.Fatalf("height %v at 2x, %v at 1x", two.H, one.H)
	}
}
