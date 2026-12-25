package input

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func dockItems() []DockItem {
	var out []DockItem
	for _, id := range []string{"files", "editor", "terminal"} {
		out = append(out, DockItem{ID: id, Title: "Panel " + id, Build: func() { ui.Text("Body of " + id) }})
	}
	return out
}

func dockLayout(l DockLayout) *ui.Signal[DockLayout] { return ui.NewSignalFunc(l, dockPanelSame) }

func dockTester(t *testing.T, l *ui.Signal[DockLayout], off *ui.Signal[bool], n *int) *ui.Tester {
	t.Helper()
	return open(t, 820, 520, func() {
		DockPanel(l, dockItems()).Style(s.Size(800, 500)).Disabled(off).OnChange(func() { *n++ })
	})
}

func TestDockPanelTabsAndKeyboardDock(t *testing.T) {
	l, off, n := dockLayout(DockLayout{}), ui.NewSignal(false), 0
	tt := dockTester(t, l, off, &n)
	if at := l.Peek(); !slices.Equal(at.Zones[DockCenter], []string{"files", "editor", "terminal"}) || at.Active[DockCenter] != "files" || !tt.HasText("Body of files") {
		t.Fatalf("default layout %+v", at)
	}
	must(t, tt.Click("Panel editor"))
	if l.Peek().Active[DockCenter] != "editor" || !tt.HasText("Body of editor") || n != 1 {
		t.Fatalf("tab click: %+v changes %d", l.Peek(), n)
	}
	tt.Key(ui.Shift|ui.Alt, ui.KeyLeft)
	if at := l.Peek(); !slices.Equal(at.Zones[DockLeft], []string{"editor"}) || slices.Contains(at.Zones[DockCenter], "editor") || n != 2 {
		t.Fatalf("Shift+Alt+Left: %+v changes %d", at, n)
	}
	if _, ok := tt.Find("Left dock"); !ok {
		t.Fatal("left zone not shown")
	}
	if !tt.Focused("Panel editor") {
		t.Fatal("the docked tab lost the focus")
	}
	tt.Key(ui.Shift|ui.Alt, ui.KeyUp)
	if at := l.Peek(); len(at.Zones[DockLeft]) != 0 || at.Active[DockCenter] != "editor" {
		t.Fatalf("back to center: %+v", at)
	}
	before := n
	off.Set(true)
	tt.Frame()
	tt.Key(ui.Shift|ui.Alt, ui.KeyDown)
	if len(l.Peek().Zones[DockBottom]) != 0 || n != before {
		t.Fatalf("disabled docked: %+v", l.Peek())
	}
}

// dockDrag drags the tab named label to the point, and leaves it held.
func dockDrag(t *testing.T, tt *ui.Tester, label string, x, y float32) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no tab %q", label)
	}
	at := r.Center()
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X + 10, Y: at.Y})
	tt.MoveTo(ui.Point{X: (at.X + x) / 2, Y: y})
	tt.MoveTo(ui.Point{X: x, Y: y})
}

func TestDockPanelDragToEdge(t *testing.T) {
	l, n := dockLayout(DockLayout{}), 0
	tt := dockTester(t, l, ui.NewSignal(false), &n)
	dockDrag(t, tt, "Panel terminal", 790, 250)
	tt.Release(ui.Point{X: 790, Y: 250})
	tt.Frame()
	if !slices.Equal(l.Peek().Zones[DockRight], []string{"terminal"}) || n != 1 {
		t.Fatalf("drag to the right edge: %+v changes %d", l.Peek(), n)
	}
	if !tt.Focused("Panel terminal") {
		t.Fatal("the dropped tab has no focus")
	}
	dockDrag(t, tt, "Panel terminal", 300, 250)
	tt.Release(ui.Point{X: 300, Y: 250})
	tt.Frame()
	if at := l.Peek(); len(at.Zones[DockRight]) != 0 || !slices.Contains(at.Zones[DockCenter], "terminal") || n != 2 {
		t.Fatalf("drag onto the center: %+v changes %d", at, n)
	}
}

func TestDockPanelDragShowsAndEscapeCancels(t *testing.T) {
	l, n := dockLayout(DockLayout{}), 0
	tt := dockTester(t, l, ui.NewSignal(false), &n)
	before := picture(t, tt)
	dockDrag(t, tt, "Panel terminal", 790, 250)
	if held := picture(t, tt); bytes.Equal(before, held) {
		t.Fatal("no strip shows under the dragged tab")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: 790, Y: 250})
	tt.MoveTo(ui.Point{X: 400, Y: 400})
	if after := picture(t, tt); len(l.Peek().Zones[DockRight]) != 0 || n != 0 || !bytes.Equal(before, after) {
		t.Fatalf("Escape: %+v changes %d, strips gone %v", l.Peek(), n, bytes.Equal(before, after))
	}
}

func TestDockPanelFollowsLayoutAndItems(t *testing.T) {
	l, items, n := dockLayout(DockLayout{}), ui.NewSignalFunc(dockItems()[:2], nil), 0
	tt := open(t, 820, 520, func() { DockPanel(l, items).Style(s.Size(800, 500)).OnChange(func() { n++ }) })
	l.Set(DockLayout{Zones: [4][]string{{"files"}, nil, nil, {"editor"}}})
	tt.Frame()
	if _, ok := tt.Find("Bottom dock"); !ok || !tt.HasText("Body of editor") || l.Peek().Active[DockBottom] != "editor" || n != 0 {
		t.Fatalf("outside layout: %+v changes %d", l.Peek(), n)
	}
	items.Set(dockItems())
	tt.Frame()
	if !slices.Equal(l.Peek().Zones[DockCenter], []string{"files", "terminal"}) || !tt.HasText("Panel terminal") {
		t.Fatalf("a new item: %+v %q", l.Peek(), tt.Texts())
	}
	panicsLater(t, tt, `mujica: DockPanel zone 1 holds unknown or repeated "nope"`, func() { l.Set(DockLayout{Zones: [4][]string{nil, {"nope"}}}) })
}

func TestDockPanelRejects(t *testing.T) {
	build := func() {}
	for want, view := range map[string]func(){
		`mujica: DockPanel zone 0 holds unknown or repeated "nope"`:  func() { DockPanel(dockLayout(DockLayout{Zones: [4][]string{{"nope"}}}), dockItems()) },
		`mujica: DockPanel zone 1 holds unknown or repeated "files"`: func() { DockPanel(dockLayout(DockLayout{Zones: [4][]string{{"files"}, {"files"}}}), dockItems()) },
		"mujica: DockPanel needs a layout and items":                 func() { DockPanel(nil, dockItems()) },
		"mujica: DockPanel item needs an ID, Title and Build":        func() { DockPanel(dockLayout(DockLayout{}), []DockItem{{ID: "a", Title: "A"}}) },
		"mujica: DockPanel item ID repeated: a": func() {
			DockPanel(dockLayout(DockLayout{}), []DockItem{{ID: "a", Title: "A", Build: build}, {ID: "a", Title: "B", Build: build}})
		},
	} {
		panics(t, want, view)
	}
	panics(t, "mujica: DockPanel needs a layout and items", func() { DockPanel(dockLayout(DockLayout{}), []DockItem{}) })
}

func TestDockPanelSnapshot(t *testing.T) {
	l := dockLayout(DockLayout{Zones: [4][]string{{"editor"}, {"files"}, nil, {"terminal"}}})
	snapshot(t, "dock_panel", 640, 360, func() {
		ui.Column().Style(s.Padding(12)).Children(func() { DockPanel(l, dockItems()).Style(s.Size(616, 336)) })
	})
}

func TestDockPanelTabsReorderedInPlace(t *testing.T) {
	l, n := dockLayout(DockLayout{Zones: [4][]string{{"files", "editor", "terminal"}}}), 0
	tt := dockTester(t, l, ui.NewSignal(false), &n)
	x := func(label string) float32 {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no tab %q", label)
		}
		return r.X
	}
	if x("Panel files") >= x("Panel editor") {
		t.Fatal("tabs do not start in the order given")
	}
	ids := l.Peek().Zones[DockCenter]
	ids[0], ids[1] = ids[1], ids[0]
	l.Notify()
	tt.Frame()
	if x("Panel editor") >= x("Panel files") || n != 0 {
		t.Fatalf("editor at %v, files at %v, changes %d", x("Panel editor"), x("Panel files"), n)
	}
}
