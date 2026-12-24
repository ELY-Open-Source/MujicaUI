package navigation

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func navigationMenuSample() []NavigationLink {
	return []NavigationLink{
		{ID: "home", Label: "Home", Path: "/", Icon: icons.Must("house")},
		{ID: "library", Label: "Library", Items: []NavigationLink{
			{ID: "poems", Label: "Poems", Path: "/library/poems", Description: "Verse of the court"},
			{ID: "letters", Label: "Letters", Path: "/library/letters"},
			{ID: "archive", Label: "Archive", Items: []NavigationLink{
				{ID: "older", Label: "Older letters", Path: "/archive/letters"},
			}},
		}},
		{ID: "about", Label: "About", Path: "/about"},
	}
}

func TestNavigationMenuPush(t *testing.T) {
	r := ui.NewRouter("/")
	tt := open(t, 700, 400, func() { NavigationMenu(r, navigationMenuSample(), NavigationMenuOptions{History: true}) })
	at := func(want string) {
		t.Helper()
		if got := ui.Untrack(r.Path); got != want {
			t.Fatalf("path %q, want %q", got, want)
		}
	}
	must(t, tt.Click("About"))
	at("/about")
	must(t, tt.Click("Library"))
	if !tt.HasText("Verse of the court") || !tt.HasText("Older letters") {
		t.Fatalf("group did not open: %q", tt.Texts())
	}
	must(t, tt.Click("Older letters"))
	at("/archive/letters")
	if tt.HasText("Verse of the court") {
		t.Fatal("the panel stayed open")
	}
	must(t, tt.Click("Back"))
	at("/about")
	must(t, tt.Click("Forward"))
	at("/archive/letters")
}

func TestNavigationMenuKeyboard(t *testing.T) {
	r := ui.NewRouter("/")
	tt := open(t, 700, 400, func() { NavigationMenu(r, navigationMenuSample(), NavigationMenuOptions{}) })
	keys(tt, ui.KeyTab, ui.KeyRight)
	if !tt.Focused("Library") {
		t.Fatal("Right did not reach Library")
	}
	keys(tt, ui.KeyDown)
	if !tt.Focused("Poems") {
		t.Fatalf("Down did not open into the panel: %q", tt.Texts())
	}
	keys(tt, ui.KeyDown, ui.KeyEnter)
	if got := ui.Untrack(r.Path); got != "/library/letters" {
		t.Fatalf("keyboard went to %q", got)
	}
	keys(tt, ui.KeyDown, ui.KeyEscape)
	if tt.HasText("Poems") || !tt.Focused("Library") {
		t.Fatalf("Escape: open %v, focus on Library %v", tt.HasText("Poems"), tt.Focused("Library"))
	}
}

func TestNavigationMenuActive(t *testing.T) {
	l := navigationMenuSample()
	for _, tc := range []struct {
		path string
		want [3]bool
	}{
		{"/", [3]bool{true, false, false}},
		{"/library/poems", [3]bool{false, true, false}},
		{"/archive/letters/7", [3]bool{false, true, false}},
		{"/about", [3]bool{false, false, true}},
		{"/aboutx", [3]bool{false, false, false}},
	} {
		for i := range l {
			got := navigationMenuActive(l[i], tc.path)
			if got != tc.want[i] {
				t.Errorf("%s: link %s active %v", tc.path, l[i].Label, got)
			}
		}
	}
}

func TestNavigationMenuFollowsLinks(t *testing.T) {
	links := ui.NewSignalFunc(navigationMenuSample(), nil)
	tt := open(t, 700, 400, func() { NavigationMenu(ui.NewRouter("/"), links, NavigationMenuOptions{}) })
	must(t, tt.Click("Library"))
	next := navigationMenuSample()[1:]
	next[0].Items = next[0].Items[1:]
	links.Set(next)
	tt.Frame()
	if tt.HasText("Home") || tt.HasText("Poems") || !tt.HasText("Letters") {
		t.Fatalf("after the links changed: %q", tt.Texts())
	}
}

// TestNavigationMenuOpenPanelFollows changes links while a panel is open, whose focus stays.
func TestNavigationMenuOpenPanelFollows(t *testing.T) {
	links, r := ui.NewSignalFunc(navigationMenuSample(), nil), ui.NewRouter("/")
	tt := open(t, 700, 400, func() { NavigationMenu(r, links, NavigationMenuOptions{}) })
	must(t, tt.Click("Library"))
	keys(tt, ui.KeyDown)
	next := navigationMenuSample()
	next[2].Label = "Imprint"
	in := next[1].Items
	in[0].Description, in[1].Label, in[1].Path, in[2].Label = "", "Epistles", "/epistles", "Vault"
	next[1].Items = append([]NavigationLink{{ID: "news", Label: "News", Path: "/news", Description: "Of the day"}}, in...)
	links.Set(next)
	tt.Frame()
	if !tt.Focused("Epistles") {
		t.Fatalf("the focused link lost the focus: %q", tt.Texts())
	}
	if !tt.HasText("Imprint") || !tt.HasText("Vault") || !tt.HasText("Of the day") || tt.HasText("Archive") || tt.HasText("Verse of the court") {
		t.Fatalf("the panel shows %q", tt.Texts())
	}
	news, epistles := visible(t, tt, "News"), visible(t, tt, "Epistles")
	if news.Y >= epistles.Y {
		t.Fatalf("a new first link at %v, after %v", news.Y, epistles.Y)
	}
	keys(tt, ui.KeyEnter)
	if got := ui.Untrack(r.Path); got != "/epistles" {
		t.Fatalf("Enter went to %q", got)
	}
}

// TestNavigationMenuPanelKeepsKeys takes the focused link out of an open panel.
func TestNavigationMenuPanelKeepsKeys(t *testing.T) {
	links := ui.NewSignalFunc(navigationMenuSample(), nil)
	tt := open(t, 700, 400, func() { NavigationMenu(ui.NewRouter("/"), links, NavigationMenuOptions{}) })
	must(t, tt.Click("Library"))
	next := navigationMenuSample()
	next[1].Items = next[1].Items[1:]
	links.Set(next)
	tt.Frame()
	if !tt.Focused("Letters") {
		t.Fatalf("no link took over the focus: %q", tt.Texts())
	}
	keys(tt, ui.KeyDown)
	if !tt.Focused("Older letters") {
		t.Fatal("Down did not move on")
	}
}

// TestNavigationMenuMarksPage checks the line under the current link goes with the router.
func TestNavigationMenuMarksPage(t *testing.T) {
	r := ui.NewRouter("/")
	tt := snaptest.Open(t, 700, 400, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, func() {
		NavigationMenu(r, navigationMenuSample(), NavigationMenuOptions{})
	})
	c := theme.Light().AccentText
	marked := func(label string) bool {
		at := visible(t, tt, label)
		return tt.Image().RGBAAt(int(at.X+at.W/2), int(at.Y+at.H-1)) == color.RGBA{c.R, c.G, c.B, c.A}
	}
	for _, tc := range []struct{ path, on string }{{"/", "Home"}, {"/about", "About"}, {"/library/poems", "Library"}} {
		if tc.path != "/" {
			r.Push(tc.path)
			tt.Advance(settle)
		}
		for _, label := range []string{"Home", "Library", "About"} {
			if marked(label) != (label == tc.on) {
				t.Errorf("at %s: %s marked %v", tc.path, label, marked(label))
			}
		}
	}
}

func TestNavigationMenuInvalid(t *testing.T) {
	const unnamed = "mujica: NavigationLink needs a Label"
	for want, links := range map[string][]NavigationLink{
		"mujica: NavigationMenu needs links":           nil,
		"mujica: NavigationLink needs a Path or Items": {{ID: "x", Label: "X"}},
		unnamed: {{ID: "x", Path: "/x"}},
		"mujica: NavigationMenu duplicate key x (keys must be unique)": {{ID: "x", Label: "X", Path: "/x"}, {ID: "x", Label: "Y", Path: "/y"}},
	} {
		viewPanics(t, want, func() { NavigationMenu(ui.NewRouter("/"), links, NavigationMenuOptions{}) })
	}
	viewPanics(t, "mujica: NavigationMenu needs a router", func() { NavigationMenu(nil, navigationMenuSample(), NavigationMenuOptions{}) })
	viewPanics(t, `mujica: NavigationMenu "Main" requires non-nil links`, func() {
		NavigationMenu(ui.NewRouter("/"), (*ui.Signal[[]NavigationLink])(nil), NavigationMenuOptions{Label: "Main"})
	})
	links := ui.NewSignalFunc(navigationMenuSample(), nil)
	bad := []NavigationLink{{ID: "g", Label: "G", Items: []NavigationLink{{ID: "x", Path: "/x"}}}}
	laterPanics(t, unnamed, links, bad, func() { NavigationMenu(ui.NewRouter("/"), links, NavigationMenuOptions{}) })
}

func TestNavigationMenuSnapshot(t *testing.T) {
	r := ui.NewRouter("/")
	r.Push("/library/poems")
	snapshot(t, "navigation_menu", 620, 120, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { NavigationMenu(r, navigationMenuSample(), NavigationMenuOptions{History: true}) })
	})
}
