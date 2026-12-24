package input

import (
	"bytes"
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// checkboxAccess is what assistive technology reads of a check box; a group shares its name.
func checkboxAccess(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, label)
	if !ok {
		t.Fatalf("no check box named %q", label)
	}
	return info
}

func checkboxRests(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(settle)
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("at rest: animating %v, frame requested %v, timers %d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func TestCheckboxLabelClickAndKeys(t *testing.T) {
	on, changes := ui.NewSignal(false), 0
	tt := open(t, 300, 200, func() {
		Checkbox(on, "Remember me", CheckboxOptions{}).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Remember me"))
	if !on.Peek() || changes != 1 {
		t.Fatalf("label click: %v changes %d", on.Peek(), changes)
	}
	tt.ClickAt(ui.Point{X: 8, Y: 18})
	if on.Peek() || changes != 2 {
		t.Fatalf("box click: %v changes %d", on.Peek(), changes)
	}
	tt.Key(0, ui.KeyTab)
	if !checkboxAccess(t, tt, "Remember me").Focused {
		t.Fatal("Tab did not reach the box")
	}
	tt.Key(0, ui.KeySpace)
	if !on.Peek() || changes != 3 {
		t.Fatalf("Space: %v changes %d", on.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if on.Peek() || changes != 4 {
		t.Fatalf("Enter: %v changes %d", on.Peek(), changes)
	}
	checkboxRests(t, tt)
}

func TestCheckboxFollowsSignals(t *testing.T) {
	on, mixed, label, changes := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Sync"), 0
	tt := snaptest.Open(t, 200, 60, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
		Checkbox(on, label, CheckboxOptions{Indeterminate: mixed.Get}).OnChange(func() { changes++ })
	})
	var seen [][]byte
	// Checked to mixed changes only the mark.
	for _, c := range []struct{ on, mixed bool }{{false, false}, {true, false}, {true, true}} {
		on.Set(c.on)
		mixed.Set(c.mixed)
		img, info := picture(t, tt), checkboxAccess(t, tt, "Sync")
		if info.Checked != c.on || info.Mixed != c.mixed {
			t.Errorf("%+v reads checked %v mixed %v", c, info.Checked, info.Mixed)
		}
		if slices.ContainsFunc(seen, func(o []byte) bool { return bytes.Equal(o, img) }) {
			t.Errorf("%+v looks like another state", c)
		}
		seen = append(seen, img)
	}
	label.Set("")
	tt.Frame()
	if len(tt.Texts()) != 0 {
		t.Errorf("an empty label shows %q", tt.Texts())
	}
	if changes != 0 {
		t.Errorf("the app's own Set ran OnChange %d times", changes)
	}
}

func TestCheckboxIndeterminateChecks(t *testing.T) {
	for _, start := range []bool{false, true} {
		on, mixed, heard, watched := ui.NewSignal(start), ui.NewSignal(true), []bool{}, []bool{}
		tt := open(t, 300, 200, func() {
			ui.Watch(on.Get, func(v, _ bool) { watched = append(watched, v) })
			Checkbox(on, "Some", CheckboxOptions{Indeterminate: mixed.Get}).OnChange(func() {
				heard = append(heard, on.Peek())
				mixed.Set(false)
			})
		})
		must(t, tt.Click("Some"))
		if !on.Peek() || !slices.Equal(heard, []bool{true}) {
			t.Errorf("from mixed over %v: %v, OnChange heard %v", start, on.Peek(), heard)
		}
		if start && !slices.Equal(watched, []bool{true}) {
			t.Errorf("a Watch saw %v", watched)
		}
		must(t, tt.Click("Some"))
		if on.Peek() || len(heard) != 2 {
			t.Errorf("then a click turns it: %v, heard %v", on.Peek(), heard)
		}
	}
}

func TestCheckboxDisabled(t *testing.T) {
	on, off, changes := ui.NewSignal(false), ui.NewSignal(true), 0
	tt := open(t, 300, 200, func() {
		Checkbox(on, "Off", CheckboxOptions{}).Disabled(off).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Off"))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if on.Peek() || changes != 0 || tt.Focused("Off") || !checkboxAccess(t, tt, "Off").Disabled {
		t.Fatalf("disabled box: %v changes %d focused %v", on.Peek(), changes, tt.Focused("Off"))
	}
	before := picture(t, tt)
	must(t, tt.Hover("Off"))
	if !bytes.Equal(before, picture(t, tt)) {
		t.Error("a disabled box shows hover")
	}
}

func TestCheckboxDisabledWhileFocused(t *testing.T) {
	on, off := ui.NewSignal(false), ui.NewSignal(false)
	tt := open(t, 300, 200, func() { Checkbox(on, "Sync", CheckboxOptions{}).Disabled(off) })
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Sync") {
		t.Fatal("Tab did not reach the box")
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if on.Peek() || tt.Focused("Sync") {
		t.Fatalf("checked %v focused %v", on.Peek(), tt.Focused("Sync"))
	}
}

// TestCheckboxShowsHoverAndPress looks at each check state.
func TestCheckboxShowsHoverAndPress(t *testing.T) {
	ran := 0
	for name, c := range map[string]struct{ on, mixed bool }{"clear": {}, "checked": {on: true}, "mixed": {mixed: true}} {
		t.Run(name, func(t *testing.T) {
			ran++
			tt := snaptest.Open(t, 200, 60, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
				Checkbox(ui.NewSignal(c.on), "Sync", CheckboxOptions{Indeterminate: func() bool { return c.mixed }})
			})
			plain := picture(t, tt)
			must(t, tt.Hover("Sync"))
			early := encode(t, tt.Image())
			hover := picture(t, tt)
			tt.Press(checkboxAccess(t, tt, "Sync").Bounds.Center(), 0)
			pressed := picture(t, tt)
			if bytes.Equal(plain, hover) || bytes.Equal(hover, pressed) || bytes.Equal(plain, pressed) {
				t.Errorf("%s hides hover or press", name)
			}
			if bytes.Equal(early, hover) {
				t.Errorf("%s does not fade under reduced motion", name)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestCheckboxRingFollowsAFocusThatStays(t *testing.T) {
	var root ui.Element
	tt := snaptest.Open(t, 200, 160, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { root = Checkbox(ui.NewSignal(false), "Sync", CheckboxOptions{}) })
	})
	must(t, tt.Click("Sync"))
	tt.MoveTo(ui.Point{X: 190, Y: 150})
	r, k := checkboxAccess(t, tt, "Sync").Bounds, theme.Light()
	for _, on := range []bool{false, true, false} {
		root.Focus(ui.FocusOptions{FocusVisible: on, NoRing: !on})
		tt.Advance(settle)
		want := k.Background
		if on {
			want = k.Focus
		}
		if got := tt.Image().RGBAAt(int(r.X)+8, int(r.Center().Y)-11); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("ring %v: %v, want %v", on, got, want)
		}
	}
}

func TestCheckboxUnnamedTakesCallersLabel(t *testing.T) {
	on := ui.NewSignal(false)
	tt := open(t, 200, 60, func() {
		Checkbox(on, "", CheckboxOptions{}).Label("Enable main.go:12")
	})
	if r := checkboxAccess(t, tt, "Enable main.go:12").Bounds; r.W != checkboxSize {
		t.Errorf("a box without a label is %v wide", r.W)
	}
}

// TestCheckboxEndsWithItsLabel holds the click area of v0.8.3.
func TestCheckboxEndsWithItsLabel(t *testing.T) {
	on := ui.NewSignal(false)
	tt := open(t, 300, 300, func() {
		Checkbox(on, "Sync", CheckboxOptions{})
		ui.Row().Style(s.Height(60)).Children(func() { Checkbox(ui.NewSignal(false), "Lock", CheckboxOptions{}) })
		CheckboxGroup("All", []CheckboxItem{{ID: "mail", Label: "Mail", Value: on}})
		ui.Column().Style(s.Width(60)).Children(func() { Checkbox(on, "Keep me signed in", CheckboxOptions{}) })
	})
	for _, name := range []string{"Sync", "All", "Mail"} {
		tt.ClickAt(ui.Point{X: 200, Y: checkboxAccess(t, tt, name).Bounds.Center().Y})
		if on.Peek() {
			t.Errorf("a click far right of %s checks it", name)
		}
		on.Set(false)
	}
	if r := checkboxAccess(t, tt, "Lock").Bounds; r.Y != 36+12 || r.H != 36 {
		t.Errorf("a row of 60 holds the box at %v", r)
	}
	if r := checkboxAccess(t, tt, "Keep me signed in").Bounds; r.H != 36 {
		t.Errorf("a long label wraps: %v", r)
	}
}

func TestCheckboxDensity(t *testing.T) {
	ran := 0
	for d, want := range map[theme.Density][2]float32{theme.Compact: {28, 6}, theme.Default: {36, 8}, theme.Comfortable: {44, 10}} {
		t.Run(d.String(), func(t *testing.T) {
			ran++
			tt := snaptest.Open(t, 200, 100, core.Settings{Density: d}, ui.TesterOptions{}, func() {
				Checkbox(ui.NewSignal(true), "Sync", CheckboxOptions{}).Label("box")
			})
			root := checkboxAccess(t, tt, "box").Bounds
			name, ok := tt.Find("Sync")
			if !ok || root.H != want[0] || name.X-checkboxSize != want[1] {
				t.Errorf("%v: %v high with a gap of %v, want %v", d, root.H, name.X-checkboxSize, want)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestCheckboxGroupSelectAll(t *testing.T) {
	mail, cal, locked, changes := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), 0
	items := []CheckboxItem{
		{ID: "mail", Label: "Mail", Value: mail}, {ID: "calendar", Label: "Calendar", Value: cal}, {ID: "admin", Label: "Admin", Value: locked, Disabled: fixed(true)},
	}
	tt := open(t, 300, 300, func() {
		CheckboxGroup("Notifications", items).OnChange(func() { changes++ })
	})
	expect := func(step string, m, c bool, n int) {
		t.Helper()
		if mail.Peek() != m || cal.Peek() != c || locked.Peek() || changes != n {
			t.Fatalf("%s: mail %v cal %v admin %v changes %d", step, mail.Peek(), cal.Peek(), locked.Peek(), changes)
		}
		// The locked box stays clear, so the head never checks.
		if h := checkboxAccess(t, tt, "Notifications"); h.Checked || h.Mixed != (m || c) {
			t.Fatalf("%s: head checked %v mixed %v", step, h.Checked, h.Mixed)
		}
	}
	expect("at first", true, false, 0)
	must(t, tt.Click("Notifications"))
	expect("select all", true, true, 1)
	must(t, tt.Click("Notifications"))
	expect("clear all", false, false, 2)
	must(t, tt.Click("Calendar"))
	expect("item click", false, true, 3)
	must(t, tt.Click("Admin"))
	expect("locked click", false, true, 3)
	tt.Key(0, ui.KeyTab)
	for !checkboxAccess(t, tt, "Notifications").Focused {
		tt.Key(ui.Shift, ui.KeyTab)
	}
	tt.Key(0, ui.KeySpace)
	expect("Space on select-all", true, true, 4)
	tt.Key(0, ui.KeyEnter)
	expect("Enter on select-all", false, false, 5)
	checkboxRests(t, tt)
}

func TestCheckboxGroupTabOrder(t *testing.T) {
	items := []CheckboxItem{
		{ID: "mail", Label: "Mail", Value: ui.NewSignal(false)}, {ID: "admin", Label: "Admin", Value: ui.NewSignal(false), Disabled: fixed(true)},
		{ID: "calendar", Label: "Calendar", Value: ui.NewSignal(false)},
	}
	tt := open(t, 300, 300, func() { CheckboxGroup("Notifications", items) })
	for _, want := range []string{"Notifications", "Mail", "Calendar"} {
		tt.Key(0, ui.KeyTab)
		if !checkboxAccess(t, tt, want).Focused {
			t.Errorf("Tab did not reach %s", want)
		}
	}
}

func TestCheckboxGroupFollowsValues(t *testing.T) {
	a, b, changes := ui.NewSignal(false), ui.NewSignal(false), 0
	items := []CheckboxItem{{ID: "mail", Label: "Mail", Value: a}, {ID: "calendar", Label: "Calendar", Value: b}}
	tt := open(t, 300, 300, func() {
		CheckboxGroup("Notifications", items).OnChange(func() { changes++ })
	})
	for _, c := range []struct{ a, b bool }{{true, false}, {true, true}, {false, false}} {
		a.Set(c.a)
		b.Set(c.b)
		tt.Frame()
		h := checkboxAccess(t, tt, "Notifications")
		if h.Checked != (c.a && c.b) || h.Mixed != (c.a != c.b) || checkboxAccess(t, tt, "Mail").Checked != c.a {
			t.Errorf("%+v: head checked %v mixed %v", c, h.Checked, h.Mixed)
		}
	}
	if changes != 0 {
		t.Errorf("the app's own Set ran OnChange %d times", changes)
	}
}

// TestCheckboxGroupFollowsItems changes items, label and lock.
func TestCheckboxGroupFollowsItems(t *testing.T) {
	a, b, lock := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	mail, cal := CheckboxItem{ID: "mail", Label: "Mail", Value: a, Disabled: lock.Get}, CheckboxItem{ID: "calendar", Label: "Calendar", Value: b}
	items := ui.NewSignalFunc([]CheckboxItem{mail, cal}, nil)
	tt := open(t, 300, 300, func() { CheckboxGroup("Notifications", items) })
	must(t, tt.Focus("Mail"))
	set := func(list ...CheckboxItem) {
		items.Set(list)
		tt.Frame()
	}
	mail.Label = "Post"
	set(cal, mail, CheckboxItem{ID: "chat", Label: "Chat", Value: ui.NewSignal(true)})
	if got, want := tt.Texts(), []string{"Notifications", "Notifications", "Calendar", "Post", "Chat"}; !slices.Equal(got, want) {
		t.Errorf("shows %q, want %q", got, want)
	}
	if !checkboxAccess(t, tt, "Post").Focused {
		t.Error("the item lost the focus as the list changed")
	}
	set(mail)
	if h := checkboxAccess(t, tt, "Notifications"); !h.Checked {
		t.Error("the head does not follow the removed items")
	}
	lock.Set(true)
	tt.Frame()
	if !checkboxAccess(t, tt, "Post").Disabled || !checkboxAccess(t, tt, "Notifications").Disabled {
		t.Error("a group with every item locked is not off")
	}
	set()
	if h := checkboxAccess(t, tt, "Notifications"); h.Checked || h.Mixed || !h.Disabled {
		t.Errorf("an emptied list: %+v", h)
	}
}

// TestCheckboxGroupIndent holds the indent on the left.
func TestCheckboxGroupIndent(t *testing.T) {
	tt := open(t, 300, 200, func() {
		CheckboxGroup("Notifications", []CheckboxItem{{ID: "mail", Label: "Mail", Value: ui.NewSignal(false)}})
	})
	if x := checkboxAccess(t, tt, "Mail").Bounds.X; x != 24 {
		t.Errorf("left to right: an item at %v", x)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if r := checkboxAccess(t, tt, "Mail").Bounds; r.X+r.W != 300 {
		t.Errorf("right to left: an item at %v", r)
	}
}

func TestCheckboxGroupDisabled(t *testing.T) {
	on, off, changes := ui.NewSignal(false), ui.NewSignal(true), 0
	tt := open(t, 300, 300, func() {
		CheckboxGroup("Notifications", []CheckboxItem{{ID: "mail", Label: "Mail", Value: on}}).Disabled(off).OnChange(func() { changes++ })
	})
	must(t, tt.Click("Mail"))
	must(t, tt.Click("Notifications"))
	if on.Peek() || changes != 0 {
		t.Fatalf("disabled group: %v changes %d", on.Peek(), changes)
	}
	off.Set(false)
	tt.Frame()
	must(t, tt.Click("Mail"))
	if !on.Peek() || changes != 1 {
		t.Fatalf("enabled again: %v changes %d", on.Peek(), changes)
	}
}

func TestCheckboxPanics(t *testing.T) {
	on := ui.NewSignal(false)
	item, bare := CheckboxItem{ID: "mail", Label: "Mail", Value: on}, CheckboxItem{ID: "bare", Label: "Mail"}
	group := func(items []CheckboxItem) func() {
		return func() { CheckboxGroup("Notifications", items) }
	}
	const twins = `mujica: CheckboxGroup "Notifications" duplicate key mail (keys must be unique)`
	for _, c := range []struct {
		want string
		view func()
	}{
		{"mujica: Checkbox needs a value", func() { Checkbox(nil, "Mail", CheckboxOptions{}) }},
		{"mujica: Checkbox requires non-nil label", func() { Checkbox(on, (func() string)(nil), CheckboxOptions{}) }},
		{"mujica: Checkbox requires non-nil label", func() { Checkbox(on, (*ui.Signal[string])(nil), CheckboxOptions{}) }},
		{"mujica: CheckboxGroup needs items", group(nil)},
		{"mujica: CheckboxGroup needs items", group([]CheckboxItem{})},
		{"mujica: CheckboxItem needs a Value", group([]CheckboxItem{item, bare})},
		{twins, group([]CheckboxItem{item, item})},
		{"mujica: CheckboxGroup requires non-nil label", func() { CheckboxGroup((*ui.Memo[string])(nil), []CheckboxItem{item}) }},
		{`mujica: CheckboxGroup "Notifications" requires non-nil items`, func() { CheckboxGroup("Notifications", (func() []CheckboxItem)(nil)) }},
	} {
		panics(t, c.want, c.view)
	}
	items := ui.NewSignalFunc([]CheckboxItem{item}, nil)
	tt := open(t, 200, 200, func() { CheckboxGroup("Notifications", items) })
	panicsLater(t, tt, "mujica: CheckboxItem needs a Value", func() { items.Set([]CheckboxItem{bare}) })
	panicsLater(t, tt, twins, func() { items.Set([]CheckboxItem{item, item}) })
	items.Set([]CheckboxItem{item})
}

func checkboxSnapshotView() {
	on := ui.NewSignal(true)
	ui.Row().Style(s.Padding(24), s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Children(func() {
			Checkbox(ui.NewSignal(false), "Unchecked", CheckboxOptions{})
			Checkbox(on, "Checked", CheckboxOptions{})
			Checkbox(ui.NewSignal(false), "Indeterminate", CheckboxOptions{Indeterminate: fixed(true)})
			Checkbox(on, "Disabled", CheckboxOptions{}).Disabled(true)
		})
		CheckboxGroup("Notifications", []CheckboxItem{
			{ID: "mail", Label: "Mail", Value: ui.NewSignal(true)}, {ID: "calendar", Label: "Calendar", Value: ui.NewSignal(false)},
		})
	})
}

func TestCheckboxSnapshot(t *testing.T) {
	snapshot(t, "checkbox", 420, 220, checkboxSnapshotView)
	buttonDensitySnapshots(t, "checkbox", 420, 260, checkboxSnapshotView)
}
