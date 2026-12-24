package display

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestLinkOpensURL(t *testing.T) {
	n := 0
	tt := open(t, 300, 100, func() {
		Link("Charter", LinkOptions{URL: fixed("https://example.com/charter"), OnClick: func() { n++ }})
	})
	must(t, tt.Click("Charter"))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	want := []string{"https://example.com/charter", "https://example.com/charter"}
	if got := tt.OpenedURLs(); !slices.Equal(got, want) || n != 2 {
		t.Fatalf("opened %v, clicks %d", got, n)
	}
}

func TestLinkAction(t *testing.T) {
	n := 0
	tt := open(t, 300, 100, func() { Link("Show details", LinkOptions{OnClick: func() { n++ }}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if n != 1 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("clicks %d, opened %v", n, tt.OpenedURLs())
	}
}

func TestLinkInvalidURLIsNotOpened(t *testing.T) {
	n := 0
	tt := open(t, 400, 100, func() { Link("Broken", LinkOptions{URL: fixed("https://"), OnClick: func() { n++ }}) })
	must(t, tt.Click("Broken"))
	if n != 1 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("clicks %d, opened %v", n, tt.OpenedURLs())
	}
	if !tt.HasText("This link cannot be opened: https://") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestLinkCallerError(t *testing.T) {
	tt := snaptest.Open(t, 400, 100, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		Link("手册", LinkOptions{URL: fixed("https://example.com"), Error: fixed("没有可以打开此链接的应用")})
	})
	tt.Frame()
	if !tt.HasText("没有可以打开此链接的应用") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestLinkFollowsSignals(t *testing.T) {
	address, failure := ui.NewSignal("https://"), ui.NewSignal("")
	var link ui.Element
	tt := open(t, 400, 100, func() {
		ui.Row().Children(func() { link = Link("Charter", LinkOptions{URL: address.Get, Error: failure.Get}) })
	})
	address.Set("https://example.com/new")
	tt.Frame()
	external := link.LayoutBounds()
	if info, _ := tt.AccessByRole(ui.RoleLink, "Charter"); tt.HasText("This link cannot be opened") || info.Invalid {
		t.Fatalf("the error stays: %v, link read as invalid %v", tt.Texts(), info.Invalid)
	}
	must(t, tt.Click("Charter"))
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/new"}) {
		t.Fatalf("opened %v", got)
	}
	failure.Set("no browser")
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleLink, "Charter"); !tt.HasExactText("no browser") || !info.Invalid {
		t.Fatalf("texts %v, link read as invalid %v", tt.Texts(), info.Invalid)
	}
	if failed := link.LayoutBounds(); external.H >= failed.H {
		t.Fatalf("no error still takes room: %v high, %v with one", external.H, failed.H)
	}
	failure.Set("")
	address.Set("/notes/42")
	tt.Frame()
	if path := link.LayoutBounds().W; external.W < path+12 {
		t.Fatalf("no 12 DIP icon beside an external URL alone: %v wide, %v on a path", external.W, path)
	}
	must(t, tt.Click("Charter"))
	// Without a Router MyGo hands a path to the system, as v0.8.3 did.
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/new", "/notes/42"}) {
		t.Fatalf("opened %v", got)
	}
}

func TestLinkNeedsLabel(t *testing.T) {
	panics(t, "mujica: Link needs a label", func() { Link("", LinkOptions{}) })
	panics(t, "mujica: Link needs a label", func() { Link((func() string)(nil), LinkOptions{}) })
}

func TestLinkCheck(t *testing.T) {
	for raw, want := range map[string][2]bool{
		"https://example.com": {true, true},
		"https://":            {true, false},
		"mailto:a@b.c":        {true, true},
		"/notes/42":           {false, true},
		"?tab=info":           {false, true},
		"http://[::1":         {false, false},
	} {
		ext, ok := linkCheck(raw)
		if ext != want[0] || ok != want[1] {
			t.Errorf("%q: external %v ok %v", raw, ext, ok)
		}
	}
}

func TestLinkSnapshot(t *testing.T) {
	snapshot(t, "link", 420, 140, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			Link("Read the court charter", LinkOptions{URL: fixed("https://example.com")})
			Link("Show the guest list", LinkOptions{})
			Link("Broken link", LinkOptions{URL: fixed("https://")})
		})
	})
}
