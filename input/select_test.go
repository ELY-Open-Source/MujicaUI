package input

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

var selectTestOptions = []SelectOption[string]{
	{Value: "apple", Label: "Apple"},
	{Value: "banana", Label: "Banana"},
	{Value: "blueberry", Label: "Blueberry"},
	{Value: "cherry", Label: "Cherry", Disabled: true},
	{Value: "date", Label: "Date"},
}

// selectShow opens a select and counts the caller's edits.
func selectShow(t *testing.T, value *ui.Signal[string], opts SelectOptions) (*ui.Tester, *int) {
	t.Helper()
	changes := new(int)
	return snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
		Select(value, selectTestOptions, opts).OnChange(func() { *changes++ })
	}), changes
}

func selectMany(n int) []SelectOption[int] {
	all := make([]SelectOption[int], n)
	for i := range all {
		all[i] = SelectOption[int]{Value: i, Label: fmt.Sprintf("Option %02d", i)}
	}
	return all
}

func selectWant(t *testing.T, when string, value *ui.Signal[string], v string, changes *int, n int) {
	t.Helper()
	if value.Peek() != v || *changes != n {
		t.Errorf("%s: value %q after %d changes, want %q after %d", when, value.Peek(), *changes, v, n)
	}
}

func TestSelectClickChooses(t *testing.T) {
	v := ui.NewSignal("")
	tt, changes := selectShow(t, v, SelectOptions{Label: "Fruit"})
	must(t, tt.Click("Select…"))
	if !tt.HasText("Apple") {
		t.Fatal("a click did not open the popup")
	}
	must(t, tt.Click("Banana"))
	selectWant(t, "chosen", v, "banana", changes, 1)
	if tt.HasText("Apple") || tt.HasText("Select…") || !tt.HasExactText("Banana") {
		t.Errorf("after the choice the window shows %q", tt.Texts())
	}
	must(t, tt.Click("Fruit"))
	row, ok := tt.AccessByRole(ui.RoleListItem, "Banana")
	if !ok {
		t.Fatal("the popup did not open again")
	}
	tt.ClickAt(row.Bounds.Center())
	selectWant(t, "chosen again", v, "banana", changes, 1)
	if tt.HasText("Apple") {
		t.Error("choosing the same option left the popup open")
	}
}

func TestSelectDisabledOptionNotChosen(t *testing.T) {
	v := ui.NewSignal("apple")
	tt, changes := selectShow(t, v, SelectOptions{})
	must(t, tt.Click("Apple"))
	must(t, tt.Click("Cherry"))
	selectWant(t, "click", v, "apple", changes, 0)
	// The arrows skip it: Banana, Blueberry, then Date.
	keys(tt, ui.KeyEscape, ui.KeyTab, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyEnter)
	selectWant(t, "arrows", v, "date", changes, 1)
	tt.Type("c")
	selectWant(t, "typed", v, "date", changes, 1)
}

func TestSelectKeyboard(t *testing.T) {
	v := ui.NewSignal("apple")
	tt, changes := selectShow(t, v, SelectOptions{Label: "Fruit"})
	keys(tt, ui.KeyTab)
	if !tt.Focused("Fruit") {
		t.Fatal("Tab did not reach the select")
	}
	for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnter, ui.KeySpace} {
		if keys(tt, k); !tt.HasText("Date") || !tt.Focused("Apple") {
			t.Errorf("key %v: open %v, focus on the choice %v", k, tt.HasText("Date"), tt.Focused("Apple"))
		}
		if keys(tt, ui.KeyDown, ui.KeyEscape); tt.HasText("Date") || !tt.Focused("Fruit") {
			t.Errorf("Escape after key %v: open %v, focus back %v", k, tt.HasText("Date"), tt.Focused("Fruit"))
		}
	}
	selectWant(t, "Escape", v, "apple", changes, 0)
	keys(tt, ui.KeyDown, ui.KeyDown, ui.KeyEnter)
	selectWant(t, "Down, Enter", v, "banana", changes, 1)
	keys(tt, ui.KeyEnter, ui.KeyEnd, ui.KeySpace)
	selectWant(t, "End, Space", v, "date", changes, 2)
	keys(tt, ui.KeyEnter, ui.KeyHome, ui.KeyEnter)
	selectWant(t, "Home, Enter", v, "apple", changes, 3)
	if !tt.Focused("Fruit") {
		t.Error("choosing did not give the focus back")
	}
}

func TestSelectTypeahead(t *testing.T) {
	v := ui.NewSignal("apple")
	tt, changes := selectShow(t, v, SelectOptions{})
	keys(tt, ui.KeyTab)
	for i, step := range []struct {
		pause time.Duration
		text  string
		want  string
		edits int
	}{
		{0, "b", "banana", 1}, {0, "b", "blueberry", 2}, {0, "c", "blueberry", 2}, {2 * time.Second, " ", "blueberry", 2},
		{0, "B", "banana", 3}, {0, "l", "blueberry", 4}, {2 * time.Second, "D", "date", 5}, {2 * time.Second, "d", "date", 5},
	} {
		tt.Advance(step.pause)
		tt.Type(step.text)
		selectWant(t, fmt.Sprintf("step %d, typed %q", i, step.text), v, step.want, changes, step.edits)
	}
	if tt.HasText("Apple") {
		t.Error("typing opened the popup")
	}
	keys(tt, ui.KeyDown, ui.KeyB)
	if !tt.Focused("Banana") {
		t.Error("a letter in the open popup did not move to its option")
	}
	selectWant(t, "typed while open", v, "date", changes, 5)
}

// TestSelectTypedPrefixEndsAsItTurnsOff turns off the field or its row.
func TestSelectTypedPrefixEndsAsItTurnsOff(t *testing.T) {
	for _, c := range []struct {
		by    string
		blur  bool
		value string
		edits int
	}{
		{"field", false, "banana", 1}, {"field", true, "banana", 1}, {"row", false, "banana", 1}, {"row", true, "banana", 1},
		{"nothing", true, "blueberry", 2},
	} {
		v, off, changes := ui.NewSignal("apple"), ui.NewSignal(false), 0
		is := func(what string) func() bool { return func() bool { return c.by == what && off.Get() } }
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
			ui.Row().Disabled(is("row")).Children(func() {
				Select(v, selectTestOptions, SelectOptions{Label: "Fruit"}).Disabled(is("field")).OnChange(func() { changes++ })
			})
			ui.Button("Other")
		})
		focus := func(label string) {
			t.Helper()
			if err := tt.Focus(label); err != nil {
				t.Fatal(err)
			}
		}
		focus("Fruit")
		tt.Type("b")
		selectWant(t, "typed b", v, "banana", &changes, 1)
		if c.blur {
			focus("Other")
		}
		for _, on := range []bool{true, false} {
			off.Set(on)
			tt.Frame()
		}
		focus("Fruit")
		tt.Type("l")
		selectWant(t, fmt.Sprintf("off by %s, blurred %v, typed l", c.by, c.blur), v, c.value, &changes, c.edits)
	}
}

func TestSelectTypeaheadTakesInputMethods(t *testing.T) {
	v, changes := ui.NewSignal(1), 0
	tt := snaptest.Open(t, 400, 400, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		Select(v, []SelectOption[int]{{Value: 1, Label: "苹果"}, {Value: 2, Label: "香蕉"}}, SelectOptions{Label: "水果"}).OnChange(func() { changes++ })
	})
	keys(tt, ui.KeyTab)
	if at, on := tt.TextCaret(); !on || at != (ui.Rect{W: 1, H: 36}) {
		t.Errorf("input methods compose at %v, active %v", at, on)
	}
	tt.Compose("xiang", 5)
	if v.Peek() != 1 {
		t.Error("a composition chose before it was committed")
	}
	if tt.Type("香"); v.Peek() != 2 || changes != 1 {
		t.Errorf("committed text chose %d after %d changes, want 2 after 1", v.Peek(), changes)
	}
}

func TestSelectClear(t *testing.T) {
	v := ui.NewSignal("date")
	tt, changes := selectShow(t, v, SelectOptions{Clearable: true, Label: "Fruit"})
	must(t, tt.Click("Clear"))
	selectWant(t, "button", v, "", changes, 1)
	if tt.HasText("Banana") || tt.HasText("Clear") || !tt.HasText("Select…") || !tt.Focused("Fruit") {
		t.Errorf("after the button the window shows %q, focus on the select %v", tt.Texts(), tt.Focused("Fruit"))
	}
	keys(tt, ui.KeyBackspace)
	selectWant(t, "Backspace on nothing", v, "", changes, 1)
	for i, k := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		v.Set("apple")
		tt.Frame()
		keys(tt, k)
		selectWant(t, fmt.Sprintf("key %v", k), v, "", changes, 2+i)
	}
	v.Set("apple")
	tt.Frame()
	keys(tt, ui.KeyDown, ui.KeyBackspace)
	selectWant(t, "Backspace in the popup", v, "", changes, 4)
	if !tt.HasText("Banana") {
		t.Error("Backspace closed the popup")
	}
	keys(tt, ui.KeyEscape)
	v.Set("apple")
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyBackspace)
	tt.Key(ui.Ctrl, ui.KeyDelete)
	selectWant(t, "with a modifier", v, "apple", changes, 4)
	v.Set("gone")
	tt.Frame()
	keys(tt, ui.KeyBackspace, ui.KeyDelete)
	selectWant(t, "a value no option holds", v, "gone", changes, 4)
	if keys(tt, ui.KeyTab); tt.Focused("Clear") {
		t.Error("the clear button is a Tab stop")
	}

	v = ui.NewSignal("apple")
	tt, changes = selectShow(t, v, SelectOptions{})
	keys(tt, ui.KeyTab, ui.KeyBackspace, ui.KeyDelete)
	selectWant(t, "not clearable", v, "apple", changes, 0)
}

func TestSelectFollowsFromOutside(t *testing.T) {
	v, options, changes := ui.NewSignal("apple"), ui.NewSignalFunc(selectTestOptions, nil), 0
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
		Select(v, options, SelectOptions{Label: "Fruit", Clearable: true}).OnChange(func() { changes++ })
	})
	v.Set("date")
	tt.Frame()
	if !tt.HasExactText("Date") || tt.HasText("Apple") {
		t.Errorf("a new value shows %q", tt.Texts())
	}
	must(t, tt.Click("Fruit"))
	v.Set("banana")
	options.Set([]SelectOption[string]{{Value: "fig", Label: "Fig"}, {Value: "banana", Label: "Plantain"}})
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"Fruit", "Plantain", "Clear", "Fruit", "Fig", "Plantain"}) {
		t.Errorf("new options show %q", got)
	}
	if row, _ := tt.AccessByRole(ui.RoleListItem, "Fig"); row.PosInSet != 1 || row.SetSize != 2 {
		t.Errorf("Fig is %d of %d", row.PosInSet, row.SetSize)
	}
	keys(tt, ui.KeyHome, ui.KeyEnter)
	if v.Peek() != "fig" || changes != 1 {
		t.Errorf("a new option gave %q after %d changes", v.Peek(), changes)
	}
	keys(tt, ui.KeyDown, ui.KeyHome)
	options.Set(selectTestOptions)
	if tt.Frame(); tt.HasText("Fig") {
		t.Errorf("old options stay: %q", tt.Texts())
	}
	if keys(tt, ui.KeyEnd, ui.KeyEnter); v.Peek() != "date" || changes != 2 {
		t.Errorf("after the highlighted option went the keys gave %q after %d changes, want date after 2", v.Peek(), changes)
	}
	v.Set("gone")
	tt.Frame()
	if !tt.HasText("Select…") || tt.HasText("Clear") {
		t.Errorf("a value no option holds shows %q", tt.Texts())
	}
}

func TestSelectEmptyAndDisabled(t *testing.T) {
	for text, opts := range map[string]SelectOptions{"No options": {}, "Bare": {Empty: "Bare"}} {
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(ui.NewSignal(""), []SelectOption[string](nil), opts) })
		if must(t, tt.Click("Select…")); !tt.HasExactText(text) {
			t.Errorf("no options show %q, want %q", tt.Texts(), text)
		}
	}
	off, v, changes := ui.NewSignal(true), ui.NewSignal("apple"), 0
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
		Select(v, selectTestOptions, SelectOptions{Clearable: true, Label: "Fruit"}).Disabled(off).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Fruit"))
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyBackspace)
	tt.Type("b")
	if tt.HasText("Banana") || v.Peek() != "apple" || changes != 0 {
		t.Errorf("disabled: shows %q, value %q, %d changes", tt.Texts(), v.Peek(), changes)
	}
	turn := func(on, popup bool) {
		t.Helper()
		off.Set(on)
		tt.Frame()
		tt.Frame()
		if tt.HasText("Banana") != popup {
			t.Errorf("disabled %v: popup shows %v, want %v", on, !popup, popup)
		}
	}
	turn(false, false)
	must(t, tt.Click("Fruit"))
	turn(false, true)
	turn(true, false)
	turn(false, false)
}

func TestSelectScrollsToTheChoice(t *testing.T) {
	v := ui.NewSignal(20)
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(v, selectMany(40), SelectOptions{Label: "Many"}) })
	seen := func(when, name string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok || row.Bounds.H != 36 {
			t.Errorf("%s: %s shows %v high, want 36", when, name, row.Bounds.H)
		}
	}
	must(t, tt.Click("Many"))
	seen("opened", "Option 20")
	keys(tt, ui.KeyEnd)
	seen("End", "Option 39")
	keys(tt, ui.KeyHome)
	seen("Home", "Option 00")
}

// The options scroll under a resting pointer.
func TestSelectKeysKeepTheHighlight(t *testing.T) {
	v := ui.NewSignal(0)
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(v, selectMany(40), SelectOptions{Label: "Many"}) })
	at := func(when, name string) {
		t.Helper()
		if !tt.Focused(name) {
			t.Errorf("%s: %s is not highlighted", when, name)
		}
	}
	must(t, tt.Click("Many"))
	at("opened", "Option 00")
	tt.MoveTo(ui.Point{X: 60, Y: 110})
	at("pointer moved", "Option 01")
	keys(tt, ui.KeyEnd)
	tt.Frame()
	at("End", "Option 39")
	tt.MoveTo(ui.Point{X: 60, Y: 111})
	if tt.Focused("Option 39") {
		t.Error("the pointer moved and highlighted nothing")
	}
	keys(tt, ui.KeyEnd)
	if keys(tt, ui.KeyEnter); v.Peek() != 39 {
		t.Errorf("End, Enter chose %d, want 39", v.Peek())
	}
}

// Escape hands the last highlight's ring to the field.
func TestSelectRingFollowsTheLastInput(t *testing.T) {
	for name, ring := range map[string]bool{"Banana": true, "Date": false} {
		var root ui.Element
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { root = Select(ui.NewSignal("apple"), selectTestOptions, SelectOptions{}) })
		keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown)
		row, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok || !tt.Focused("Banana") {
			t.Fatalf("%s shows %v, Banana highlighted %v", name, ok, tt.Focused("Banana"))
		}
		tt.MoveTo(row.Bounds.Center())
		if !tt.Focused(name) {
			t.Errorf("the pointer on %s does not highlight it", name)
		}
		if keys(tt, ui.KeyEscape); !root.Focused() || root.FocusVisible() != ring {
			t.Errorf("after the pointer on %s: field focused %v, ring %v, want %v", name, root.Focused(), root.FocusVisible(), ring)
		}
	}
}

// An option cut off at the edge must not scroll.
func TestSelectPointerDoesNotCreep(t *testing.T) {
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(ui.NewSignal(0), selectMany(40), SelectOptions{Label: "Many"}) })
	must(t, tt.Click("Many"))
	last, _ := tt.AccessByRole(ui.RoleListItem, "Option 07")
	if last.Bounds.H != 28 {
		t.Fatalf("Option 07 shows %v high, want 28 of 36", last.Bounds.H)
	}
	for i := range 8 {
		tt.MoveTo(ui.Point{X: 60 + float32(i%2), Y: last.Bounds.Y + 27})
		tt.Frame()
		if !tt.Focused("Option 07") {
			t.Fatalf("move %d took the highlight from Option 07", i)
		}
	}
	if now, _ := tt.AccessByRole(ui.RoleListItem, "Option 07"); now.Bounds != last.Bounds {
		t.Errorf("the pointer scrolled Option 07 from %v to %v", last.Bounds, now.Bounds)
	}
}

func TestSelectHighlightedOptionTurnsOff(t *testing.T) {
	v, options, changes := ui.NewSignal("banana"), ui.NewSignalFunc(selectTestOptions, nil), 0
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
		Select(v, options, SelectOptions{Label: "Fruit"}).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Fruit"))
	keys(tt, ui.KeyEnd)
	if !tt.Focused("Date") {
		t.Fatal("End did not reach Date")
	}
	off := slices.Clone(selectTestOptions)
	off[4].Disabled = true
	options.Set(off)
	tt.Frame()
	tt.Frame()
	keys(tt, ui.KeyHome, ui.KeyEnter)
	selectWant(t, "Home, Enter", v, "apple", &changes, 1)
}

func TestSelectChangedOptionsKeepTheHighlight(t *testing.T) {
	v, options, changes := ui.NewSignal("apple"), ui.NewSignalFunc(selectTestOptions, nil), 0
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
		Select(v, options, SelectOptions{Label: "Fruit"}).OnChange(func() { changes++ })
	})
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown, ui.KeyDown)
	renamed := slices.Clone(selectTestOptions)
	renamed[0].Label = "Golden apple"
	options.Set(renamed)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Golden apple") || !tt.Focused("Blueberry") {
		t.Errorf("new label shows %v, Blueberry highlighted %v", tt.HasText("Golden apple"), tt.Focused("Blueberry"))
	}
	keys(tt, ui.KeyDown, ui.KeyEnter)
	selectWant(t, "Down, Enter", v, "date", &changes, 1)
}

func TestSelectAccess(t *testing.T) {
	v := ui.NewSignal("banana")
	tt, _ := selectShow(t, v, SelectOptions{Label: "Fruit", Clearable: true})
	field, ok := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
	if !ok || field.Value != "Banana" || field.Expanded || !field.Focusable {
		t.Errorf("closed field: found %v, %+v", ok, field)
	}
	must(t, tt.Click("Fruit"))
	if field, _ = tt.AccessByRole(ui.RolePopUpButton, "Fruit"); !field.Expanded {
		t.Error("the open field is not expanded")
	}
	for i, o := range selectTestOptions {
		row, ok := tt.AccessByRole(ui.RoleListItem, o.Label)
		if !ok || row.PosInSet != i+1 || row.SetSize != len(selectTestOptions) || row.Disabled != o.Disabled || row.Selected != (o.Value == "banana") {
			t.Errorf("option %s: found %v, %+v", o.Label, ok, row)
		}
	}
}
