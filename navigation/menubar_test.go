package navigation

import (
	"fmt"
	"runtime"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type menubarApp struct {
	wrap   *ui.Signal[bool]
	zoom   *ui.Signal[string]
	chosen []string
}

func newMenubarApp() *menubarApp {
	return &menubarApp{wrap: ui.NewSignal(false), zoom: ui.NewSignal("")}
}

func (a *menubarApp) menus() []MenubarMenu {
	return []MenubarMenu{
		{ID: "file", Label: "File", Items: []MenubarItem{
			{ID: "new", Label: "New", Shortcut: MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyN}},
			{ID: "open", Label: "Open…", Shortcut: MenubarShortcut{Mods: ui.Cmd, Key: ui.KeyO}},
			{ID: "export", Label: "Export", Items: []MenubarItem{
				{ID: "pdf", Label: "PDF"},
				{ID: "png", Label: "Image", Disabled: true},
				{ID: "svg", Label: "Vector"},
			}},
			{Kind: MenubarSeparator},
			{ID: "quit", Label: "Quit"},
		}},
		{ID: "view", Label: "View", Items: []MenubarItem{
			{ID: "wrap", Label: "Word wrap", Kind: MenubarCheck, Checked: a.wrap.Get()},
			{Kind: MenubarSeparator},
			{ID: "zoom-fit", Label: "Fit", Kind: MenubarRadio, Checked: a.zoom.Get() == "zoom-fit"},
			{ID: "zoom-100", Label: "Actual size", Kind: MenubarRadio, Checked: a.zoom.Get() == "zoom-100"},
		}},
		{ID: "help", Label: "Help", Items: []MenubarItem{{ID: "about", Label: "About"}}},
	}
}

func (a *menubarApp) choose(id string) {
	a.chosen = append(a.chosen, id)
	switch id {
	case "wrap":
		a.wrap.Set(!a.wrap.Peek())
	case "zoom-fit", "zoom-100":
		a.zoom.Set(id)
	}
}

func (a *menubarApp) view() {
	ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() { Menubar(a.menus, a.choose, MenubarOptions{}) })
}

func TestMenubarPointer(t *testing.T) {
	a := newMenubarApp()
	a.zoom.Set("zoom-fit")
	tt := open(t, 700, 500, a.view)
	must(t, tt.Click("View"))
	must(t, tt.Click("Word wrap"))
	if !a.wrap.Peek() || tt.HasText("Actual size") {
		t.Fatalf("check item: wrap %v, menu still open %v", a.wrap.Peek(), tt.HasText("Actual size"))
	}
	must(t, tt.Click("View"))
	if info, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Word wrap"); !ok || !info.Checked {
		t.Fatalf("checked state not told: %+v", info)
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Actual size"); !ok || info.Checked {
		t.Fatalf("radio item: %+v", info)
	}
	must(t, tt.Click("Actual size"))
	if a.zoom.Peek() != "zoom-100" {
		t.Fatalf("radio chose %q", a.zoom.Peek())
	}
	must(t, tt.Click("File"))
	hover(t, tt, "Export")
	if !tt.HasText("Vector") {
		t.Fatalf("hover did not open submenu: %q", tt.Texts())
	}
	_ = tt.Click("Image")
	must(t, tt.Click("Vector"))
	if want := []string{"wrap", "zoom-100", "svg"}; !slices.Equal(a.chosen, want) {
		t.Fatalf("chosen %q, want %q", a.chosen, want)
	}
	must(t, tt.Click("Help"))
	tt.ClickAt(ui.Point{X: 600, Y: 400})
	if tt.HasText("About") {
		t.Fatal("click outside did not close")
	}
}

func TestMenubarHoverSwitchesMenus(t *testing.T) {
	tt := open(t, 700, 500, newMenubarApp().view)
	must(t, tt.Click("File"))
	r, _ := tt.Find("Help")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + 2})
	if tt.HasText("Quit") || !tt.HasText("About") {
		t.Fatalf("hover did not switch: %q", tt.Texts())
	}
}

func TestMenubarKeyboard(t *testing.T) {
	a := newMenubarApp()
	tt := open(t, 700, 500, a.view)
	keys(tt, ui.KeyTab)
	if !tt.Focused("File") {
		t.Fatal("Tab did not reach the bar")
	}
	keys(tt, ui.KeyRight)
	if !tt.Focused("View") {
		t.Fatal("Right did not reach View")
	}
	keys(tt, ui.KeyLeft)
	if !tt.Focused("File") {
		t.Fatal("arrows did not move between titles")
	}
	// Down opens File on New; then Open and Export.
	keys(tt, ui.KeyDown)
	if !tt.Focused("New") {
		t.Fatalf("Down did not open on the first item: %q", tt.Texts())
	}
	keys(tt, ui.KeyDown, ui.KeyDown, ui.KeyRight)
	if !tt.HasText("Vector") || !tt.Focused("PDF") {
		t.Fatal("Right did not open the submenu")
	}
	// Skips disabled Image to Vector.
	keys(tt, ui.KeyDown, ui.KeyEnter)
	if !slices.Equal(a.chosen, []string{"svg"}) {
		t.Fatalf("chosen %q", a.chosen)
	}
	if tt.HasText("Quit") || !tt.Focused("File") {
		t.Fatal("menu did not close back to its title")
	}
	// Up wraps past the separator to Quit.
	keys(tt, ui.KeyDown, ui.KeyUp)
	if !tt.Focused("Quit") {
		t.Fatal("Up did not wrap to the last item")
	}
	keys(tt, ui.KeyRight)
	if !tt.HasText("Word wrap") || tt.HasText("Quit") {
		t.Fatal("Right on a plain item did not move to the next menu")
	}
	keys(tt, ui.KeySpace)
	if !a.wrap.Peek() {
		t.Fatal("Space did not toggle the check item")
	}
	keys(tt, ui.KeyDown, ui.KeyEscape)
	if tt.HasText("Word wrap") || !tt.Focused("View") {
		t.Fatal("Escape did not close")
	}
	// Up opens on the first item as Down does; Left goes round.
	keys(tt, ui.KeyUp)
	if !tt.Focused("Word wrap") {
		t.Fatal("Up did not open on the first item")
	}
	keys(tt, ui.KeyLeft, ui.KeyLeft)
	if !tt.Focused("About") {
		t.Fatalf("Left did not go round: %q", tt.Texts())
	}
}

func TestMenubarSubmenuKeys(t *testing.T) {
	tt := open(t, 700, 500, newMenubarApp().view)
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyRight, ui.KeyLeft)
	if tt.HasText("Vector") || !tt.HasText("Quit") || !tt.Focused("Export") {
		t.Fatalf("Left did not close only the submenu: %q", tt.Texts())
	}
	keys(tt, ui.KeyRight, ui.KeyRight)
	if tt.HasText("Vector") || !tt.Focused("Word wrap") {
		t.Fatalf("Right in a submenu did not move to the next menu: %q", tt.Texts())
	}
}

// TestMenubarKeysAfterPointerInSubmenu checks the keys belong to a submenu as soon as the pointer opened it.
func TestMenubarKeysAfterPointerInSubmenu(t *testing.T) {
	type look struct {
		focus       string
		menu, sub   bool
		thenChooses []string
	}
	for _, tc := range []struct {
		name string
		via  []string
		keys []ui.Key
		want look
	}{
		{"Down", nil, []ui.Key{ui.KeyDown}, look{"PDF", true, true, []string{"pdf"}}},
		{"Up", nil, []ui.Key{ui.KeyUp}, look{"Vector", true, true, []string{"svg"}}},
		{"End", nil, []ui.Key{ui.KeyEnd}, look{"Vector", true, true, []string{"svg"}}},
		{"Left", nil, []ui.Key{ui.KeyLeft}, look{"Export", true, false, nil}},
		{"Escape", nil, []ui.Key{ui.KeyEscape}, look{"Export", true, false, nil}},
		{"Enter", nil, []ui.Key{ui.KeyEnter, ui.KeyHome}, look{"PDF", true, true, []string{"pdf"}}},
		{"Right", nil, []ui.Key{ui.KeyRight}, look{"Word wrap", false, false, []string{"wrap"}}},
		{"back on the opener", []string{"Vector", "Export"}, []ui.Key{ui.KeyDown}, look{"PDF", true, true, []string{"pdf"}}},
		{"onto a plain item", []string{"Quit"}, nil, look{"Quit", true, false, []string{"quit"}}},
	} {
		a := newMenubarApp()
		tt := open(t, 700, 500, a.view)
		must(t, tt.Click("File"))
		hover(t, tt, "Export")
		for _, label := range tc.via {
			hover(t, tt, label)
		}
		keys(tt, tc.keys...)
		if !tt.Focused(tc.want.focus) || tt.HasText("Quit") != tc.want.menu || tt.HasText("Vector") != tc.want.sub {
			t.Errorf("%s: focus on %s %v, menu %v, submenu %v", tc.name, tc.want.focus, tt.Focused(tc.want.focus), tt.HasText("Quit"), tt.HasText("Vector"))
		}
		if tc.want.thenChooses == nil {
			continue
		}
		keys(tt, ui.KeyEnter)
		if !slices.Equal(a.chosen, tc.want.thenChooses) {
			t.Errorf("%s: Enter chose %q, want %q", tc.name, a.chosen, tc.want.thenChooses)
		}
	}
}

// TestMenubarOpenMenusFollow changes the items of an open menu and its submenu, whose keys go on.
func TestMenubarOpenMenusFollow(t *testing.T) {
	item := func(id string) MenubarItem { return MenubarItem{ID: id, Label: id} }
	menus := func(top MenubarItem, sub ...MenubarItem) []MenubarMenu {
		return []MenubarMenu{{ID: "m", Label: "Menu", Items: []MenubarItem{top, {ID: "sub", Label: "Sub", Items: sub}, item("quit")}}}
	}
	list, chosen := ui.NewSignalFunc(menus(item("zero"), item("one"), item("two")), nil), ""
	tt := open(t, 700, 500, func() { Menubar(list, func(id string) { chosen = id }, MenubarOptions{}) })
	must(t, tt.Click("Menu"))
	hover(t, tt, "Sub")
	list.Set(menus(item("zero"), item("two"), item("three")))
	tt.Frame()
	must(t, tt.Click("Sub"))
	if !tt.Focused("two") {
		t.Fatalf("a click on the opener did not go to the first item left: %q", tt.Texts())
	}
	list.Set(menus(item("zero"), item("three"), item("four")))
	tt.Frame()
	keys(tt, ui.KeyDown, ui.KeyEnter)
	if chosen != "three" {
		t.Fatalf("chose %q, want three", chosen)
	}
	keys(tt, ui.KeyDown)
	if !tt.Focused("zero") {
		t.Fatal("Down did not open on the first item")
	}
	list.Set(menus(item("nil"), item("two")))
	tt.Frame()
	keys(tt, ui.KeyDown)
	if !tt.Focused("nil") {
		t.Fatalf("no keys after the highlighted item went: %q", tt.Texts())
	}
}

func TestMenubarClosesAsItTurnsOff(t *testing.T) {
	off := ui.NewSignal(false)
	tt := open(t, 700, 500, func() { Menubar(newMenubarApp().menus, none, MenubarOptions{}).Disabled(off) })
	must(t, tt.Click("File"))
	off.Set(true)
	tt.Frame()
	if tt.HasText("Quit") {
		t.Fatalf("the menu of a bar turned off stays open: %q", tt.Texts())
	}
}

func TestMenubarKeysAfterClickInMenu(t *testing.T) {
	a := newMenubarApp()
	tt := open(t, 700, 500, a.view)
	must(t, tt.Click("File"))
	must(t, tt.Click("Export"))
	if !tt.Focused("PDF") {
		t.Fatalf("a click on Export did not go into its menu: %q", tt.Texts())
	}
	// PDF to Vector, skipping disabled Image.
	keys(tt, ui.KeyDown, ui.KeyEnter)
	if !slices.Equal(a.chosen, []string{"svg"}) {
		t.Fatalf("arrows after a click chose %q", a.chosen)
	}
	must(t, tt.Click("File"))
	must(t, tt.Click("Export"))
	// Disabled: the press still keeps keys working.
	_ = tt.Click("Image")
	keys(tt, ui.KeyEscape)
	if tt.HasText("Vector") || !tt.HasText("Quit") {
		t.Fatalf("Escape did not close only the submenu: %q", tt.Texts())
	}
	keys(tt, ui.KeyEscape)
	if tt.HasText("Quit") {
		t.Fatal("second Escape did not close the menu")
	}
}

func TestMenubarTabOutClosesMenu(t *testing.T) {
	for _, back := range []bool{false, true} {
		tt := open(t, 700, 500, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Button("Before")
				Menubar(newMenubarApp().menus, none, MenubarOptions{})
				ui.Button("After")
			})
		})
		keys(tt, ui.KeyTab, ui.KeyTab, ui.KeyDown)
		if !tt.HasText("Quit") {
			t.Fatal("menu did not open")
		}
		mods, want := ui.Modifiers(0), "After"
		if back {
			mods, want = ui.Shift, "Before"
		}
		tt.Key(mods, ui.KeyTab)
		if tt.HasText("Quit") || !tt.Focused(want) {
			t.Fatalf("shift=%v: menu open %v, focus on %s %v", back, tt.HasText("Quit"), want, tt.Focused(want))
		}
		keys(tt, ui.KeyEscape)
		if !tt.Focused(want) {
			t.Fatalf("shift=%v: Escape moved focus off %s", back, want)
		}
	}
}

// TestMenubarTabOutAfterPointer checks Tab goes on from the title too when the pointer opened the menus.
func TestMenubarTabOutAfterPointer(t *testing.T) {
	for _, sub := range []bool{false, true} {
		tt := open(t, 700, 500, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				Menubar(newMenubarApp().menus, none, MenubarOptions{})
				ui.Button("After")
			})
		})
		must(t, tt.Click("File"))
		if sub {
			hover(t, tt, "Export")
		}
		keys(tt, ui.KeyTab)
		if tt.HasText("Quit") || !tt.Focused("After") {
			t.Errorf("submenu %v: menu open %v, focus on After %v", sub, tt.HasText("Quit"), tt.Focused("After"))
		}
	}
}

func TestMenubarLongMenuScrolls(t *testing.T) {
	var items []MenubarItem
	for i := range 30 {
		items = append(items, MenubarItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Entry %02d", i)})
	}
	tt := open(t, 400, 300, func() { Menubar([]MenubarMenu{{ID: "long", Label: "Long", Items: items}}, none, MenubarOptions{}) })
	keys(tt, ui.KeyTab, ui.KeyDown, ui.KeyEnd)
	tt.Frame()
	r := visible(t, tt, "Entry 29")
	if r.H == 0 || r.Y+r.H > 300 || !tt.Focused("Entry 29") {
		t.Fatalf("last item outside the window: %+v", r)
	}
}

// TestMenubarReadsHighlight checks assistive technology has the focus on the highlighted item and its state.
func TestMenubarReadsHighlight(t *testing.T) {
	a := newMenubarApp()
	a.wrap.Set(true)
	tt := open(t, 700, 500, a.view)
	// View opens on Word wrap.
	keys(tt, ui.KeyTab, ui.KeyRight, ui.KeyDown)
	if info, _ := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Word wrap"); !info.Focused || !info.Checked {
		t.Fatalf("Word wrap reads %+v", info)
	}
	keys(tt, ui.KeyDown)
	if info, _ := tt.AccessByRole(ui.RoleMenuItemRadio, "Fit"); !info.Focused || info.Checked {
		t.Fatalf("Fit reads %+v", info)
	}
}

func TestMenubarFollowsMenus(t *testing.T) {
	a := newMenubarApp()
	short := ui.NewSignal(false)
	tt := open(t, 700, 500, func() {
		Menubar(func() []MenubarMenu {
			if all := a.menus(); !short.Get() {
				return all
			}
			return a.menus()[1:]
		}, a.choose, MenubarOptions{})
	})
	keys(tt, ui.KeyTab, ui.KeyRight, ui.KeyDown)
	a.wrap.Set(true)
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Word wrap"); !info.Checked {
		t.Fatal("an open menu does not follow Checked")
	}
	short.Set(true)
	tt.Frame()
	if tt.HasExactText("File") || !tt.HasText("Word wrap") {
		t.Fatalf("after a menu went: %q", tt.Texts())
	}
}

func TestMenubarShortcutText(t *testing.T) {
	got := MenubarShortcutText(MenubarShortcut{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyF5})
	want := "Ctrl+Shift+F5"
	if runtime.GOOS == "darwin" {
		want = "⌃⇧F5"
	}
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestMenubarInvalid(t *testing.T) {
	const unnamed = "mujica: MenubarItem needs a Label"
	menu := func(items ...MenubarItem) []MenubarMenu { return []MenubarMenu{{ID: "m", Label: "M", Items: items}} }
	a := MenubarItem{ID: "a", Label: "A"}
	for want, menus := range map[string][]MenubarMenu{
		"mujica: Menubar needs menus":                           nil,
		"mujica: MenubarMenu needs a Label":                     {{ID: "m", Items: []MenubarItem{a}}},
		"mujica: MenubarItem A needs an ID":                     menu(MenubarItem{Label: "A"}),
		unnamed:                                                 menu(MenubarItem{ID: "a"}),
		"mujica: a submenu item must be of kind MenubarAction":  menu(MenubarItem{ID: "a", Label: "A", Kind: MenubarCheck, Items: []MenubarItem{}}),
		"mujica: Menubar duplicate key a (keys must be unique)": menu(a, a),
		"mujica: Menubar duplicate key m (keys must be unique)": append(menu(a), menu(a)...),
	} {
		viewPanics(t, want, func() { Menubar(menus, none, MenubarOptions{}) })
	}
	viewPanics(t, `mujica: Menubar "Main" requires non-nil onChoose`, func() { Menubar(menu(a), nil, MenubarOptions{Label: "Main"}) })
	viewPanics(t, "mujica: Menubar requires non-nil menus", func() { Menubar((*ui.Signal[[]MenubarMenu])(nil), none, MenubarOptions{}) })
	menus := ui.NewSignalFunc(menu(a), nil)
	laterPanics(t, unnamed, menus, menu(MenubarItem{ID: "a"}), func() { Menubar(menus, none, MenubarOptions{}) })
}

func TestMenubarSnapshot(t *testing.T) {
	a := newMenubarApp()
	a.wrap.Set(true)
	a.zoom.Set("zoom-fit")
	snapshot(t, "menubar", 480, 100, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { Menubar(a.menus, none, MenubarOptions{}) })
	})
}
