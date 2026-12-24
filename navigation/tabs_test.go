package navigation

import (
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func tabsSample() []Tab {
	return []Tab{
		{ID: "general", Label: "General", Panel: func() { ui.Text("General page") }},
		{ID: "fonts", Label: "Fonts", Disabled: true},
		{ID: "colors", Label: "Colors", Panel: func() { ui.Text("Colors page") }},
		{ID: "advanced", Label: "Advanced"},
	}
}

func TestTabsClickAndPanel(t *testing.T) {
	sel, changes := ui.NewSignal("general"), 0
	tt := open(t, 500, 200, func() {
		Tabs(sel, tabsSample(), TabsOptions{Label: "Settings"}).OnChange(func() { changes++ })
	})
	if !tt.HasText("General page") || tt.HasText("Colors page") {
		t.Fatalf("panel of the chosen tab not shown: %q", tt.Texts())
	}
	must(t, tt.Click("Colors"))
	if sel.Peek() != "colors" || changes != 1 || !tt.HasText("Colors page") {
		t.Fatalf("click Colors: %q changes %d texts %q", sel.Peek(), changes, tt.Texts())
	}
	_ = tt.Click("Fonts")
	if sel.Peek() != "colors" || changes != 1 {
		t.Fatalf("disabled tab chosen: %q changes %d", sel.Peek(), changes)
	}
}

func TestTabsFollow(t *testing.T) {
	sel, list, changes := ui.NewSignal("general"), ui.NewSignalFunc(tabsSample(), nil), 0
	tt := open(t, 500, 200, func() { Tabs(sel, list, TabsOptions{}).OnChange(func() { changes++ }) })
	sel.Set("colors")
	tt.Frame()
	info, _ := tt.AccessNamed("Colors")
	if !tt.HasText("Colors page") || tt.HasText("General page") || !info.Selected {
		t.Fatalf("set from outside: selected %v, texts %q", info.Selected, tt.Texts())
	}
	// The choice stays with its ID as a tab before it goes.
	list.Set(tabsSample()[1:])
	tt.Frame()
	info, _ = tt.AccessNamed("Colors")
	if sel.Peek() != "colors" || !info.Selected || !tt.HasText("Colors page") || tt.HasExactText("General") {
		t.Fatalf("after a tab went: %q selected %v, texts %q", sel.Peek(), info.Selected, tt.Texts())
	}
	if changes != 0 {
		t.Fatalf("the app's own Set ran OnChange %d times", changes)
	}
}

// TestTabsPanelFollows checks a panel goes with its tab or its Panel, and keeps its state as other tabs change.
func TestTabsPanelFollows(t *testing.T) {
	sel, list, made := ui.NewSignal("a"), ui.NewSignalFunc([]Tab(nil), nil), 0
	page := func() {
		made++
		ui.Text("page")
	}
	list.Set([]Tab{{ID: "a", Label: "A", Panel: page}, {ID: "b", Label: "B"}})
	tt := open(t, 500, 200, func() { Tabs(sel, list, TabsOptions{}) })
	for _, tc := range []struct {
		name  string
		tabs  []Tab
		shows bool
		made  int
	}{
		{"another tab changed", []Tab{{ID: "a", Label: "A", Panel: page}, {ID: "b", Label: "C"}}, true, 1},
		{"no Panel", []Tab{{ID: "a", Label: "A"}}, false, 1},
		{"a Panel again", []Tab{{ID: "a", Label: "A", Panel: page}}, true, 2},
		{"no tabs", nil, false, 2},
	} {
		list.Set(tc.tabs)
		tt.Frame()
		if tt.HasText("page") != tc.shows || made != tc.made {
			t.Errorf("%s: panel shows %v, made %d times, want %v and %d", tc.name, tt.HasText("page"), made, tc.shows, tc.made)
		}
	}
}

func TestTabsTurnOnAndOff(t *testing.T) {
	sel, list := ui.NewSignal("general"), ui.NewSignalFunc(tabsSample(), nil)
	tt := open(t, 500, 200, func() { Tabs(sel, list, TabsOptions{}) })
	next := tabsSample()
	next[1].Disabled, next[2].Disabled = false, true
	list.Set(next)
	tt.Frame()
	_ = tt.Click("Colors")
	if sel.Peek() != "general" {
		t.Fatalf("a tab turned off was chosen: %q", sel.Peek())
	}
	must(t, tt.Click("Fonts"))
	if sel.Peek() != "fonts" {
		t.Fatalf("a tab turned on was not chosen: %q", sel.Peek())
	}
}

func TestTabsKeyboardSkipsDisabled(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		sel := ui.NewSignal("general")
		tt := open(t, 500, 300, func() { Tabs(sel, tabsSample(), TabsOptions{Vertical: vertical}) })
		keys(tt, ui.KeyTab)
		if !tt.Focused("General") {
			t.Fatalf("vertical=%v: Tab did not focus the chosen tab", vertical)
		}
		next := ui.KeyRight
		if vertical {
			next = ui.KeyDown
		}
		keys(tt, next)
		if sel.Peek() != "colors" || !tt.Focused("Colors") {
			t.Fatalf("vertical=%v: arrow chose %q, want colors skipping disabled", vertical, sel.Peek())
		}
		keys(tt, ui.KeyEnd)
		if sel.Peek() != "advanced" {
			t.Fatalf("vertical=%v: End chose %q", vertical, sel.Peek())
		}
		keys(tt, next)
		if sel.Peek() != "general" {
			t.Fatalf("vertical=%v: wrap chose %q", vertical, sel.Peek())
		}
	}
}

func TestTabsOverflowScrolls(t *testing.T) {
	sel := ui.NewSignal("Alpha")
	var tabs []Tab
	for _, l := range []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel"} {
		tabs = append(tabs, Tab{ID: l, Label: l})
	}
	var root ui.Element
	tt := open(t, 400, 200, func() {
		ui.Column().Style(s.Width(240)).Children(func() { root = Tabs(sel, tabs, TabsOptions{}) })
	})
	keys(tt, ui.KeyTab, ui.KeyEnd)
	tt.Frame()
	r, ok := tt.Find("Hotel")
	if sel.Peek() != "Hotel" || !ok || r.W == 0 || r.X+r.W > 240 {
		t.Fatalf("last tab not scrolled into view: %q rect %+v", sel.Peek(), r)
	}
	if w := root.Bounds().W; w > 240 {
		t.Fatalf("tabs widened their parent to %v", w)
	}
}

func TestTabsInvalid(t *testing.T) {
	const lost, off = "mujica: Tabs selected index out of range", "mujica: Tabs selected tab is disabled"
	view := func(sel string, tabs []Tab) func() {
		return func() { Tabs(ui.NewSignal(sel), tabs, TabsOptions{}) }
	}
	viewPanics(t, "mujica: Tabs needs at least one tab", view("", nil))
	viewPanics(t, lost, view("gone", tabsSample()))
	viewPanics(t, off, view("fonts", tabsSample()))
	viewPanics(t, tabUnnamed, view("a", []Tab{{ID: "a", Icon: icons.Must("star")}}))
	viewPanics(t, "mujica: Tabs duplicate key a (keys must be unique)", view("a", []Tab{{ID: "a", Label: "A"}, {ID: "a", Label: "B"}}))
	viewPanics(t, `mujica: Tabs "Settings" requires non-nil selected signal`, func() { Tabs(nil, tabsSample(), TabsOptions{Label: "Settings"}) })
	viewPanics(t, "mujica: Tabs requires non-nil tabs", func() { Tabs(ui.NewSignal(""), (*ui.Signal[[]Tab])(nil), TabsOptions{}) })
	for want, to := range map[string]string{lost: "gone", off: "fonts"} {
		sel := ui.NewSignal("general")
		laterPanics(t, want, sel, to, func() { Tabs(sel, tabsSample(), TabsOptions{}) })
	}
}

func TestTabsStyleInvalid(t *testing.T) {
	tab, on := func() Tab { return Tab{Label: "A"} }, func() bool { return false }
	viewPanics(t, "mujica: TabsStyle requires non-empty tab element", func() { TabsStyle(ui.Element{}, tab, on, false) })
	viewPanics(t, "mujica: TabsStyle requires non-nil t", func() { TabsStyle(ui.ButtonBase(), nil, on, false) })
	viewPanics(t, "mujica: TabsStyle requires non-nil on", func() { TabsStyle(ui.ButtonBase(), tab, nil, false) })
	viewPanics(t, tabUnnamed, func() { TabsStyle(ui.ButtonBase(), func() Tab { return Tab{} }, on, false) })
}

func tabsView() {
	ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
		Tabs(ui.NewSignal("overview"), []Tab{
			{ID: "overview", Label: "Overview", Icon: icons.Must("house"), Panel: func() { ui.Text("The chosen tab's panel.") }},
			{ID: "members", Label: "Members", Icon: icons.Must("user")},
			{ID: "archive", Label: "Archive", Disabled: true},
			{ID: "settings", Label: "Settings", Icon: icons.Must("settings")},
		}, TabsOptions{})
		Tabs(ui.NewSignal("billing"), []Tab{
			{ID: "profile", Label: "Profile"},
			{ID: "security", Label: "Security", Disabled: true},
			{ID: "billing", Label: "Billing", Panel: func() { ui.Text("Vertical layout.") }},
		}, TabsOptions{Vertical: true})
	})
}

func TestTabsSnapshot(t *testing.T) {
	snapshot(t, "tabs", 520, 300, tabsView)
	for _, d := range []theme.Density{theme.Compact, theme.Comfortable} {
		snapshotAfter(t, "tabs-"+strings.ToLower(d.String()), 520, 340, core.Settings{Density: d}, tabsView, nil)
	}
}

func TestTabsStateSnapshots(t *testing.T) {
	snapshotAfter(t, "tabs-hover", 520, 300, core.Settings{}, tabsView, func(tt *ui.Tester) { tt.MoveTo(center(t, tt, "Members")) })
	snapshotAfter(t, "tabs-pressed", 520, 300, core.Settings{}, tabsView, func(tt *ui.Tester) { tt.Press(center(t, tt, "Settings"), 0) })
	snapshotAfter(t, "tabs-focus", 520, 300, core.Settings{}, tabsView, func(tt *ui.Tester) { keys(tt, ui.KeyTab, ui.KeyRight) })
}

// TestTabsStateColorsEase checks hover fades in over StateDuration, not at once.
func TestTabsStateColorsEase(t *testing.T) {
	tt := snaptest.Open(t, 300, 120, core.Settings{Mode: core.Light}, ui.TesterOptions{}, func() {
		Tabs(ui.NewSignal("one"), []Tab{{ID: "one", Label: "One"}, {ID: "two", Label: "Two"}}, TabsOptions{})
	})
	info, _ := tt.AccessNamed("Two")
	x, y := int(info.Bounds.X+6), int(info.Bounds.Center().Y)
	c := theme.Light().SurfaceHover
	hover := color.RGBA{c.R, c.G, c.B, c.A}
	tt.MoveTo(info.Bounds.Center())
	if got := tt.Image().RGBAAt(x, y); got == hover {
		t.Fatal("hover color applied at once")
	}
	tt.Advance(theme.StateDuration + 40*time.Millisecond)
	if got := tt.Image().RGBAAt(x, y); got != hover {
		t.Fatalf("hover color %v after the transition, want %v", got, hover)
	}
}

func TestTabsAncestorDisabledNavigation(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyDown, ui.KeyEnd} {
		sel, off, changes := ui.NewSignal("general"), ui.NewSignal(false), 0
		tt := open(t, 500, 200, func() {
			ui.Column().Disabled(off).Children(func() {
				Tabs(sel, tabsSample(), TabsOptions{}).OnChange(func() { changes++ })
			})
		})
		must(t, tt.Click("General"))
		off.Set(true)
		tt.Frame()
		keys(tt, key)
		if sel.Peek() != "general" || changes != 0 {
			t.Fatalf("disabled tab navigation: %q changes %d", sel.Peek(), changes)
		}
	}
}
