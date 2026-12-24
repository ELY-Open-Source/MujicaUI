package input

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var multiSelectTestOptions = []SelectOption[int]{
	{Value: 1, Label: "Rose"},
	{Value: 2, Label: "Lily"},
	{Value: 3, Label: "Iris"},
	{Value: 4, Label: "Violet", Disabled: true},
	{Value: 5, Label: "Lilac"},
}

func multiSelectValues(v ...int) *ui.Signal[[]int] { return ui.NewSignalFunc(v, slices.Equal[[]int]) }

// multiSelectShow opens a MultiSelect of any options and counts the caller's edits.
func multiSelectShow[V ui.ListValue[SelectOption[int]]](t *testing.T, values *ui.Signal[[]int], options V, opts MultiSelectOptions) (*ui.Tester, *int) {
	t.Helper()
	changes := new(int)
	return snaptest.Open(t, 500, 500, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			MultiSelect(values, options, opts).OnChange(func() { *changes++ })
		})
	}), changes
}

func multiSelectWant(t *testing.T, when string, values *ui.Signal[[]int], want []int, changes *int, n int) {
	t.Helper()
	if !slices.Equal(values.Peek(), want) || *changes != n {
		t.Errorf("%s: values %v after %d changes, want %v after %d", when, values.Peek(), *changes, want, n)
	}
}

func TestMultiSelectCheckAndRemove(t *testing.T) {
	v := multiSelectValues()
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"})
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Iris"))
	multiSelectWant(t, "Iris", v, []int{3}, changes, 1)
	must(t, tt.Click("Rose"))
	must(t, tt.Click("Violet"))
	multiSelectWant(t, "Rose and a disabled option", v, []int{3, 1}, changes, 2)
	keys(tt, ui.KeyEscape)
	if tt.HasText("Lily") {
		t.Fatal("Escape did not close")
	}
	must(t, tt.Click("Remove Iris"))
	multiSelectWant(t, "removed", v, []int{1}, changes, 3)
	if tt.HasText("Lily") || tt.HasText("Iris") {
		t.Errorf("after the removal the window shows %q", tt.Texts())
	}
}

func TestMultiSelectSearchAndSelectAll(t *testing.T) {
	v := multiSelectValues()
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{})
	must(t, tt.Click("Select…"))
	tt.Type("li")
	if tt.HasText("Rose") || !tt.HasText("Lily") || !tt.HasText("Lilac") {
		t.Fatalf("filter shows %v", tt.Texts())
	}
	must(t, tt.Click("Select all"))
	multiSelectWant(t, "select all of matches", v, []int{2, 5}, changes, 1)
	must(t, tt.Click("Select all"))
	multiSelectWant(t, "second select all", v, nil, changes, 2)
	must(t, tt.Click("Search"))
	tt.Type("zz")
	if !tt.HasText("No results") || tt.HasText("Select all") {
		t.Fatalf("no results show %q", tt.Texts())
	}
	keys(tt, ui.KeyEscape)
	must(t, tt.Click("Select…"))
	if !tt.HasText("Rose") || !tt.Focused("Search") {
		t.Errorf("opened again: the old search filters, or it has no focus: %q", tt.Texts())
	}
}

func TestMultiSelectAllTellsItsState(t *testing.T) {
	v := multiSelectValues()
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"})
	must(t, tt.Click("Flowers"))
	state := func(when string, checked, mixed bool) {
		t.Helper()
		all, ok := tt.AccessByRole(ui.RoleCheckBox, "Select all")
		if !ok || all.Checked != checked || all.Mixed != mixed {
			t.Errorf("%s: found %v, checked %v, mixed %v; want %v, %v", when, ok, all.Checked, all.Mixed, checked, mixed)
		}
	}
	state("none", false, false)
	must(t, tt.Click("Rose"))
	state("one", false, true)
	must(t, tt.Click("Select all"))
	multiSelectWant(t, "from mixed", v, []int{1, 2, 3, 5}, changes, 2)
	state("every enabled one", true, false)
	if rose, ok := tt.AccessByRole(ui.RoleCheckBox, "Rose"); !ok || !rose.Checked {
		t.Errorf("Rose: found %v, checked %v", ok, rose.Checked)
	}
	if violet, ok := tt.AccessByRole(ui.RoleCheckBox, "Violet"); !ok || violet.Checked || !violet.Disabled {
		t.Errorf("Violet: found %v, checked %v, disabled %v", ok, violet.Checked, violet.Disabled)
	}
}

func TestMultiSelectLimit(t *testing.T) {
	v := multiSelectValues(1)
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Max: 2})
	must(t, tt.Click("Rose"))
	must(t, tt.Click("Select all"))
	multiSelectWant(t, "select all past the limit", v, []int{1, 2}, changes, 1)
	if !tt.HasText("2 of 2 chosen") {
		t.Fatal("limit note missing")
	}
	must(t, tt.Click("Lilac"))
	must(t, tt.Click("Select all"))
	multiSelectWant(t, "at the limit", v, []int{1, 2}, changes, 1)
	must(t, tt.Click("Search"))
	tt.Type("lilac")
	if all, _ := tt.AccessByRole(ui.RoleCheckBox, "Select all"); !all.Disabled {
		t.Error("Select all of what the limit refuses is not disabled")
	}
	if keys(tt, ui.KeyDown); !tt.Focused("Search") {
		t.Error("Down left the search though nothing below it takes the focus")
	}
}

func TestMultiSelectKeyboard(t *testing.T) {
	v := multiSelectValues()
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"})
	keys(tt, ui.KeyTab)
	for _, k := range []ui.Key{ui.KeyEnter, ui.KeySpace, ui.KeyDown} {
		if keys(tt, k); !tt.Focused("Search") {
			t.Fatalf("key %v: search not focused on open", k)
		}
		if keys(tt, ui.KeyEscape); !tt.Focused("Flowers") || tt.HasText("Rose") {
			t.Fatalf("Escape after key %v: focus back %v, open %v", k, tt.Focused("Flowers"), tt.HasText("Rose"))
		}
	}
	keys(tt, ui.KeyEnter)
	at := func(when, name string) {
		t.Helper()
		if !tt.Focused(name) {
			t.Errorf("%s: %s has no focus", when, name)
		}
	}
	keys(tt, ui.KeyDown)
	at("Down in the search", "Select all")
	keys(tt, ui.KeyDown, ui.KeySpace, ui.KeyDown, ui.KeySpace)
	multiSelectWant(t, "Space", v, []int{1, 2}, changes, 2)
	at("a checked row", "Lily")
	keys(tt, ui.KeyDown, ui.KeyDown)
	at("past a disabled row", "Lilac")
	keys(tt, ui.KeyDown)
	at("round from the last", "Select all")
	keys(tt, ui.KeyUp)
	at("Up from the first", "Lilac")
	keys(tt, ui.KeyHome)
	at("Home", "Select all")
	keys(tt, ui.KeyEnd)
	at("End", "Lilac")
	keys(tt, ui.KeyEscape)
	at("Escape", "Flowers")
	keys(tt, ui.KeyBackspace)
	multiSelectWant(t, "Backspace", v, []int{1}, changes, 3)
	tt.Key(ui.Shift, ui.KeyBackspace)
	multiSelectWant(t, "with a modifier", v, []int{1}, changes, 3)
	keys(tt, ui.KeyBackspace, ui.KeyBackspace)
	multiSelectWant(t, "Backspace on nothing", v, nil, changes, 4)
}

func TestMultiSelectClickMovesTheFocus(t *testing.T) {
	v := multiSelectValues()
	tt, _ := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"})
	must(t, tt.Click("Flowers"))
	must(t, tt.Click("Lily"))
	if !tt.Focused("Lily") {
		t.Fatal("a click on a row did not focus it")
	}
	if keys(tt, ui.KeyDown); !tt.Focused("Iris") {
		t.Error("the keys do not go on from the clicked row")
	}
	if must(t, tt.Click("Flowers")); tt.HasText("Rose") {
		t.Error("a click on the field left its popup open")
	}
}

func TestMultiSelectCollapsesTags(t *testing.T) {
	v := multiSelectValues(1, 2, 3, 5)
	tt, changes := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{MaxTags: 2})
	if !tt.HasText("+2") || tt.HasText("Iris") {
		t.Fatalf("texts %v", tt.Texts())
	}
	must(t, tt.Click("Remove Rose"))
	multiSelectWant(t, "removed", v, []int{2, 3, 5}, changes, 1)
	if !tt.HasText("+1") || !tt.HasText("Iris") || tt.HasText("Rose") {
		t.Errorf("after the removal the tags show %q", tt.Texts())
	}
	v = multiSelectValues(1, 2, 3, 5)
	if tt, _ = multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{}); !tt.HasText("Iris") || !tt.HasText("+1") {
		t.Errorf("three tags are the default, not %q", tt.Texts())
	}
}

func TestMultiSelectClipsTagsInANarrowField(t *testing.T) {
	k := theme.Light()
	for width, want := range map[s.Length]s.Color{180: k.Surface, 360: k.Selection} {
		tt := snaptest.Open(t, 400, 100, core.Settings{}, ui.TesterOptions{}, func() {
			MultiSelect(multiSelectValues(1, 2, 3), multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"}).Style(s.Width(width))
		})
		// In a field of 180 this is the gap of 8 before the chevron; the third tag spans it where it has room.
		if got := tt.Image().RGBAAt(152, 11); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("a field of %v has %v past its third tag's text, want %v", width, got, want)
		}
	}
}

func TestMultiSelectFollowsFromOutside(t *testing.T) {
	v, options := multiSelectValues(), ui.NewSignalFunc(multiSelectTestOptions, nil)
	tt, changes := multiSelectShow(t, v, options, MultiSelectOptions{Label: "Flowers", Max: 3})
	v.Set([]int{5, 1})
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"Flowers", "Lilac", "Remove Lilac", "Rose", "Remove Rose"}) {
		t.Errorf("new values show %q", got)
	}
	must(t, tt.Click("Flowers"))
	checked := func(name string) bool {
		t.Helper()
		box, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok {
			t.Fatalf("no check box %s", name)
		}
		return box.Checked
	}
	v.Set([]int{2})
	tt.Frame()
	if checked("Rose") || !checked("Lily") || !tt.HasText("1 of 3 chosen") {
		t.Errorf("open: Rose %v, Lily %v, texts %q", checked("Rose"), checked("Lily"), tt.Texts())
	}
	keys(tt, ui.KeyDown, ui.KeyDown, ui.KeyDown)
	renamed := slices.Clone(multiSelectTestOptions)
	renamed[1].Label = "Tiger lily"
	options.Set(renamed)
	tt.Frame()
	if !tt.Focused("Tiger lily") || !tt.HasText("Remove Tiger lily") {
		t.Errorf("a new label: focus kept %v, texts %q", tt.Focused("Tiger lily"), tt.Texts())
	}
	if *changes != 0 {
		t.Errorf("changes from outside were heard as %d edits", *changes)
	}
}

func TestMultiSelectDisabled(t *testing.T) {
	v, off, changes := multiSelectValues(1, 2), ui.NewSignal(true), 0
	tt := snaptest.Open(t, 500, 500, core.Settings{}, ui.TesterOptions{}, func() {
		MultiSelect(v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"}).Disabled(off).OnChange(func() { changes++ })
	})
	second := func() float32 {
		t.Helper()
		at, ok := tt.Find("Lily")
		if !ok {
			t.Fatal("no second tag")
		}
		return at.X
	}
	without := second()
	must(t, tt.Click("Flowers"))
	keys(tt, ui.KeyTab, ui.KeyBackspace, ui.KeyDown)
	multiSelectWant(t, "disabled", v, []int{1, 2}, &changes, 0)
	if tt.HasText("Iris") {
		t.Fatal("a disabled field opened")
	}
	off.Set(false)
	tt.Frame()
	// A cross of 18 and its gap of 2.
	if with := second(); with-without != 20 {
		t.Errorf("the second tag is at %v with crosses and %v without, want 20 between", with, without)
	}
	must(t, tt.Click("Flowers"))
	if !tt.HasText("Iris") {
		t.Fatal("the popup did not open")
	}
	off.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Iris") {
		t.Error("the popup stays though its field turned off")
	}
}

// TestMultiSelectKeysScrollWhenAllIsOff leaves the pointer away from the list.
func TestMultiSelectKeysScrollWhenAllIsOff(t *testing.T) {
	off := selectMany(40)
	for i := range off {
		off[i].Disabled = true
	}
	for name, c := range map[string]struct {
		options []SelectOption[int]
		chosen  []int
		max     int
		at      string
	}{
		"disabled": {options: off, at: "Select all"},
		"limit":    {options: selectMany(40), chosen: []int{-1}, max: 1, at: "Search"},
	} {
		v := multiSelectValues(c.chosen...)
		tt, changes := multiSelectShow(t, v, c.options, MultiSelectOptions{Label: "Many", Max: c.max})
		keys(tt, ui.KeyTab, ui.KeyEnter)
		if c.at != "Search" {
			keys(tt, ui.KeyDown)
		}
		top := func() float32 {
			row, ok := tt.AccessByRole(ui.RoleCheckBox, "Option 00")
			if !ok {
				t.Fatalf("%s: Option 00 has no node", name)
			}
			return row.UnclippedBounds.Y
		}
		// 40 rows of 36 and a padding of 4 in a view of 240.
		start := top()
		for i, step := range []struct {
			key  ui.Key
			want float32
		}{{ui.KeyDown, 40}, {ui.KeyDown, 80}, {ui.KeyUp, 40}, {ui.KeyPageDown, 240}, {ui.KeyPageUp, 40}} {
			if keys(tt, step.key); start-top() != step.want || !tt.Focused(c.at) {
				t.Errorf("%s, step %d, key %v: scrolled %v, want %v; focus on %s %v", name, i, step.key, start-top(), step.want, c.at, tt.Focused(c.at))
			}
		}
		if c.at != "Search" {
			if keys(tt, ui.KeyEnd); start-top() != 40*36+8-240 {
				t.Errorf("%s: End scrolled %v", name, start-top())
			}
		}
		multiSelectWant(t, name, v, c.chosen, changes, 0)
	}
}

func TestMultiSelectNamesItsPopup(t *testing.T) {
	for name, opts := range map[string]MultiSelectOptions{
		"Flowers": {Label: "Flowers", Placeholder: "Pick some"}, "Pick some": {Placeholder: "Pick some"}, "Select…": {},
	} {
		tt, _ := multiSelectShow(t, multiSelectValues(), multiSelectTestOptions, opts)
		keys(tt, ui.KeyTab, ui.KeyEnter)
		if _, ok := tt.AccessByRole(ui.RolePopup, name); !ok {
			t.Errorf("no popup named %q", name)
		}
	}
}

func TestMultiSelectPopupFollowsTheFieldsWidth(t *testing.T) {
	width := ui.NewSignal(s.Length(240))
	tt := snaptest.Open(t, 500, 500, core.Settings{}, ui.TesterOptions{}, func() {
		MultiSelect(multiSelectValues(), multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"}).Style(s.Width(width))
	})
	must(t, tt.Click("Flowers"))
	for _, w := range []s.Length{240, 400} {
		width.Set(w)
		tt.Frame()
		tt.Frame()
		if popup, _ := tt.AccessByRole(ui.RolePopup, "Flowers"); popup.Bounds.W != float32(w) {
			t.Errorf("a field of %v has a popup of %v", w, popup.Bounds.W)
		}
	}
}

func TestMultiSelectPanics(t *testing.T) {
	type list = []SelectOption[int]
	v, twice := multiSelectValues(), list{{Value: 1, Label: "A"}, {Value: 1, Label: "B"}}
	opts := MultiSelectOptions{Label: "Flowers"}
	const duplicate = `mujica: MultiSelect "Flowers" duplicate key 1 (keys must be unique)`
	const negative = "mujica: MultiSelect Max and MaxTags must not be negative"
	for message, views := range map[string][]func(){
		"mujica: MultiSelect requires non-nil value signal":                 {func() { MultiSelect[int](nil, multiSelectTestOptions, MultiSelectOptions{}) }},
		"mujica: MultiSelect \"Flowers\" requires non-nil value signal":     {func() { MultiSelect[int](nil, multiSelectTestOptions, opts) }},
		"mujica: MultiSelect \"Flowers\" requires non-nil options":          {func() { MultiSelect(v, (func() list)(nil), opts) }},
		"mujica: MultiSelectTags \"Flowers\" requires non-nil value signal": {func() { MultiSelectTags[int](nil, multiSelectTestOptions, opts) }},
		"mujica: MultiSelectTags \"Flowers\" requires non-nil options":      {func() { MultiSelectTags(v, (*ui.Signal[list])(nil), opts) }},
		negative: {
			func() { MultiSelect(v, multiSelectTestOptions, MultiSelectOptions{Max: -1}) },
			func() { MultiSelect(v, multiSelectTestOptions, MultiSelectOptions{MaxTags: -1}) },
			func() { MultiSelectTags(v, multiSelectTestOptions, MultiSelectOptions{MaxTags: -1}) },
		},
		duplicate: {func() { MultiSelect(v, twice, opts) }},
		`mujica: MultiSelectTags "Flowers" duplicate key 2 (keys must be unique)`: {
			func() { MultiSelect(multiSelectValues(2, 2), multiSelectTestOptions, opts) },
		},
	} {
		for _, view := range views {
			panicsIn(t, message, func() { ui.NewTester(func() { core.Use(nil, view) }, 100, 100) })
		}
	}
	for _, open := range []bool{false, true} {
		options := ui.NewSignalFunc(multiSelectTestOptions, nil)
		tt, _ := multiSelectShow(t, multiSelectValues(), options, opts)
		if open {
			must(t, tt.Click("Flowers"))
		}
		panicsIn(t, duplicate, func() { options.Set(twice) })
		options.Set(multiSelectTestOptions)
		if tt.Frame(); tt.HasText("Rose") != open {
			t.Errorf("open %v: good options after bad ones show %q", open, tt.Texts())
		}
	}
}

// TestSelectHelperPanics holds each check of the parts other packages build on.
func TestSelectHelperPanics(t *testing.T) {
	yes, nothing := func() bool { return true }, func() {}
	state, click := func() internal.CheckState { return internal.Checked }, func(bool) {}
	for message, view := range map[string]func(){
		"mujica: SelectField requires live root element":    func() { SelectField(ui.Element{}, yes, nothing) },
		"mujica: SelectField requires non-nil open":         func() { SelectField(ui.ButtonBase(), nil, nothing) },
		"mujica: SelectField requires non-nil content":      func() { SelectField(ui.ButtonBase(), yes, nil) },
		"mujica: SelectPanel requires live panel element":   func() { SelectPanel(ui.Element{}, "Plans") },
		"mujica: SelectRow requires live row element":       func() { SelectRow(ui.Element{}, yes, yes, "Pro") },
		"mujica: SelectRow requires non-nil highlighted":    func() { SelectRow(ui.Row(), nil, yes, "Pro") },
		"mujica: SelectRow requires non-nil chosen":         func() { SelectRow(ui.Row(), yes, nil, "Pro") },
		"mujica: SelectRow requires non-nil label":          func() { SelectRow(ui.Row(), yes, yes, (func() string)(nil)) },
		"mujica: SelectCheck requires non-nil on":           func() { SelectCheck(nil) },
		"mujica: SelectSearch requires non-nil query":       func() { SelectSearch(nil, "Search") },
		"mujica: MultiSelectCheck requires non-nil state":   func() { MultiSelectCheck(nil, "All", click) },
		"mujica: MultiSelectCheck requires non-nil label":   func() { MultiSelectCheck(state, (func() string)(nil), click) },
		"mujica: MultiSelectCheck requires non-nil onClick": func() { MultiSelectCheck(state, "All", nil) },
	} {
		panicsIn(t, message, func() { ui.NewTester(func() { core.Use(nil, view) }, 100, 100) })
	}
}

// TestMultiSelectBoxesRepaint reads the drawn boxes, which no style change repaints.
func TestMultiSelectBoxesRepaint(t *testing.T) {
	k, v := theme.Light(), multiSelectValues()
	tt, _ := multiSelectShow(t, v, multiSelectTestOptions, MultiSelectOptions{Label: "Flowers"})
	must(t, tt.Click("Flowers"))
	tt.MoveTo(ui.Point{X: 490, Y: 490})
	tt.Advance(time.Second)
	fill := func(name string, want s.Color) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok {
			t.Fatalf("no check box %s", name)
		}
		// The box starts after a padding of 8; its corner holds no mark.
		at := ui.Point{X: row.Bounds.X + 8 + 2, Y: row.Bounds.Center().Y - 5}
		if got := tt.Image().RGBAAt(int(at.X), int(at.Y)); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("%v chosen, box of %s: %v, want %v", v.Peek(), name, got, want)
		}
	}
	for _, c := range []struct {
		values    []int
		all, lily s.Color
	}{{nil, k.Surface, k.Surface}, {[]int{2}, k.Accent, k.Accent}, {[]int{1}, k.Accent, k.Surface}, {nil, k.Surface, k.Surface}} {
		v.Set(c.values)
		tt.Frame()
		fill("Select all", c.all)
		fill("Lily", c.lily)
	}
}

func TestMultiSelectTagsFollowLabels(t *testing.T) {
	v, name := multiSelectValues(7), ui.NewSignal("Oak")
	tt := snaptest.Open(t, 400, 100, core.Settings{}, ui.TesterOptions{}, func() {
		MultiSelectTags(v, func() []SelectOption[int] { return []SelectOption[int]{{Value: 7, Label: name.Get()}} }, MultiSelectOptions{Placeholder: "None"})
	})
	name.Set("Elm")
	tt.Frame()
	if got := fmt.Sprint(tt.Texts()); got != "[Elm Remove Elm]" {
		t.Errorf("a new label shows %s", got)
	}
	v.Set(nil)
	if tt.Frame(); !tt.HasExactText("None") {
		t.Errorf("nothing chosen shows %q", tt.Texts())
	}
}

func TestMultiSelectSnapshot(t *testing.T) {
	snapshot(t, "multi_select", 460, 110, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			MultiSelect(multiSelectValues(), multiSelectTestOptions, MultiSelectOptions{})
			MultiSelect(multiSelectValues(1, 2, 3, 5), multiSelectTestOptions, MultiSelectOptions{MaxTags: 2})
		})
	})
	snapshotAfter(t, "multi_select_open", 360, 400, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			MultiSelect(multiSelectValues(1, 2), multiSelectTestOptions, MultiSelectOptions{Max: 3})
		})
	}, func(tt *ui.Tester) { keys(tt, ui.KeyTab, ui.KeyEnter, ui.KeyDown, ui.KeyDown) })
}
