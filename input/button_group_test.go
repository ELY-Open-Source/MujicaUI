package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

var buttonGroupTestItems = []ButtonGroupItem{{ID: "l", Label: "Left"}, {ID: "c", Label: "Center", Disabled: true}, {ID: "r", Label: "Right"}}

func TestButtonGroupClickAndArrows(t *testing.T) {
	var got []string
	tt := open(t, 400, 200, func() {
		ButtonGroup(buttonGroupTestItems, func(id string) { got = append(got, id) }, ButtonGroupOptions{Label: "Align"})
	})
	must(t, tt.Click("Center"))
	must(t, tt.Click("Left"))
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Right") {
		t.Fatal("Right arrow did not skip the disabled item to Right")
	}
	keys(tt, ui.KeyEnter, ui.KeyRight)
	if !tt.Focused("Left") {
		t.Fatal("arrows do not wrap round")
	}
	if !slices.Equal(got, []string{"l", "r"}) {
		t.Fatalf("clicked %v, want [l r]", got)
	}
}

func TestButtonGroupOneTabStop(t *testing.T) {
	tt := open(t, 400, 300, func() {
		ButtonGroup(buttonGroupTestItems, func(string) {}, ButtonGroupOptions{Vertical: true})
		Button("After", func() {}, ButtonOptions{})
	})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Left") {
		t.Fatal("Tab did not enter the group")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Right") {
		t.Fatal("Down did not move in a vertical group")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave the group")
	}
}

func TestButtonGroupDisabledGroup(t *testing.T) {
	n := 0
	tt := open(t, 400, 200, func() {
		ButtonGroup(buttonGroupTestItems, func(string) { n++ }, ButtonGroupOptions{}).Disabled(true)
	})
	must(t, tt.Click("Left"))
	keys(tt, ui.KeyTab, ui.KeyEnter)
	if n != 0 {
		t.Fatalf("disabled group clicked %d", n)
	}
}

func TestButtonGroupFollowsItems(t *testing.T) {
	items := ui.NewSignalFunc(buttonGroupTestItems, nil)
	tt := open(t, 400, 200, func() { ButtonGroup(items, func(string) {}, ButtonGroupOptions{}) })
	must(t, tt.Click("Right"))
	items.Set([]ButtonGroupItem{{ID: "r", Label: "End"}, {ID: "n", Label: "New"}})
	tt.Frame()
	if !tt.Focused("End") || !tt.HasText("New") || tt.HasText("Left") {
		t.Fatalf("texts %q, End focused %v", tt.Texts(), tt.Focused("End"))
	}
	items.Set(nil)
	tt.Frame()
	if len(tt.Texts()) != 0 {
		t.Fatalf("an emptied group shows %q", tt.Texts())
	}
}

func TestButtonGroupPanics(t *testing.T) {
	none := func(string) {}
	for want, items := range map[string][]ButtonGroupItem{
		"mujica: ButtonGroup needs items":                                   nil,
		"mujica: ButtonGroupItem needs a Label or an Icon":                  {{ID: "a"}},
		"mujica: icon-only ButtonGroupItem needs a Name":                    {{ID: "a", Icon: icons.Must("bold")}},
		`mujica: ButtonGroup "Align" duplicate key a (keys must be unique)`: {{ID: "a", Label: "A"}, {ID: "a", Label: "B"}},
	} {
		panics(t, want, func() { ButtonGroup(items, none, ButtonGroupOptions{Label: "Align"}) })
	}
	panics(t, `mujica: ButtonGroup "Align" requires non-nil onClick`, func() {
		ButtonGroup(buttonGroupTestItems, nil, ButtonGroupOptions{Label: "Align"})
	})
}

func TestButtonGroupSnapshot(t *testing.T) {
	none := func(string) {}
	snapshot(t, "button_group", 420, 200, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24), s.Align(s.Start)).Children(func() {
			ButtonGroup([]ButtonGroupItem{{ID: "d", Label: "Day"}, {ID: "w", Label: "Week"}, {ID: "m", Label: "Month", Disabled: true}}, none, ButtonGroupOptions{})
			ButtonGroup([]ButtonGroupItem{
				{ID: "b", Icon: icons.Must("bold"), Name: "Bold"},
				{ID: "i", Icon: icons.Must("italic"), Name: "Italic"},
				{ID: "u", Icon: icons.Must("underline"), Name: "Underline"},
			}, none, ButtonGroupOptions{Vertical: true})
		})
	})
}
