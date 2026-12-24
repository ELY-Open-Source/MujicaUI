package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func TestTogglePressAndRelease(t *testing.T) {
	on, changes := ui.NewSignal(false), 0
	tt := open(t, 300, 120, func() { Toggle(on, "Bold", ToggleOptions{}).OnChange(func() { changes++ }) })
	must(t, tt.Click("Bold"))
	if !on.Peek() || changes != 1 {
		t.Fatalf("click: on=%v changes=%d", on.Peek(), changes)
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() || changes != 2 {
		t.Fatalf("Space: on=%v changes=%d", on.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if !on.Peek() || changes != 3 {
		t.Fatalf("Enter: on=%v changes=%d", on.Peek(), changes)
	}
}

func TestToggleFollowsValueAndLabel(t *testing.T) {
	on, label, changes := ui.NewSignal(false), ui.NewSignal("Bold"), 0
	tt := open(t, 300, 120, func() { Toggle(on, label, ToggleOptions{}).OnChange(func() { changes++ }) })
	off := picture(t, tt)
	on.Set(true)
	if bytes.Equal(off, picture(t, tt)) || !access(t, tt, "Bold").Checked {
		t.Error("a value set from outside does not show")
	}
	label.Set("Strong")
	tt.Frame()
	if !tt.HasText("Strong") || changes != 0 {
		t.Errorf("shows %q, OnChange ran %d times", tt.Texts(), changes)
	}
}

func TestToggleIconOnlyNamed(t *testing.T) {
	on := ui.NewSignal(false)
	tt := open(t, 300, 120, func() { Toggle(on, "", ToggleOptions{Icon: icons.Must("bold"), Label: "Bold text"}) })
	must(t, tt.Click("Bold text"))
	if !on.Peek() {
		t.Fatal("icon toggle not pressed")
	}
}

func TestToggleDisabled(t *testing.T) {
	on := ui.NewSignal(false)
	tt := open(t, 300, 120, func() { Toggle(on, "Bold", ToggleOptions{}).Disabled(true) })
	_ = tt.Click("Bold")
	keys(tt, ui.KeyTab, ui.KeySpace)
	if on.Peek() {
		t.Fatal("a disabled toggle turned")
	}
}

func TestTogglePanics(t *testing.T) {
	const nameless = "mujica: Toggle needs a label or Label"
	panics(t, nameless, func() { Toggle(ui.NewSignal(false), "", ToggleOptions{}) })
	panics(t, nameless, func() { Toggle(ui.NewSignal(false), (func() string)(nil), ToggleOptions{}) })
	panics(t, `mujica: Toggle "Bold" requires non-nil value signal`, func() { Toggle(nil, "Bold", ToggleOptions{}) })
	panics(t, nameless, func() { Toggle(ui.NewSignal(false), fixed(""), ToggleOptions{}) })
	label := ui.NewSignal("Bold")
	tt := open(t, 300, 100, func() { Toggle(ui.NewSignal(false), label, ToggleOptions{}) })
	panicsLater(t, tt, nameless, func() { label.Set("") })
}

func TestToggleSnapshot(t *testing.T) {
	snapshot(t, "toggle", 480, 90, func() {
		on, off := ui.NewSignal(true), ui.NewSignal(false)
		ui.Row().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			Toggle(on, "Bold", ToggleOptions{Icon: icons.Must("bold")})
			Toggle(off, "Italic", ToggleOptions{Icon: icons.Must("italic")})
			Toggle(on, "", ToggleOptions{Icon: icons.Must("underline"), Label: "Underline"})
			Toggle(on, "Locked", ToggleOptions{}).Disabled(true)
		})
	})
}
