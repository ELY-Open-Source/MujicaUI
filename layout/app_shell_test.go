package layout

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type appShellProbe struct {
	collapsed *ui.Signal[bool]
	width     *ui.Signal[float32]
	toggled   int
	content   *ui.ScrollState
}

func ready() []StatusItem { return []StatusItem{{ID: "s", Text: "Ready"}} }

func appShellTester(t *testing.T) (*ui.Tester, *appShellProbe) {
	t.Helper()
	p := &appShellProbe{ui.NewSignal(false), ui.NewSignal(float32(0)), 0, ui.NewScrollState()}
	lines := func(name string, n int) func() {
		return func() {
			for i := range n {
				ui.Text(fmt.Sprintf("%s %d", name, i)).Style(s.Height(24), s.NoShrink(true))
			}
		}
	}
	tt := open(t, 640, 400, func() {
		AppShell(p.collapsed, AppShellOptions{
			TitleBar:      func() { TitleBar("Court Records", TitleBarOptions{}) },
			Sidebar:       lines("Nav", 30),
			Content:       lines("Entry", 40),
			StatusBar:     func() { StatusBar(StatusBarOptions{Left: ready}) },
			SidebarWidth:  p.width.Get,
			ContentScroll: p.content,
		}).OnChange(func() { p.toggled++ })
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	return tt, p
}

func TestAppShellSlots(t *testing.T) {
	tt, _ := appShellTester(t)
	title, _ := tt.Find("Court Records")
	nav, _ := tt.Find("Nav 0")
	entry, _ := tt.Find("Entry 0")
	ready, _ := tt.Find("Ready")
	if title.Y > nav.Y || nav.X >= entry.X || ready.Y < 360 {
		t.Fatalf("slots out of place: title %+v nav %+v entry %+v status %+v", title, nav, entry, ready)
	}
	if entry.X < 240 {
		t.Fatalf("content at %v overlaps the 240 DIP sidebar", entry.X)
	}
}

func TestAppShellCollapseByButton(t *testing.T) {
	tt, p := appShellTester(t)
	must(t, tt.Click("Collapse sidebar"))
	if !p.collapsed.Peek() || p.toggled != 1 || tt.HasText("Nav 0") {
		t.Fatalf("after collapse: collapsed=%v toggled=%d nav shown=%v", p.collapsed.Peek(), p.toggled, tt.HasText("Nav 0"))
	}
	if entry, _ := tt.Find("Entry 0"); entry.X != 44 {
		t.Fatalf("content at %v beside the rail, want 44", entry.X)
	}
	must(t, tt.Click("Expand sidebar"))
	if p.collapsed.Peek() || !tt.HasText("Nav 0") || p.toggled != 2 {
		t.Fatal("Expand did not reopen the sidebar")
	}
}

func TestAppShellCollapseByShortcut(t *testing.T) {
	tt, p := appShellTester(t)
	tt.Key(ui.Cmd, ui.KeyB)
	if !p.collapsed.Peek() {
		t.Fatal("Cmd+B did not collapse")
	}
	tt.Key(ui.Cmd, ui.KeyB)
	if p.collapsed.Peek() || p.toggled != 2 {
		t.Fatalf("Cmd+B twice: collapsed=%v toggled=%d", p.collapsed.Peek(), p.toggled)
	}
}

// TestAppShellFollowsOutsideChange shows a change of the app's without a report.
func TestAppShellFollowsOutsideChange(t *testing.T) {
	tt, p := appShellTester(t)
	p.width.Set(300)
	tt.Frame()
	if entry, _ := tt.Find("Entry 0"); entry.X != 300 {
		t.Fatalf("content at %v beside a 300 DIP sidebar", entry.X)
	}
	p.collapsed.Set(true)
	tt.Frame()
	if entry, _ := tt.Find("Entry 0"); entry.X != 44 || tt.HasText("Nav 0") {
		t.Fatalf("content at %v beside the rail, want 44; nav shown=%v", entry.X, tt.HasText("Nav 0"))
	}
	if p.toggled != 0 {
		t.Fatalf("the app's own change was reported %d times", p.toggled)
	}
}

func TestAppShellContentScrollsAlone(t *testing.T) {
	tt, p := appShellTester(t)
	nav, _ := tt.Find("Nav 0")
	tt.Scroll(ui.Point{X: 400, Y: 200}, 0, 96)
	if p.content.Y() != 96 {
		t.Fatalf("content offset %v, want 96", p.content.Y())
	}
	if r, _ := tt.Find("Nav 0"); r.Y != nav.Y {
		t.Fatalf("sidebar moved from %v to %v with the content", nav.Y, r.Y)
	}
	if r, _ := tt.Find("Court Records"); r.Y > 20 {
		t.Fatalf("title bar scrolled to %v", r.Y)
	}
	// Collapsing keeps the content's place.
	tt.Key(ui.Cmd, ui.KeyB)
	if p.content.Y() != 96 {
		t.Fatalf("collapse reset the content offset to %v", p.content.Y())
	}
}

func TestAppShellRejects(t *testing.T) {
	refuses(t, "mujica: AppShell needs Content", func() { AppShell(ui.NewSignal(false), AppShellOptions{}) })
	refuses(t, "mujica: AppShell needs a collapsed state", func() { AppShell(nil, AppShellOptions{Content: func() {}}) })
	refuses(t, "mujica: AppShell SidebarWidth must not be negative", func() {
		AppShell(ui.NewSignal(false), AppShellOptions{
			Sidebar: func() {}, Content: func() {}, SidebarWidth: func() float32 { return -1 },
		})
	})
}

// TestAppShellChecksWidth refuses a bad width at once and later, also without a sidebar to show it.
func TestAppShellChecksWidth(t *testing.T) {
	const want = "mujica: AppShell SidebarWidth must not be negative"
	for _, sidebar := range []func(){nil, func() {}} {
		shell := func(width func() float32) func() {
			return func() {
				AppShell(ui.NewSignal(false), AppShellOptions{Sidebar: sidebar, Content: func() {}, SidebarWidth: width})
			}
		}
		for _, bad := range []float32{-1, float32(math.NaN())} {
			refuses(t, want, shell(func() float32 { return bad }))
			width := ui.NewSignal(float32(200))
			open(t, 400, 300, shell(width.Get))
			panics(t, want, func() { width.Set(bad) })
		}
		// A width that never changes is no fault.
		open(t, 400, 300, shell(func() float32 { return 200 }))
	}
}

func TestAppShellSnapshot(t *testing.T) {
	snapshot(t, "app_shell", 560, 260, func() {
		AppShell(ui.NewSignal(false), AppShellOptions{
			TitleBar: func() { TitleBar("Court Records", TitleBarOptions{}) },
			Sidebar: func() {
				for _, text := range []string{"Chronicles", "Letters", "Decrees"} {
					ui.Text(text).Style(s.Padding(6, 12))
				}
			},
			Content: func() {
				Container(ContainerOptions{}, func() {
					Stack(StackOptions{Gap: SpaceM}, func() {
						ui.Text("The Grand Hall").Style(s.FontSize(18))
						Divider(DividerOptions{Ornament: true})
						ui.Text("Content scrolls on its own, apart from the sidebar.")
					})
				})
			},
			StatusBar: func() { StatusBar(StatusBarOptions{Left: ready}) },
		})
	})
}
