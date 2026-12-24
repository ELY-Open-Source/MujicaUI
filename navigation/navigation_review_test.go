package navigation

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func none(string) {}

// TestNavigationPopupsFadeIn checks each popup fades in over PopupDuration instead of appearing at once.
func TestNavigationPopupsFadeIn(t *testing.T) {
	palette := ui.NewSignal(false)
	for _, tc := range []struct {
		name, open, sample string
		view               func()
	}{
		{"breadcrumb", "Show hidden path", "Alpha", func() {
			Breadcrumb(breadcrumbPath("Root", "Alpha", "Beta", "Gamma", "Omega", "Leaf"), none, BreadcrumbOptions{})
		}},
		{"pagination", "10 / page", "50 / page", func() {
			Pagination(ui.NewSignal(1), ui.NewSignal(10), PaginationOptions{Total: total(100), PageSizes: []int{10, 50}})
		}},
		{"navigation menu", "Library", "Letters", func() {
			NavigationMenu(ui.NewRouter("/"), navigationMenuSample(), NavigationMenuOptions{})
		}},
		{"menubar", "File", "Quit", func() { Menubar(newMenubarApp().menus, none, MenubarOptions{}) }},
		{"command palette", "", "Esc close", func() {
			CommandPalette(palette, commandPaletteSample(), CommandPaletteOptions{})
		}},
	} {
		tt := snaptest.Open(t, 700, 500, core.Settings{Mode: core.Light}, ui.TesterOptions{}, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Align(s.Start)).Children(tc.view)
		})
		if tc.open != "" {
			must(t, tt.Click(tc.open))
		} else {
			palette.Set(true)
			tt.Frame()
		}
		r, ok := tt.Find(tc.sample)
		if !ok {
			t.Fatalf("%s: no %q", tc.name, tc.sample)
		}
		x, y := int(r.X-3), int(r.Y+r.H/2)
		// The Tester clock stands still, so a quarter of the way in is exact.
		tt.Advance(theme.PopupDuration / 4)
		early := tt.Image().RGBAAt(x, y)
		tt.Advance(200 * time.Millisecond)
		if late := tt.Image().RGBAAt(x, y); early == late {
			t.Errorf("%s: popup appeared at once (%v)", tc.name, late)
		}
	}
}

// TestNavigationPopupsLetGo presses a button outside an open popup, which gives up the focus.
func TestNavigationPopupsLetGo(t *testing.T) {
	for _, tc := range []struct {
		open, sample string
		view         func()
	}{
		{"Show hidden path", "Alpha", func() {
			Breadcrumb(breadcrumbPath("Root", "Alpha", "Beta", "Gamma", "Omega", "Leaf"), none, BreadcrumbOptions{})
		}},
		{"Library", "Poems", func() { NavigationMenu(ui.NewRouter("/"), navigationMenuSample(), NavigationMenuOptions{}) }},
		{"File", "Quit", func() { Menubar(newMenubarApp().menus, none, MenubarOptions{}) }},
	} {
		tt := open(t, 700, 500, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Start)).Children(func() {
				tc.view()
				ui.Button("Outside")
			})
		})
		must(t, tt.Click(tc.open))
		at := center(t, tt, "Outside")
		tt.ClickAt(at)
		tt.ClickAt(at)
		tt.Frame()
		if tt.HasText(tc.sample) || !tt.Focused("Outside") {
			t.Errorf("%s: popup open %v, focus outside %v", tc.open, tt.HasText(tc.sample), tt.Focused("Outside"))
		}
	}
}

// TestNavigationFollowsAsMadeNew changes data under a shown component and compares it with one made from the new data.
func TestNavigationFollowsAsMadeNew(t *testing.T) {
	long, app := ui.NewSignal(false), newMenubarApp()
	pick := func(at int) int {
		if long.Get() {
			return 0
		}
		return at
	}
	steps := func(vertical bool) func() {
		return func() {
			Steps(ui.NewSignal(1), func() []Step { return stepsSample()[pick(1) : 4-pick(1)] }, StepsOptions{Vertical: vertical})
		}
	}
	for _, tc := range []struct {
		name, open string
		view       func()
	}{
		{"steps", "", steps(false)},
		{"vertical steps", "", steps(true)},
		{"breadcrumb", "", func() {
			Breadcrumb(func() []BreadcrumbItem { return breadcrumbPath("Home", "Library", "Poems")[pick(1):] }, none, BreadcrumbOptions{})
		}},
		{"compact sidebar", "", func() {
			Sidebar(ui.NewSignal("settings"), func() []SidebarSection { return sidebarSample()[pick(1):] }, SidebarOptions{Compact: true})
		}},
		{"menubar", "View", func() {
			Menubar(func() []MenubarMenu {
				all := app.menus()
				view := all[1].Items
				view[0].Checked, view[2].Checked, view[3].Checked = long.Get(), long.Get(), !long.Get()
				return all
			}, none, MenubarOptions{})
		}},
	} {
		made := func() *ui.Tester {
			tt := snaptest.Open(t, 700, 500, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Align(s.Start)).Children(tc.view)
			})
			if tc.open != "" {
				must(t, tt.Click(tc.open))
			}
			tt.Advance(settle)
			return tt
		}
		long.Set(false)
		tt := made()
		short := snaptest.Encode(t, tt.Image())
		for _, on := range []bool{true, false} {
			long.Set(on)
			tt.Advance(settle)
			got := snaptest.Encode(t, tt.Image())
			if !bytes.Equal(got, snaptest.Encode(t, made().Image())) {
				t.Errorf("%s: long %v is not as made new", tc.name, on)
			}
			if bytes.Equal(got, short) == on {
				t.Errorf("%s: long %v, same picture as short %v", tc.name, on, on)
			}
		}
	}
}

// TestNavigationMenuLongPanelScrolls checks a tall group stays in the window and follows the focus.
func TestNavigationMenuLongPanelScrolls(t *testing.T) {
	var links []NavigationLink
	for i := range 30 {
		links = append(links, NavigationLink{ID: fmt.Sprint(i), Label: fmt.Sprintf("Link %02d", i), Path: fmt.Sprintf("/l/%d", i)})
	}
	tt := open(t, 400, 300, func() {
		NavigationMenu(ui.NewRouter("/"), []NavigationLink{{ID: "group", Label: "Group", Items: links}}, NavigationMenuOptions{})
	})
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("Link 29") {
		t.Fatal("End did not focus the last link")
	}
	r := visible(t, tt, "Link 29")
	if r.H == 0 || r.Y+r.H > 300 {
		t.Fatalf("focused link off screen at %+v", r)
	}
}

// TestNavigationCaptionsFollowTextScale checks small text grows with the desktop text scale.
func TestNavigationCaptionsFollowTextScale(t *testing.T) {
	for _, tc := range []struct {
		text string
		view func()
	}{
		{"Name and seal", func() {
			Steps(ui.NewSignal(0), []Step{{ID: "account", Title: "Account", Description: "Name and seal"}}, StepsOptions{})
		}},
		{"12", func() {
			Sidebar(ui.NewSignal("a"), []SidebarSection{{ID: "mail", Title: "Mail", Items: []SidebarItem{{ID: "a", Label: "Inbox", Icon: icons.Must("inbox"), Count: 12}}}}, SidebarOptions{})
		}},
		{"Verse of the court", func() {
			navigationMenuItem(func() NavigationLink {
				return NavigationLink{Label: "Poems", Path: "/p", Description: "Verse of the court"}
			}, func() bool { return false }, func() {})
		}},
		{"Esc close", func() {
			CommandPalette(ui.NewSignal(true), []Command{{ID: "a", Label: "A"}}, CommandPaletteOptions{})
		}},
	} {
		height := func(scale float32) float32 {
			tt := open(t, 900, 700, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Align(s.Start)).Children(tc.view)
			})
			tt.SetPreferences(ui.Preferences{TextScale: scale})
			tt.Frame()
			r, ok := tt.Find(tc.text)
			if !ok {
				t.Fatalf("no %q", tc.text)
			}
			return r.H
		}
		if h1, h2 := height(1), height(2); h2 < h1*1.8 {
			t.Errorf("%q: height %v at 2x text, %v at 1x", tc.text, h2, h1)
		}
	}
}

// TestNavigationPopupsPlace checks popups stand a unit below what opens them, and a submenu's first item beside its own.
func TestNavigationPopupsPlace(t *testing.T) {
	u := theme.Default.Unit()
	below := func(name string, view func(), opener string, first string, pad float32, of ...ui.Key) {
		t.Helper()
		tt := open(t, 700, 400, view)
		keys(tt, of...)
		tt.Advance(settle)
		from, item := visible(t, tt, opener), visible(t, tt, first)
		if want := from.Y + from.H + u + pad + theme.BorderWidth; item.Y != want {
			t.Errorf("%s: first item at %v, want %v", name, item.Y, want)
		}
	}
	below("breadcrumb", func() {
		Breadcrumb(breadcrumbPath("Root", "Alpha", "Beta", "Gamma", "Omega", "Leaf"), none, BreadcrumbOptions{})
	}, "Show hidden path", "Alpha", u, ui.KeyTab, ui.KeyTab, ui.KeyEnter)
	below("navigation menu", func() {
		NavigationMenu(ui.NewRouter("/"), navigationMenuSample(), NavigationMenuOptions{})
	}, "Library", "Poems", u*2, ui.KeyTab, ui.KeyRight, ui.KeyDown)
	tt := open(t, 700, 400, newMenubarApp().view)
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyRight)
	tt.Advance(settle)
	row, item := visible(t, tt, "Export"), visible(t, tt, "PDF")
	if item.Y != row.Y+theme.BorderWidth {
		t.Errorf("submenu: first item at %v, its opener at %v", item.Y, row.Y)
	}
	img, in := tt.Image(), func(r ui.Rect) (int, int) { return int(r.X + 4), int(r.Y + r.H/2) }
	if a, b := img.RGBAAt(in(row)), img.RGBAAt(in(item)); a != b {
		t.Errorf("the item of an open submenu is not highlighted: %v, its first item %v", a, b)
	}
}
