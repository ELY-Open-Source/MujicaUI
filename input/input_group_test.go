package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestInputGroupTypingAndButtons(t *testing.T) {
	value, clicked, submitted, changes := ui.NewSignal(""), []string{}, 0, 0
	tt := open(t, 500, 120, func() {
		root, _ := InputGroup(value, InputGroupOptions{
			Prefix: "https://", Suffix: ".com", Label: "Site",
			Buttons: []InputGroupButton{{ID: "clear", Label: "Clear", Icon: icons.Must("x"), IconOnly: true}, {ID: "go", Label: "Go"}},
			OnAction: func(id string) {
				clicked = append(clicked, id)
				if id == "clear" {
					value.Set("")
				}
			},
			OnSubmit: func() { submitted++ },
		})
		root.OnChange(func() { changes++ })
	})
	must(t, tt.Click("Site"))
	tt.Type("mujica")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "mujica" || submitted != 1 || changes != 1 {
		t.Fatalf("value %q submitted %d changes %d", value.Peek(), submitted, changes)
	}
	must(t, tt.Click("Go"))
	must(t, tt.Click("Clear"))
	if !slices.Equal(clicked, []string{"go", "clear"}) || value.Peek() != "" || changes != 1 {
		t.Fatalf("clicked %v value %q changes %d", clicked, value.Peek(), changes)
	}
	if got := access(t, tt, "Site").Value; got != "" {
		t.Fatalf("the cleared field shows %q", got)
	}
	if !tt.HasText("https://") || !tt.HasText(".com") {
		t.Fatal("addons missing")
	}
}

func TestInputGroupTabOrder(t *testing.T) {
	tt := open(t, 500, 120, func() {
		InputGroup(ui.NewSignal(""), InputGroupOptions{Label: "Query", Buttons: []InputGroupButton{{ID: "back", Label: "Back", Leading: true}, {ID: "go", Label: "Search"}}})
	})
	for _, want := range []string{"Back", "Query", "Search"} {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(want) {
			t.Fatalf("Tab did not reach %s next", want)
		}
	}
}

func TestInputGroupBlockedStates(t *testing.T) {
	for _, disabled := range []bool{true, false} {
		value, clicked, submitted := ui.NewSignal("abc"), 0, 0
		tt := open(t, 400, 100, func() {
			root, _ := InputGroup(value, InputGroupOptions{Label: "Code", ReadOnly: fixed(!disabled), OnSubmit: func() { submitted++ },
				Buttons: []InputGroupButton{{ID: "copy", Label: "Copy"}}, OnAction: func(string) { clicked++ }})
			root.Disabled(disabled)
		})
		must(t, tt.Click("Code"))
		tt.Type("zz")
		tt.Key(0, ui.KeyEnter)
		must(t, tt.Click("Copy"))
		if value.Peek() != "abc" || submitted != 0 {
			t.Fatalf("disabled %v: value %q submitted %d", disabled, value.Peek(), submitted)
		}
		if disabled && clicked != 0 {
			t.Fatal("disabled button clicked")
		}
		if !disabled && clicked != 1 {
			t.Fatal("read-only group blocked its button")
		}
	}
}

func TestInputGroupButtonDisabledFollows(t *testing.T) {
	off, clicked := ui.NewSignal(true), 0
	tt := open(t, 400, 100, func() {
		InputGroup(ui.NewSignal(""), InputGroupOptions{Label: "Code", OnAction: func(string) { clicked++ },
			Buttons: []InputGroupButton{{ID: "copy", Label: "Copy", Disabled: off.Get}}})
	})
	must(t, tt.Click("Copy"))
	off.Set(false)
	tt.Frame()
	must(t, tt.Click("Copy"))
	if clicked != 1 {
		t.Fatalf("clicked %d, want the one after turning on", clicked)
	}
}

func TestInputGroupPanics(t *testing.T) {
	for want, buttons := range map[string][]InputGroupButton{
		"mujica: InputGroupButton IconOnly needs an Icon":                 {{ID: "a", Label: "A", IconOnly: true}},
		"mujica: InputGroupButton needs a Label":                          {{ID: "a"}},
		`mujica: InputGroup "Code" duplicate key a (keys must be unique)`: {{ID: "a", Label: "A"}, {ID: "a", Label: "B"}},
	} {
		panics(t, want, func() { InputGroup(ui.NewSignal(""), InputGroupOptions{Label: "Code", Buttons: buttons}) })
	}
}

func TestInputGroupSnapshot(t *testing.T) {
	snapshot(t, "input_group", 520, 200, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
			InputGroup(ui.NewSignal("mujica"), InputGroupOptions{Prefix: "https://", Suffix: ".com", Label: "Site"})
			InputGroup(ui.NewSignal(""), InputGroupOptions{Placeholder: "Search the archive", Label: "Search",
				Buttons: []InputGroupButton{{ID: "s", Label: "Search", Icon: icons.Must("search"), IconOnly: true, Leading: true}, {ID: "g", Label: "Go"}}})
			InputGroup(ui.NewSignal("bad value"), InputGroupOptions{Invalid: fixed(true), Suffix: "kg", Label: "Weight"})
		})
	})
}

// Input queued while focused must not edit a group disabled since.
func TestInputGroupDisabledAfterFocus(t *testing.T) {
	value, disabled, changes := ui.NewSignal("abc"), ui.NewSignal(false), 0
	tt := open(t, 400, 100, func() {
		ui.Column().Disabled(disabled).Children(func() {
			root, _ := InputGroup(value, InputGroupOptions{Label: "Code"})
			root.OnChange(func() { changes++ })
		})
	})
	must(t, tt.Click("Code"))
	disabled.Set(true)
	tt.Type("zz")
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if value.Peek() != "abc" || changes != 0 {
		t.Fatalf("value %q changes %d", value.Peek(), changes)
	}
}

func TestInputGroupHitAreasCompact(t *testing.T) {
	tt := snaptest.Open(t, 400, 100, core.Settings{Density: theme.Compact}, ui.TesterOptions{}, func() {
		InputGroup(ui.NewSignal(""), InputGroupOptions{Label: "Query", Buttons: []InputGroupButton{{ID: "x", Label: "Clear", Icon: icons.Must("x"), IconOnly: true}}})
	})
	if r, ok := tt.Find("Clear"); !ok || r.W < 28 || r.H < 28 {
		t.Fatalf("button %v", r)
	}
}

// Cut and paste after disabling a field with a selection change neither value nor clipboard.
func TestInputGroupDisabledEditCommands(t *testing.T) {
	value, disabled, changes := ui.NewSignal("secret"), ui.NewSignal(false), 0
	tt := open(t, 400, 100, func() {
		root, _ := InputGroup(value, InputGroupOptions{Label: "Code"})
		root.OnChange(func() { changes++ }).Disabled(disabled)
	})
	must(t, tt.Click("Code"))
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("clip")
	disabled.Set(true)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyX)
	tt.Command("cut")
	tt.Command("paste")
	tt.Command("undo")
	tt.Frame()
	if value.Peek() != "secret" || tt.Clipboard() != "clip" || changes != 0 {
		t.Fatalf("value %q clipboard %q changes %d", value.Peek(), tt.Clipboard(), changes)
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if value.Peek() != "secret" || tt.Clipboard() != "clip" || changes != 0 {
		t.Fatalf("after enabling: value %q clipboard %q", value.Peek(), tt.Clipboard())
	}
}
