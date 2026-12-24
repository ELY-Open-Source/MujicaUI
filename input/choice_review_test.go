package input

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// A popup left open must stop taking choices once its control is disabled.
func TestChoicePopupsCloseWhenDisabled(t *testing.T) {
	multi, paths, ids, f := multiSelectValues(), cascaderPath(), treeSelectValues(), newCascaderFake()
	ran := 0
	for _, tc := range []struct {
		name, pick string
		build      func() ui.Element
		same       func() bool
	}{
		{"multi", "Lily", func() ui.Element { return MultiSelect(multi, multiSelectTestOptions, MultiSelectOptions{}) },
			func() bool { return len(multi.Peek()) == 0 }},
		{"cascader", "Europe", func() ui.Element {
			return Cascader(paths, CascaderOptions{Level: f.level, Load: f.load, AnyLevel: true})
		}, func() bool { return len(paths.Peek()) == 0 }},
		{"tree", "Guard", func() ui.Element { return TreeSelect(ids, treeSelectTestNodes, TreeSelectOptions{}) },
			func() bool { return len(ids.Peek()) == 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			off := ui.NewSignal(false)
			tt := open(t, 700, 500, func() {
				ui.Column().Style(s.Padding(10)).Children(func() { tc.build().Disabled(off) })
			})
			must(t, tt.Click("Select…"))
			r, ok := tt.Find(tc.pick)
			if !ok {
				t.Fatal("popup did not open")
			}
			off.Set(true)
			tt.Frame()
			tt.ClickAt(r.Center())
			if !tc.same() || tt.HasText(tc.pick) {
				t.Error("disabled control took a choice or kept its popup")
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestTreeSelectSingleMarksOwnNode(t *testing.T) {
	single := TreeSelectOptions{}
	court := &treeSelectTestNodes[0]
	if got := treeSelectCheck(court, []string{"court"}, single); got != internal.Checked {
		t.Fatalf("chosen parent shows %v", got)
	}
	if got := treeSelectCheck(court, []string{"king", "queen"}, single); got != internal.Unchecked {
		t.Fatalf("parent of chosen leaves shows %v", got)
	}
	sel, changes := treeSelectValues(), 0
	tt := treeSelectTester(t, sel, single, &changes)
	must(t, tt.Click("Select…"))
	must(t, tt.Click("Court"))
	if !slices.Equal(sel.Peek(), []string{"court"}) {
		t.Fatalf("sel %v", sel.Peek())
	}
}

func TestTreeSelectRightSkipsHiddenChildren(t *testing.T) {
	changes := 0
	tt := treeSelectTester(t, treeSelectValues(), TreeSelectOptions{Multiple: true}, &changes)
	must(t, tt.Click("Select…"))
	tt.Type("queen")
	tt.Key(0, ui.KeyDown)
	treeSelectAt(t, tt, "Court")
	tt.Key(0, ui.KeyRight)
	treeSelectAt(t, tt, "Queen")
}

func TestSelectChosenRowHasSelectionFill(t *testing.T) {
	tt, _ := selectShow(t, ui.NewSignal("banana"), SelectOptions{})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	keys(tt, ui.KeyTab, ui.KeyDown)
	tt.MoveTo(ui.Point{})
	tt.Key(0, ui.KeyDown)
	tt.Advance(settle)
	blue, ok := tt.Find("Blueberry")
	if !ok {
		t.Fatal("popup closed")
	}
	h := theme.Default.ControlHeight()
	// Find gives the whole row.
	got := tt.Image().RGBAAt(int(blue.X+blue.W-20), int(blue.Y+blue.H/2-h))
	want := theme.Light().Selection
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Fatalf("chosen row %v, want selection %v", got, want)
	}
}

func TestChoiceHitAreas(t *testing.T) {
	big := func(tt *ui.Tester, label string) {
		t.Helper()
		if r, _ := tt.Find(label); r.W < theme.MinHitSize || r.H < theme.MinHitSize {
			t.Errorf("%s: %v", label, r)
		}
	}
	tt, _ := selectShow(t, ui.NewSignal("apple"), SelectOptions{Clearable: true})
	big(tt, "Clear")
	changes := 0
	tt = treeSelectTester(t, treeSelectValues(), TreeSelectOptions{}, &changes)
	must(t, tt.Click("Select…"))
	big(tt, "Expand Court")
	big(comboboxTester(t, "", ComboboxOptions{}).tt, "Show options")
}

func TestChoiceRowsFollowDensity(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Default, theme.Comfortable} {
		var sw ui.Element
		tt := snaptest.Open(t, 400, 500, core.Settings{Density: d}, ui.TesterOptions{}, func() {
			ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() {
				sw = Switch(ui.NewSignal(false), "Wi-Fi", SwitchOptions{})
				Select(ui.NewSignal("apple"), selectTestOptions, SelectOptions{Label: "Fruit"})
			})
		})
		if h := sw.Bounds().H; h < d.ControlHeight() {
			t.Errorf("%v: switch %v high", d, h)
		}
		must(t, tt.Click("Fruit"))
		a, _ := tt.Find("Cherry")
		b, _ := tt.Find("Date")
		if b.Y-a.Y < d.ControlHeight() {
			t.Errorf("%v: option rows %v apart", d, b.Y-a.Y)
		}
	}
}

func TestMultiSelectCaptionFollowsTextScale(t *testing.T) {
	height := func(scale float32) float32 {
		tt, _ := multiSelectShow(t, multiSelectValues(1), multiSelectTestOptions, MultiSelectOptions{Max: 2})
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		must(t, tt.Click("Rose"))
		r, ok := tt.Find("1 of 2 chosen")
		if !ok {
			t.Fatal("limit note missing")
		}
		return r.H
	}
	if one, two := height(1), height(2); two < one*1.5 {
		t.Fatalf("caption %v high at 2x, %v at 1x", two, one)
	}
}

func TestComboboxCaretAfterChoice(t *testing.T) {
	r := comboboxTester(t, "", ComboboxOptions{})
	keys(r.tt, ui.KeyTab, ui.KeyTab)
	r.tt.Type("di")
	r.tt.Key(0, ui.KeyEnter)
	if r.value.Peek() != "Didot" {
		t.Fatalf("value %q", r.value.Peek())
	}
	r.tt.Type("x")
	if got := access(t, r.tt, "Font").Value; got != "Didotx" {
		t.Fatalf("typing after a choice gave %q", got)
	}
}

// The first Tab enters a toggle group at its first enabled item; later at the last focused one.
func TestToggleGroupTabEntry(t *testing.T) {
	tt := choiceBetween(t, func() { ToggleGroup(toggleValues("right"), toggleGroupTestItems, ToggleGroupOptions{}) })
	must(t, tt.Click("Before"))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Left") {
		t.Fatal("first Tab did not land on the first item")
	}
	keys(tt, ui.KeyRight, ui.KeyTab)
	must(t, tt.Click("Before"))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Center") {
		t.Fatal("Tab did not return to the last focused item")
	}
}
