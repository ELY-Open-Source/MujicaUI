package navigation

import (
	"bytes"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func sidebarSample() []SidebarSection {
	return []SidebarSection{
		{ID: "library", Title: "Library", Items: []SidebarItem{
			{ID: "inbox", Label: "Inbox", Icon: icons.Must("inbox"), Count: 12},
			{ID: "starred", Label: "Starred", Icon: icons.Must("star")},
			{ID: "projects", Label: "Projects", Items: []SidebarItem{
				{ID: "opera", Label: "Opera", Icon: icons.Must("folder")},
				{ID: "ballet", Label: "Ballet", Icon: icons.Must("folder")},
			}},
		}},
		{ID: "system", Title: "System", Items: []SidebarItem{
			{ID: "settings", Label: "Settings", Icon: icons.Must("settings")},
		}},
	}
}

func TestSidebarChooseAndKeys(t *testing.T) {
	sel, changes := ui.NewSignal("inbox"), 0
	tt := open(t, 400, 500, func() { Sidebar(sel, sidebarSample(), SidebarOptions{}).OnChange(func() { changes++ }) })
	must(t, tt.Click("Opera"))
	if sel.Peek() != "opera" || changes != 1 {
		t.Fatalf("click: %q %d", sel.Peek(), changes)
	}
	keys(tt, ui.KeyDown)
	if sel.Peek() != "ballet" {
		t.Fatalf("Down chose %q", sel.Peek())
	}
	keys(tt, ui.KeyEnd)
	if sel.Peek() != "settings" {
		t.Fatalf("End chose %q", sel.Peek())
	}
	keys(tt, ui.KeyHome)
	if sel.Peek() != "inbox" || changes != 4 {
		t.Fatalf("Home chose %q, changes %d", sel.Peek(), changes)
	}
}

func TestSidebarFollows(t *testing.T) {
	sel, list, changes := ui.NewSignal("inbox"), ui.NewSignalFunc(sidebarSample(), nil), 0
	tt := open(t, 400, 500, func() { Sidebar(sel, list, SidebarOptions{}).OnChange(func() { changes++ }) })
	sel.Set("opera")
	tt.Frame()
	if info, _ := tt.AccessNamed("Opera"); !info.Selected {
		t.Fatal("a choice set from outside is not shown")
	}
	must(t, tt.Click("Projects"))
	next := sidebarSample()
	next[0].Items[0].Count = 3
	next[0].Title = "Shelf"
	list.Set(next)
	tt.Frame()
	if _, ok := tt.Find("Inbox (3)"); !ok || !tt.HasText("Shelf") || tt.HasText("Opera") {
		t.Fatalf("new data shows, the group stays closed: %q", tt.Texts())
	}
	list.Set(next[1:])
	tt.Frame()
	if tt.HasText("Shelf") || !tt.HasText("Settings") || changes != 0 {
		t.Fatalf("after a section went: %q changes %d", tt.Texts(), changes)
	}
}

// TestSidebarKeepsTitleFocus puts a section before the focused title, then takes it away.
func TestSidebarKeepsTitleFocus(t *testing.T) {
	list := ui.NewSignalFunc(sidebarSample(), nil)
	tt := open(t, 400, 500, func() { Sidebar(ui.NewSignal("inbox"), list, SidebarOptions{}) })
	keys(tt, ui.KeyTab, ui.KeyTab)
	top := SidebarSection{ID: "top", Title: "Top", Items: []SidebarItem{{ID: "tee", Label: "Tee"}}}
	for _, sections := range [][]SidebarSection{append([]SidebarSection{top}, sidebarSample()...), sidebarSample()} {
		list.Set(sections)
		tt.Frame()
		if !tt.Focused("Library") {
			t.Fatalf("the title lost the focus: %q", tt.Texts())
		}
	}
	keys(tt, ui.KeyEnter)
	if tt.HasText("Starred") {
		t.Fatal("Enter did not collapse the focused section")
	}
}

func TestSidebarCollapse(t *testing.T) {
	tt := open(t, 400, 500, func() { Sidebar(ui.NewSignal("inbox"), sidebarSample(), SidebarOptions{}) })
	must(t, tt.Click("Projects"))
	if tt.HasText("Opera") {
		t.Fatal("nested group did not collapse")
	}
	must(t, tt.Click("Library"))
	if tt.HasText("Starred") || !tt.HasText("Settings") {
		t.Fatalf("section did not collapse: %q", tt.Texts())
	}
	must(t, tt.Click("Library"))
	if !tt.HasText("Starred") || tt.HasText("Opera") {
		t.Fatalf("collapse state lost: %q", tt.Texts())
	}
}

func TestSidebarCompact(t *testing.T) {
	sel := ui.NewSignal("inbox")
	var root ui.Element
	tt := open(t, 400, 500, func() {
		ui.Row().Style(s.Height(s.Fill)).Children(func() { root = Sidebar(sel, sidebarSample(), SidebarOptions{Compact: true}) })
	})
	tt.Frame()
	if w := root.Bounds().W; w != 56 {
		t.Fatalf("compact width %v", w)
	}
	must(t, tt.Click("Ballet"))
	if sel.Peek() != "ballet" {
		t.Fatalf("compact click chose %q", sel.Peek())
	}
	if _, ok := tt.Find("Inbox (12)"); !ok {
		t.Fatalf("compact item lost its name: %q", tt.Texts())
	}
}

func TestSidebarInvalid(t *testing.T) {
	const unnamed, icon = "mujica: SidebarItem needs a Label", "mujica: compact Sidebar items need an Icon"
	section := func(title string, items ...SidebarItem) []SidebarSection {
		return []SidebarSection{{ID: "t", Title: title, Items: items}}
	}
	for _, tc := range []struct {
		want string
		s    []SidebarSection
		opts SidebarOptions
	}{
		{"mujica: SidebarSection needs a Title", section("", SidebarItem{ID: "a", Label: "A"}), SidebarOptions{}},
		{"mujica: SidebarItem needs an ID", section("T", SidebarItem{Label: "A"}), SidebarOptions{}},
		{unnamed, section("T", SidebarItem{ID: "a"}), SidebarOptions{}},
		{icon, section("T", SidebarItem{ID: "a", Label: "A"}), SidebarOptions{Compact: true}},
		{"mujica: Sidebar duplicate key a (keys must be unique)", section("T", SidebarItem{ID: "a", Label: "A"}, SidebarItem{ID: "a", Label: "B"}), SidebarOptions{}},
		{"mujica: Sidebar duplicate key t (keys must be unique)", append(section("T"), section("U")...), SidebarOptions{}},
	} {
		viewPanics(t, tc.want, func() { Sidebar(ui.NewSignal(""), tc.s, tc.opts) })
	}
	viewPanics(t, "mujica: Sidebar requires non-nil selected signal", func() { Sidebar(nil, sidebarSample(), SidebarOptions{}) })
	viewPanics(t, "mujica: Sidebar requires non-nil sections", func() {
		Sidebar(ui.NewSignal(""), (*ui.Signal[[]SidebarSection])(nil), SidebarOptions{})
	})
	list := ui.NewSignalFunc(sidebarSample(), nil)
	laterPanics(t, unnamed, list, section("T", SidebarItem{ID: "a"}), func() { Sidebar(ui.NewSignal("inbox"), list, SidebarOptions{}) })
}

func TestSidebarGroupKeyboard(t *testing.T) {
	tt := open(t, 400, 500, func() {
		ui.Row().Style(s.Height(s.Fill)).Children(func() {
			ui.Button("Before")
			Sidebar(ui.NewSignal("inbox"), sidebarSample(), SidebarOptions{})
			ui.Button("After")
		})
	})
	// Tab stops: the item list, the Library title, the Projects group.
	keys(tt, ui.KeyTab, ui.KeyTab, ui.KeyTab, ui.KeyTab, ui.KeyEnter)
	if tt.HasText("Opera") {
		t.Fatal("Enter did not collapse the group")
	}
	keys(tt, ui.KeySpace)
	if !tt.HasText("Opera") {
		t.Fatal("Space did not expand the group")
	}
	keys(tt, ui.KeyTab)
	if !tt.Focused("System") {
		t.Fatal("Tab did not reach the next title")
	}
	keys(tt, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave the sidebar")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if tt.Focused("After") || tt.Focused("Before") {
		t.Fatal("Shift+Tab did not go back into the sidebar")
	}
	for range 4 {
		if tt.Focused("Before") {
			break
		}
		tt.Key(ui.Shift, ui.KeyTab)
	}
	if !tt.Focused("Before") {
		t.Fatal("Shift+Tab did not leave the sidebar")
	}
}

func TestSidebarSameNamedGroups(t *testing.T) {
	sections := []SidebarSection{
		{ID: "court", Title: "Court", Items: []SidebarItem{{ID: "drafts", Label: "Drafts", Items: []SidebarItem{{ID: "a1", Label: "Edict"}}}}},
		{ID: "chapel", Title: "Chapel", Items: []SidebarItem{{ID: "drafts", Label: "Drafts", Items: []SidebarItem{{ID: "b1", Label: "Hymn"}}}}},
	}
	tt := open(t, 400, 500, func() { Sidebar(ui.NewSignal("a1"), sections, SidebarOptions{}) })
	must(t, tt.Click("Drafts"))
	if tt.HasText("Edict") || !tt.HasText("Hymn") {
		t.Fatalf("same-named groups share state: %q", tt.Texts())
	}
}

// TestSidebarRingsChosenItem checks the focus shows on the chosen item, not around the sidebar.
func TestSidebarRingsChosenItem(t *testing.T) {
	tt := snaptest.Open(t, 400, 500, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Align(s.Start)).Children(func() {
			Sidebar(ui.NewSignal("inbox"), sidebarSample(), SidebarOptions{})
		})
	})
	c := theme.Light().Focus
	ringed := func(label string) bool {
		r := visible(t, tt, label)
		return tt.Image().RGBAAt(int(r.X-1), int(r.Y+r.H/2)) == color.RGBA{c.R, c.G, c.B, c.A}
	}
	if ringed("Inbox (12)") {
		t.Fatal("a ring without focus")
	}
	keys(tt, ui.KeyTab)
	if !ringed("Inbox (12)") || ringed("Starred") {
		t.Fatalf("ring on the chosen item %v, on another %v", ringed("Inbox (12)"), ringed("Starred"))
	}
	keys(tt, ui.KeyDown)
	if ringed("Inbox (12)") || !ringed("Starred") {
		t.Fatal("the ring did not move with the choice")
	}
}

// TestSidebarFollowsTheAppearance switches a shown sidebar to dark and compares it with one made dark.
func TestSidebarFollowsTheAppearance(t *testing.T) {
	made := func(dark bool) *ui.Tester {
		tt := snaptest.Open(t, 300, 400, core.Settings{}, ui.TesterOptions{Dark: dark, ReduceMotion: true}, func() {
			Sidebar(ui.NewSignal("inbox"), sidebarSample(), SidebarOptions{})
		})
		keys(tt, ui.KeyTab)
		tt.Advance(settle)
		return tt
	}
	tt, dark := made(false), made(true)
	want := snaptest.Encode(t, dark.Image())
	if bytes.Equal(snaptest.Encode(t, tt.Image()), want) {
		t.Fatal("light and dark are one picture")
	}
	tt.SetDark(true)
	tt.Advance(settle)
	if !bytes.Equal(snaptest.Encode(t, tt.Image()), want) {
		t.Fatal("the sidebar kept colors of the light theme")
	}
}

func TestSidebarSnapshot(t *testing.T) {
	snapshot(t, "sidebar", 420, 360, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Gap(24)).Children(func() {
			Sidebar(ui.NewSignal("opera"), sidebarSample(), SidebarOptions{})
			Sidebar(ui.NewSignal("starred"), sidebarSample(), SidebarOptions{Compact: true})
		})
	})
}
