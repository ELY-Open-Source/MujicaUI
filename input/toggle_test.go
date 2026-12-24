//go:build mujica_old

package input

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

func TestTogglePressAndRelease(t *testing.T) {
	on, changes := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if Toggle(c, &on, "Bold", ToggleOptions{}).Changed() {
			changes++
		}
	}, 300, 120)
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !on {
		t.Fatal("click did not press it")
	}
	tt.Key(0, ui.KeySpace)
	if on || changes != 2 {
		t.Fatalf("on=%v changes=%d", on, changes)
	}
}

func TestToggleIconOnlyNamed(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		core.Use(c, core.Settings{})
		Toggle(c, &on, "", ToggleOptions{Icon: icons.Must("bold"), Label: "Bold text"})
	}, 300, 120)
	if err := tt.Click("Bold text"); err != nil {
		t.Fatal(err)
	}
	if !on {
		t.Fatal("icon toggle not pressed")
	}
}

func TestToggleNeedsName(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a nameless toggle")
		}
	}()
	on := false
	ui.Render(func(c *ui.Context) {
		core.Use(c, core.Settings{})
		Toggle(c, &on, "", ToggleOptions{})
	}, 100, 100, 1)
}

func TestToggleSnapshot(t *testing.T) {
	snapshot(t, "toggle", 480, 90, func(c *ui.Context) {
		on, off := true, false
		ui.Row(c).Padding(20).Gap(12).Children(func() {
			Toggle(c, &on, "Bold", ToggleOptions{Icon: icons.Must("bold")})
			Toggle(c, &off, "Italic", ToggleOptions{Icon: icons.Must("italic")})
			Toggle(c, &on, "", ToggleOptions{Icon: icons.Must("underline"), Label: "Underline"})
			Toggle(c, &on, "Locked", ToggleOptions{Disabled: true})
		})
	})
}
