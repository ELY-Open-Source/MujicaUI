package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func TestIconButtonClickByNameAndKeyboard(t *testing.T) {
	n := 0
	tt := open(t, 300, 200, func() {
		ui.Row().Children(func() {
			IconButton(icons.Must("settings"), "Settings", func() { n++ }, IconButtonOptions{Variant: fixed(Ghost)})
		})
	})
	must(t, tt.Click("Settings"))
	tt.Key(0, ui.KeyEnter)
	if n != 2 {
		t.Fatalf("clicks %d", n)
	}
	if b := access(t, tt, "Settings").Bounds; b.W != 36 || b.H != 36 {
		t.Fatalf("size %vx%v, want 36 square", b.W, b.H)
	}
}

func TestIconButtonBlockedStates(t *testing.T) {
	for _, disabled := range []bool{true, false} {
		n := 0
		tt := open(t, 300, 200, func() {
			IconButton(icons.Must("trash-2"), "Delete", func() { n++ }, IconButtonOptions{Loading: fixed(!disabled)}).Disabled(disabled)
		})
		_ = tt.Click("Delete")
		keys(tt, ui.KeyTab, ui.KeySpace)
		if n != 0 {
			t.Fatalf("disabled %v: clicked %d", disabled, n)
		}
		if b := onlyButton(t, tt).Bounds; b.H != 36 {
			t.Fatalf("disabled %v: size %vx%v, want 36 high", disabled, b.W, b.H)
		}
	}
}

func TestIconButtonStaysSquareInATightRow(t *testing.T) {
	tt := open(t, 60, 80, func() {
		ui.Row().Style(s.Width(60)).Children(func() {
			IconButton(icons.Must("plus"), "Add", func() {}, IconButtonOptions{})
			IconButton(icons.Must("x"), "Close", func() {}, IconButtonOptions{})
		})
	})
	if b := access(t, tt, "Add").UnclippedBounds; b.W != 36 || b.H != 36 {
		t.Fatalf("size %vx%v, want 36 square", b.W, b.H)
	}
}

func TestIconButtonFollowsIconNameAndVariant(t *testing.T) {
	icon, name, variant := ui.NewSignal(icons.Must("play")), ui.NewSignal("Play"), ui.NewSignal(Primary)
	tt := open(t, 300, 200, func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			IconButton(icon, name, func() {}, IconButtonOptions{Variant: variant.Get})
		})
	})
	first := picture(t, tt)
	icon.Set(icons.Must("pause"))
	second := picture(t, tt)
	variant.Set(Danger)
	third := picture(t, tt)
	if bytes.Equal(first, second) || bytes.Equal(second, third) {
		t.Fatal("icon or variant did not follow")
	}
	name.Set("Pause")
	tt.Frame()
	if info := access(t, tt, "Pause"); info.Description != "Pause" {
		t.Fatalf("tooltip %q does not follow the name", info.Description)
	}
	panicsLater(t, tt, "mujica: IconButton needs an action name", func() { name.Set("") })
	name.Set("Play")
	panicsLater(t, tt, "mujica: IconButton needs an icon", func() { icon.Set(nil) })
	icon.Set(icons.Must("play"))
}

func TestIconButtonTooltip(t *testing.T) {
	tt := open(t, 300, 200, func() {
		IconButton(icons.Must("x"), "Close", func() {}, IconButtonOptions{Tooltip: "Close (Esc)"})
	})
	if got := access(t, tt, "Close").Description; got != "Close (Esc)" {
		t.Fatalf("tooltip %q", got)
	}
}

func TestIconButtonPanics(t *testing.T) {
	const bare, unnamed = "mujica: IconButton needs an icon", "mujica: IconButton needs an action name"
	icon, none := icons.Must("x"), (*ui.SVG)(nil)
	panics(t, unnamed, func() { IconButton(icon, "", func() {}, IconButtonOptions{}) })
	panics(t, unnamed, func() { IconButton(icon, (func() string)(nil), func() {}, IconButtonOptions{}) })
	panics(t, bare, func() { IconButton(none, "Close", func() {}, IconButtonOptions{}) })
	panics(t, bare, func() { IconButton(func() *ui.SVG { return nil }, "Close", func() {}, IconButtonOptions{}) })
	panics(t, `mujica: IconButton "Close" requires non-nil onClick`, func() { IconButton(icon, "Close", nil, IconButtonOptions{}) })
}

func TestIconButtonSnapshot(t *testing.T) {
	snapshot(t, "icon_button", 360, 90, func() {
		ui.Row().Style(s.Padding(24), s.Gap(12)).Children(func() {
			add := func(icon, name string, opts IconButtonOptions) ui.Element {
				return IconButton(icons.Must(icon), name, func() {}, opts)
			}
			add("plus", "Add", IconButtonOptions{})
			add("settings", "Settings", IconButtonOptions{Variant: fixed(Secondary)})
			add("star", "Favorite", IconButtonOptions{Variant: fixed(Outline)})
			add("copy", "Copy", IconButtonOptions{Variant: fixed(Ghost)})
			add("trash-2", "Delete", IconButtonOptions{Variant: fixed(Danger)})
			add("refresh-cw", "Refresh", IconButtonOptions{Loading: fixed(true)})
			add("lock", "Lock", IconButtonOptions{}).Disabled(true)
		})
	})
}
