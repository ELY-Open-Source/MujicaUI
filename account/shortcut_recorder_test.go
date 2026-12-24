package account

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func shortcutRecorderTester(t *testing.T, v *ui.Signal[Shortcut], opts ShortcutRecorderOptions, n *int) *ui.Tester {
	return accountTester(t, 400, 160, func() { ShortcutRecorder(v, opts).OnChange(func() { *n++ }) })
}

func TestShortcutRecorderRecordsAndCancels(t *testing.T) {
	v, n := ui.NewSignal(Shortcut{}), 0
	opts := ShortcutRecorderOptions{Label: "Open palette"}
	tt := shortcutRecorderTester(t, v, opts, &n)
	if _, ok := tt.Find("Open palette: none"); !ok {
		t.Fatal("empty value not named")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Press keys…") {
		t.Fatalf("not recording: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyK)
	tt.Type("k")
	if !tt.HasText("Add Ctrl, Alt or Command; F-keys may stand alone.") || n != 0 {
		t.Fatal("bare letter accepted")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyK)
	if v.Peek() != (Shortcut{ui.Ctrl | ui.Shift, ui.KeyK}) || n != 1 || tt.HasText("Press keys…") {
		t.Fatalf("recorded %+v", v.Peek())
	}
	if v.Peek().String() != "ctrl+shift+K" {
		t.Fatalf("spelled %q", v.Peek().String())
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyF5)
	if v.Peek().Key != ui.KeyK || tt.HasText("Press keys…") {
		t.Fatal("escape did not cancel")
	}
	v.Set(Shortcut{ui.Ctrl, ui.KeyL})
	tt.Frame()
	if _, ok := tt.Find("Open palette: ctrl+L"); !ok || n != 1 {
		t.Fatalf("outside set: %d %q", n, tt.Texts())
	}
}

func TestShortcutRecorderConflictAndDisabled(t *testing.T) {
	v, n := ui.NewSignal(Shortcut{ui.Ctrl, ui.KeyP}), 0
	taken := []ShortcutBinding{{Action: "Save", Shortcut: Shortcut{ui.Ctrl, ui.KeyS}}}
	opts := ShortcutRecorderOptions{Label: "Print", Taken: func() []ShortcutBinding { return taken }}
	disabled := ui.NewSignal(false)
	tt := accountTester(t, 400, 160, func() { ShortcutRecorder(v, opts).Disabled(disabled.Get).OnChange(func() { n++ }) })
	_ = tt.Click("Print: ctrl+P")
	tt.Key(ui.Ctrl, ui.KeyS)
	if v.Peek().Key != ui.KeyP || n != 0 || !tt.HasText("ctrl+S is already used by Save") {
		t.Fatalf("conflict: %+v %q", v.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	disabled.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyJ)
	if v.Peek().Key != ui.KeyP {
		t.Fatal("disabled recorder recorded")
	}
}

func TestShortcutRecorderSnapshot(t *testing.T) {
	snapshot(t, "shortcut_recorder", 300, 110, func() {
		a := ui.NewSignal(Shortcut{ui.Ctrl | ui.Shift, ui.KeyK})
		b := ui.NewSignal(Shortcut{})
		padded(func() {
			ShortcutRecorder(a, ShortcutRecorderOptions{Label: "Command palette"})
			ShortcutRecorder(b, ShortcutRecorderOptions{Label: "Zen mode"})
		})
	})
}

func TestShortcutRecorderFunctionKeyAndTabCancellation(t *testing.T) {
	v, n := ui.NewSignal(Shortcut{}), 0
	opts := ShortcutRecorderOptions{Label: "Refresh"}
	tt := accountTester(t, 400, 200, func() {
		ShortcutRecorder(v, opts).OnChange(func() { n++ })
		input.Button("Next control", func() {}, input.ButtonOptions{})
	})
	if err := tt.Click("Refresh: none"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyF5)
	if v.Peek() != (Shortcut{Key: ui.KeyF5}) || n != 1 {
		t.Fatal("standalone function key fails")
	}
	if err := tt.Click("Refresh: F5"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Ctrl, ui.KeyP)
	if v.Peek().Key != ui.KeyF5 || n != 1 {
		t.Fatal("recorder retains keys after Tab")
	}
	accountPanics(t, func() { ShortcutRecorder(v, ShortcutRecorderOptions{}) })
}

func TestShortcutRecorderNamesEveryDeliveredKey(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyInsert, ui.KeyContextMenu, ui.KeyBack, ui.KeyForward} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			defer func() {
				if recover() != nil {
					t.Fatal("recording a valid MyGo key panicked")
				}
			}()
			v, n := ui.NewSignal(Shortcut{}), 0
			opts := ShortcutRecorderOptions{Label: "Action"}
			tt := shortcutRecorderTester(t, v, opts, &n)
			if err := tt.Click("Action: none"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, key)
			if v.Peek() != (Shortcut{ui.Ctrl, key}) || n != 1 || v.Peek().String() == "" {
				t.Fatal("valid key was not recorded and named")
			}
		})
	}
}
