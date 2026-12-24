package input

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TestSelectLook reads the colors of each state in both appearances.
func TestSelectLook(t *testing.T) {
	for _, dark := range []bool{false, true} {
		k, value, options := theme.Light(), ui.NewSignal("banana"), ui.NewSignalFunc(selectTestOptions, nil)
		if dark {
			k = theme.Dark()
		}
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{Dark: dark, ReduceMotion: true}, func() {
			ui.Column().Style(s.Padding(10), s.Align(s.Start)).Children(func() { Select(value, options, SelectOptions{Label: "Fruit"}) })
		})
		at := func(what string, x, y int, c s.Color) {
			t.Helper()
			if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}) {
				t.Errorf("dark %v, %s: %v at %d,%d, want %v", dark, what, got, x, y, c)
			}
		}
		at("rest border", 100, 10, k.ControlBorder)
		at("no ring", 100, 7, k.Background)
		tt.MoveTo(ui.Point{X: 100, Y: 28})
		at("hovered border", 100, 10, k.Text)
		tt.MoveTo(ui.Point{X: 350, Y: 390})
		keys(tt, ui.KeyTab)
		at("focus ring", 100, 7, k.Focus)
		keys(tt, ui.KeyDown, ui.KeyDown)
		at("open border", 100, 10, k.AccentText)
		at("ring of an open select", 100, 7, k.Background)
		row := func(name string) (x, y int) {
			r, ok := tt.AccessByRole(ui.RoleListItem, name)
			if !ok {
				t.Fatalf("no option %s", name)
			}
			return int(r.Bounds.X), int(r.Bounds.Center().Y)
		}
		x, y := row("Banana")
		at("chosen", x+150, y, k.Selection)
		at("chosen, no bar", x+1, y, k.Selection)
		x, y = row("Blueberry")
		at("highlighted", x+150, y, k.SurfaceHover)
		at("bar", x+1, y, k.AccentText)
		x, y = row("Date")
		at("other", x+150, y, k.Surface)
		// The fill of the choice stays as the highlight comes back to it.
		keys(tt, ui.KeyUp)
		x, y = row("Banana")
		at("chosen, highlighted", x+150, y, k.Selection)
		at("chosen, bar", x+1, y, k.AccentText)
		keys(tt, ui.KeyDown)
		at("chosen, bar gone", x+1, y, k.Selection)
		off := slices.Clone(selectTestOptions)
		off[1].Disabled = true
		options.Set(off)
		tt.Advance(time.Second)
		x, y = row("Banana")
		at("chosen, disabled", x+150, y, k.Surface)
	}
}

// TestSelectRowFollowsItsHighlight has a highlight that is not the focus, as a combobox has.
func TestSelectRowFollowsItsHighlight(t *testing.T) {
	k, on, label := theme.Light(), ui.NewSignal(false), ui.NewSignal("Oak")
	tt := snaptest.Open(t, 200, 60, core.Settings{}, ui.TesterOptions{}, func() {
		SelectRow(ui.Row(), on.Get, func() bool { return true }, label)
	})
	for _, c := range []struct {
		on  bool
		bar s.Color
	}{{false, k.Selection}, {true, k.AccentText}, {false, k.Selection}} {
		on.Set(c.on)
		tt.Frame()
		if got := tt.Image().RGBAAt(1, 18); got != (color.RGBA{R: c.bar.R, G: c.bar.G, B: c.bar.B, A: 255}) {
			t.Errorf("highlighted %v: bar %v, want %v", c.on, got, c.bar)
		}
	}
	label.Set("Elm")
	if tt.Frame(); !tt.HasExactText("Elm") {
		t.Errorf("a new label shows %q", tt.Texts())
	}
}

func TestSelectOpenAndDisabledLook(t *testing.T) {
	k := theme.Light()
	long := []SelectOption[int]{{Label: "A label too long for its field"}}
	view := func(clearable, off bool) *ui.Tester {
		return snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
			Select(ui.NewSignal(0), long, SelectOptions{Clearable: clearable}).Disabled(off).Style(s.Width(200))
		})
	}
	tt := view(false, false)
	tt.ClickAt(ui.Point{X: 100, Y: 18})
	if got := tt.Image().RGBAAt(100, 0); got.R != k.AccentText.R || got.G != k.AccentText.G || got.B != k.AccentText.B {
		t.Errorf("open under the pointer: border %v, want %v", got, k.AccentText)
	}
	same := func(off bool) bool { return slices.Equal(view(true, off).Image().Pix, view(false, off).Image().Pix) }
	if !same(true) || same(false) {
		t.Errorf("a clear button shows: disabled %v, enabled %v; want false, true", !same(true), !same(false))
	}
}

// MyGo's own minimum width follows Theme.Spacing.
func TestSelectPopupIsAsWideAsTheField(t *testing.T) {
	for _, d := range []theme.Density{theme.Default, theme.Compact, theme.Comfortable} {
		tt := snaptest.Open(t, 400, 400, core.Settings{Density: d}, ui.TesterOptions{}, func() {
			Select(ui.NewSignal("apple"), selectTestOptions, SelectOptions{Label: "Fruit"}).Style(s.Width(240))
		})
		must(t, tt.Click("Fruit"))
		field, _ := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
		row, _ := tt.AccessByRole(ui.RoleListItem, "Apple")
		if field.Bounds.W != 240 || field.Bounds.H != d.ControlHeight() || row.Bounds.H != d.ControlHeight() || row.Bounds.W != 240-2*(4+theme.BorderWidth) {
			t.Errorf("%v: field %v, option %v", d, field.Bounds, row.Bounds)
		}
	}
}

func TestSelectIsAsWideAsItsText(t *testing.T) {
	field := func(view func(field func())) float32 {
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
			view(func() {
				Select(ui.NewSignal(0), []SelectOption[int]{{Label: "A label too long for half a row"}}, SelectOptions{Label: "Fruit"})
			})
		})
		at, _ := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
		return at.Bounds.W
	}
	column := field(func(field func()) { ui.Column().Children(field) })
	row := field(func(field func()) { ui.Row().Children(func() { field(); field() }) })
	if column <= 200 || column >= 400 || row != column {
		t.Errorf("width %v in a column of 400, %v beside another", column, row)
	}
}

const selectUncomparable = `mujica: Select "Fruit" invalid key [1] (key must equal itself)`

func TestSelectPanics(t *testing.T) {
	type list = []SelectOption[string]
	v, twice := ui.NewSignal(""), list{{Value: "a", Label: "A"}, {Value: "a", Label: "B"}}
	opts, duplicate := SelectOptions{Label: "Fruit"}, `mujica: Select "Fruit" duplicate key a (keys must be unique)`
	for message, views := range map[string][]func(){
		"mujica: Select requires non-nil value signal":           {func() { Select[string](nil, selectTestOptions, SelectOptions{}) }},
		"mujica: Select \"Fruit\" requires non-nil value signal": {func() { Select[string](nil, selectTestOptions, opts) }},
		"mujica: Select requires non-nil options":                {func() { Select(v, (func() list)(nil), SelectOptions{}) }},
		"mujica: Select \"Fruit\" requires non-nil options": {
			func() { Select(v, (func() list)(nil), opts) }, func() { Select(v, (*ui.Signal[list])(nil), opts) },
			func() { Select(v, (*ui.Memo[list])(nil), opts) }, func() { Select(v, (*ui.Async[list])(nil), opts) },
		},
		"mujica: Select duplicate key a (keys must be unique)": {func() { Select(v, twice, SelectOptions{}) }},
		duplicate: {func() { Select(v, twice, opts) }},
		"mujica: Select \"Fruit\" invalid key NaN (key must equal itself)": {
			func() { Select(ui.NewSignal(0.0), []SelectOption[float64]{{Value: math.NaN(), Label: "None"}}, opts) },
		},
		selectUncomparable: {
			func() { Select(ui.NewSignal[any](nil), []SelectOption[any]{{Value: []int{1}, Label: "Slice"}}, opts) },
		},
	} {
		for _, view := range views {
			panicsIn(t, message, func() { ui.NewTester(func() { core.Use(nil, view) }, 100, 100) })
		}
	}
	options := ui.NewSignalFunc(selectTestOptions, nil)
	tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { Select(v, options, opts) })
	panicsIn(t, duplicate, func() { options.Set(twice) })
	options.Set(list{{Value: "", Label: "None"}})
	if tt.Frame(); !tt.HasText("None") {
		t.Errorf("good options after bad ones show %q", tt.Texts())
	}
}

func TestSelectPanicsOnALaterSlice(t *testing.T) {
	good := []SelectOption[any]{{Value: 1, Label: "One"}}
	for _, open := range []bool{false, true} {
		options := ui.NewSignalFunc(good, nil)
		tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() {
			Select(ui.NewSignal[any](nil), options, SelectOptions{Label: "Fruit"})
		})
		if open {
			must(t, tt.Click("Fruit"))
		}
		if tt.HasText("One") != open {
			t.Fatalf("the popup shows %v, want %v", !open, open)
		}
		panicsIn(t, selectUncomparable, func() { options.Set([]SelectOption[any]{good[0], {Value: []int{1}, Label: "Slice"}}) })
	}
}

func TestSelectTakesEveryListValue(t *testing.T) {
	type list = []SelectOption[string]
	signal := ui.NewSignalFunc(selectTestOptions, nil)
	ran := 0
	for name, view := range map[string]func(v *ui.Signal[string]){
		"slice":  func(v *ui.Signal[string]) { Select(v, selectTestOptions, SelectOptions{}) },
		"func":   func(v *ui.Signal[string]) { Select(v, func() list { return selectTestOptions }, SelectOptions{}) },
		"signal": func(v *ui.Signal[string]) { Select(v, signal, SelectOptions{}) },
		"memo":   func(v *ui.Signal[string]) { Select(v, ui.NewMemoFunc(signal.Get, nil), SelectOptions{}) },
		"async": func(v *ui.Signal[string]) {
			all, source := ui.NewAsyncSource[list]()
			source.Resolve(selectTestOptions)
			Select(v, all, SelectOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			v := ui.NewSignal("banana")
			tt := snaptest.Open(t, 400, 400, core.Settings{}, ui.TesterOptions{}, func() { view(v) })
			tt.Frame()
			must(t, tt.Click("Banana"))
			if must(t, tt.Click("Date")); v.Peek() != "date" {
				t.Errorf("chose %q, want date", v.Peek())
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestSelectSnapshot(t *testing.T) {
	snapshot(t, "select", 660, 90, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16), s.Wrap(true)).Children(func() {
			Select(ui.NewSignal(""), selectTestOptions, SelectOptions{})
			Select(ui.NewSignal("banana"), selectTestOptions, SelectOptions{Clearable: true})
			Select(ui.NewSignal("apple"), selectTestOptions, SelectOptions{}).Disabled(true)
		})
	})
	snapshotAfter(t, "select_open", 240, 270, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() { Select(ui.NewSignal("banana"), selectTestOptions, SelectOptions{}) })
	}, func(tt *ui.Tester) { keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown) })
	snapshotAfter(t, "select_empty", 240, 120, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() { Select(ui.NewSignal(""), []SelectOption[string](nil), SelectOptions{}) })
	}, func(tt *ui.Tester) { keys(tt, ui.KeyTab, ui.KeyDown) })
}
