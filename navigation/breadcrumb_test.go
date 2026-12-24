package navigation

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// breadcrumbPath makes items whose IDs are "/" and the name.
func breadcrumbPath(names ...string) []BreadcrumbItem {
	var items []BreadcrumbItem
	for _, n := range names {
		items = append(items, BreadcrumbItem{ID: "/" + n, Label: n})
	}
	return items
}

func TestBreadcrumbChoose(t *testing.T) {
	var got []string
	tt := open(t, 500, 100, func() {
		Breadcrumb(breadcrumbPath("Home", "Library", "Poems"), func(id string) { got = append(got, id) }, BreadcrumbOptions{})
	})
	must(t, tt.Click("Library"))
	_ = tt.Click("Poems")
	if !slices.Equal(got, []string{"/Library"}) {
		t.Fatalf("chose %q; the current item is no link", got)
	}
	keys(tt, ui.KeyTab, ui.KeyEnter)
	if !slices.Equal(got, []string{"/Library", "/Home"}) {
		t.Fatalf("Enter on the first link: %q", got)
	}
}

func TestBreadcrumbFolds(t *testing.T) {
	got := ""
	tt := open(t, 600, 300, func() {
		Breadcrumb(breadcrumbPath("Root", "Alpha", "Beta", "Gamma", "Omega", "Leaf"), func(id string) { got = id }, BreadcrumbOptions{})
	})
	for _, hidden := range []string{"Alpha", "Beta", "Gamma"} {
		if tt.HasText(hidden) {
			t.Fatalf("%s should be folded: %q", hidden, tt.Texts())
		}
	}
	if !tt.HasText("Omega") || !tt.HasText("Root") {
		t.Fatalf("ends missing: %q", tt.Texts())
	}
	must(t, tt.Click("Show hidden path"))
	if !tt.HasText("Beta") || !tt.Focused("Alpha") {
		t.Fatalf("menu did not open with focus on first: %q", tt.Texts())
	}
	keys(tt, ui.KeyEscape)
	if tt.HasText("Beta") {
		t.Fatal("Escape did not close the menu")
	}
	must(t, tt.Click("Show hidden path"))
	must(t, tt.Click("Gamma"))
	if got != "/Gamma" || tt.HasText("Beta") {
		t.Fatalf("chose %q, want /Gamma, menu closed", got)
	}
}

func TestBreadcrumbFollowsItems(t *testing.T) {
	path := ui.NewSignalFunc(breadcrumbPath("Home", "Library", "Poems"), nil)
	tt := open(t, 600, 300, func() { Breadcrumb(path, func(string) {}, BreadcrumbOptions{}) })
	path.Set(breadcrumbPath("Home", "Library"))
	tt.Frame()
	if _, ok := tt.Find("Library, current page"); !ok || tt.HasText("Poems") {
		t.Fatalf("after going up: %q", tt.Texts())
	}
	path.Set(breadcrumbPath("Home", "B", "C", "D", "E"))
	tt.Frame()
	if _, ok := tt.Find("Show hidden path"); !ok || tt.HasText("Library") {
		t.Fatalf("a longer path does not fold: %q", tt.Texts())
	}
	path.Set(nil)
	tt.Frame()
	if tt.HasText("Home") || tt.HasText("E, current page") {
		t.Fatalf("an empty path shows %q", tt.Texts())
	}
}

func TestBreadcrumbKeepsFocus(t *testing.T) {
	path := ui.NewSignalFunc(breadcrumbPath("Library", "Poems"), nil)
	tt := open(t, 600, 300, func() { Breadcrumb(path, func(string) {}, BreadcrumbOptions{}) })
	keys(tt, ui.KeyTab)
	for _, names := range [][]string{{"Home", "Library", "Poems"}, {"Library", "Poems"}} {
		path.Set(breadcrumbPath(names...))
		tt.Frame()
		if !tt.Focused("Library") {
			t.Fatalf("Library lost the focus in %q", names)
		}
	}
}

// TestBreadcrumbMenuKeepsKeys takes the focused item out of the open menu.
func TestBreadcrumbMenuKeepsKeys(t *testing.T) {
	path, got := ui.NewSignalFunc(breadcrumbPath("Root", "Alpha", "Beta", "Gamma", "Omega", "Leaf"), nil), ""
	tt := open(t, 600, 300, func() { Breadcrumb(path, func(id string) { got = id }, BreadcrumbOptions{}) })
	must(t, tt.Click("Show hidden path"))
	path.Set(breadcrumbPath("Root", "Beta", "Gamma", "Omega", "Leaf"))
	tt.Frame()
	keys(tt, ui.KeyEnter)
	if got != "/Beta" {
		t.Fatalf("Enter chose %q, want the first item left", got)
	}
	must(t, tt.Click("Show hidden path"))
	path.Set(breadcrumbPath("Root", "Leaf"))
	tt.Frame()
	if tt.HasText("Gamma") {
		t.Fatalf("the menu outlived its button: %q", tt.Texts())
	}
}

func TestBreadcrumbInvalid(t *testing.T) {
	const unnamed = "mujica: BreadcrumbItem needs a Label"
	none := func(string) {}
	make := func(items []BreadcrumbItem, choose func(string), opts BreadcrumbOptions) func() {
		return func() { Breadcrumb(items, choose, opts) }
	}
	viewPanics(t, "mujica: Breadcrumb needs at least one item", make(nil, none, BreadcrumbOptions{}))
	viewPanics(t, "mujica: Breadcrumb MaxItems must be at least 3", make(breadcrumbPath("a", "b"), none, BreadcrumbOptions{MaxItems: 2}))
	viewPanics(t, unnamed, make([]BreadcrumbItem{{ID: "a", Icon: icons.Must("house")}}, none, BreadcrumbOptions{}))
	viewPanics(t, `mujica: Breadcrumb "Path" requires non-nil onChoose`, make(breadcrumbPath("a"), nil, BreadcrumbOptions{Label: "Path"}))
	viewPanics(t, "mujica: Breadcrumb requires non-nil items", func() { Breadcrumb((*ui.Signal[[]BreadcrumbItem])(nil), none, BreadcrumbOptions{}) })
	path := ui.NewSignalFunc(breadcrumbPath("a"), nil)
	view := func() { Breadcrumb(path, none, BreadcrumbOptions{}) }
	laterPanics(t, "mujica: Breadcrumb duplicate key /a (keys must be unique)", path, breadcrumbPath("a", "a"), view)
	laterPanics(t, unnamed, path, []BreadcrumbItem{{ID: "b"}}, view)
}

func TestBreadcrumbSnapshot(t *testing.T) {
	snapshot(t, "breadcrumb", 560, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
			none := func(string) {}
			Breadcrumb([]BreadcrumbItem{{ID: "home", Label: "Home", Icon: icons.Must("house")}, {ID: "library", Label: "Library"}, {ID: "poems", Label: "Collected poems"}}, none, BreadcrumbOptions{})
			Breadcrumb(breadcrumbPath("Archive", "2026", "October", "Correspondence of the court", "Letter to the Duchess of Mujica"), none, BreadcrumbOptions{MaxItemWidth: 140})
		})
	})
}
