package input

import (
	"bytes"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// panelRun is a group 602 wide, so 600 for its three panels, and what it reported.
type panelRun struct {
	tt               *ui.Tester
	sizes            *ui.Signal[[]float32]
	off              *ui.Signal[bool]
	changes, commits int
}

func panelSizes(v ...float32) *ui.Signal[[]float32] {
	return ui.NewSignalFunc(v, slices.Equal[[]float32])
}

func panelTester(t *testing.T, sizes ...float32) *panelRun {
	r := &panelRun{sizes: panelSizes(sizes...), off: ui.NewSignal(false)}
	panels := []ResizablePanel{
		{ID: "files", Label: "Files", Min: 100, Collapsible: true, Build: func() { ui.Text("files") }},
		{ID: "editor", Label: "Editor", Min: 150, Build: func() {}},
		{ID: "outline", Label: "Outline", Min: 80, Build: func() {}},
	}
	r.tt = open(t, 700, 400, func() {
		ResizablePanelGroup(r.sizes, panels, ResizablePanelGroupOptions{OnCommit: func() { r.commits++ }}).
			Style(s.Size(602, 300)).Disabled(r.off).OnChange(func() { r.changes++ })
	})
	return r
}

// want checks the panels' sizes in DIPs, in the signal and as laid out.
func (r *panelRun) want(t *testing.T, step string, changes, commits int, dips ...float32) {
	t.Helper()
	r.tt.Frame()
	got := r.sizes.Peek()
	near := len(got) == len(dips)
	for i := 0; near && i < len(got); i++ {
		near = math.Abs(float64(got[i]*600-dips[i])) < 1
		if info, ok := r.tt.AccessByRole(ui.RoleGroup, []string{"Files", "Editor", "Outline"}[i]); ok != (dips[i] > 0) || ok && math.Abs(float64(info.Bounds.W-dips[i])) > 1 {
			t.Errorf("%s: panel %d is laid out %v wide, want %v", step, i, info.Bounds.W, dips[i])
		}
	}
	if !near || r.changes != changes || r.commits != commits {
		t.Fatalf("%s: sizes %v changes %d commits %d, want %v of 600, %d and %d", step, got, r.changes, r.commits, dips, changes, commits)
	}
}

func TestResizablePanelGroupKeyboard(t *testing.T) {
	r := panelTester(t)
	r.want(t, "default sizes", 0, 0, 200, 200, 200)
	keys(r.tt, ui.KeyTab)
	if !r.tt.Focused("Resize Files and Editor") {
		t.Fatal("first divider not focused")
	}
	keys(r.tt, ui.KeyRight)
	r.want(t, "Right", 1, 1, 216, 184, 200)
	keys(r.tt, ui.KeyEnd)
	r.want(t, "End keeps Editor's minimum", 2, 2, 250, 150, 200)
	keys(r.tt, ui.KeyRight)
	r.want(t, "Right at the end", 2, 2, 250, 150, 200)
	if d := access(t, r.tt, "Resize Files and Editor"); d.Description != "62%" || math.Abs(d.Now-62.5) > 0.1 {
		t.Errorf("the divider reads %q, %v", d.Description, d.Now)
	}
	keys(r.tt, ui.KeyEnter)
	r.want(t, "collapse", 3, 3, 0, 400, 200)
	if d := access(t, r.tt, "Resize Files and Editor"); d.Description != "Collapsed" || r.tt.HasText("files") {
		t.Errorf("collapsed, the divider reads %q beside %q", d.Description, r.tt.Texts())
	}
	keys(r.tt, ui.KeyEnter)
	r.want(t, "restore", 4, 4, 250, 150, 200)
	keys(r.tt, ui.KeyHome)
	r.want(t, "Home collapses", 5, 5, 0, 400, 200)
	keys(r.tt, ui.KeyTab)
	if !r.tt.Focused("Resize Editor and Outline") {
		t.Fatal("second divider not focused")
	}
	keys(r.tt, ui.KeyEnter)
	r.want(t, "Enter with nothing to collapse", 5, 5, 0, 400, 200)
	r.off.Set(true)
	keys(r.tt, ui.KeyLeft)
	r.want(t, "disabled", 5, 5, 0, 400, 200)
}

// drag moves the pointer in steps from the press.
func (r *panelRun) drag(from float32, to ...float32) {
	r.tt.Press(ui.Point{X: from, Y: 100}, 0)
	for _, x := range to {
		r.tt.MoveTo(ui.Point{X: x, Y: 100})
	}
}

func (r *panelRun) release(x float32) { r.tt.Release(ui.Point{X: x, Y: 100}) }

func TestResizablePanelGroupDrag(t *testing.T) {
	r := panelTester(t, 0.5, 0.25, 0.25)
	r.drag(300, 240)
	r.want(t, "while dragging", 1, 0, 240, 210, 150)
	if !r.tt.Focused("Resize Files and Editor") {
		t.Error("the press did not focus the divider")
	}
	r.release(240)
	r.want(t, "release", 1, 1, 240, 210, 150)
	r.drag(240, 40)
	r.want(t, "past half the minimum", 2, 1, 0, 450, 150)
	r.release(40)
	r.want(t, "release collapsed", 2, 2, 0, 450, 150)
	r.drag(1, 60)
	r.release(60)
	r.want(t, "dragged back over half the minimum", 3, 3, 100, 350, 150)
}

// TestResizablePanelGroupSlowDrag moves in small steps, as a hand does: the divider stays under the pointer.
func TestResizablePanelGroupSlowDrag(t *testing.T) {
	r := panelTester(t, 0.5, 0.25, 0.25)
	r.drag(300, 200, 90, 70)
	r.want(t, "at the minimum", 2, 0, 100, 350, 150)
	r.tt.MoveTo(ui.Point{X: 45, Y: 100})
	r.want(t, "collapsed", 3, 0, 0, 450, 150)
	r.tt.MoveTo(ui.Point{X: 120, Y: 100})
	r.want(t, "back", 4, 0, 120, 330, 150)
	r.off.Set(true)
	r.tt.MoveTo(ui.Point{X: 200, Y: 100})
	r.want(t, "turned off while held", 4, 1, 120, 330, 150)
}

func TestResizablePanelGroupRightToLeft(t *testing.T) {
	r := panelTester(t, 0.5, 0.25, 0.25)
	r.tt.SetDirection(ui.RightToLeft)
	r.tt.Frame()
	x := access(t, r.tt, "Resize Files and Editor").Bounds.Center().X
	r.drag(x, x+60)
	r.release(x + 60)
	r.want(t, "the first panel is on the right", 1, 1, 240, 210, 150)
	if now := access(t, r.tt, "Resize Files and Editor").Bounds.Center().X; math.Abs(float64(now-x-60)) > 1 {
		t.Errorf("the divider went from %v to %v with the pointer 60 to the right", x, now)
	}
	keys(r.tt, ui.KeyRight)
	r.want(t, "Right", 2, 2, 224, 226, 150)
}

func TestResizablePanelGroupFollowsSizes(t *testing.T) {
	r := panelTester(t, 0.5, 0.25, 0.25)
	before := picture(t, r.tt)
	r.sizes.Set([]float32{0, 0.5, 0.5})
	r.want(t, "set from outside", 0, 0, 0, 300, 300)
	if bytes.Equal(before, picture(t, r.tt)) {
		t.Error("sizes set from outside do not show")
	}
	r.sizes.Set(nil)
	r.want(t, "no sizes", 0, 0, 200, 200, 200)
}

// TestResizablePanelGroupFollowsPanels removes a panel and its size in one handler; the others keep what they hold.
func TestResizablePanelGroupFollowsPanels(t *testing.T) {
	built := map[string]int{}
	panel := func(id, label string) ResizablePanel {
		return ResizablePanel{ID: id, Label: label, Build: func() {
			built[id]++
			ui.Text("content " + id)
		}}
	}
	panels := ui.NewSignalFunc([]ResizablePanel{panel("a", "One"), panel("b", "Two"), panel("c", "Three")}, nil)
	sizes := panelSizes()
	tt := open(t, 400, 300, func() {
		Button("Remove", func() {
			panels.Set([]ResizablePanel{panel("b", "Second"), panel("c", "Three")})
			sizes.Set(nil)
		}, ButtonOptions{})
		ResizablePanelGroup(sizes, panels, ResizablePanelGroupOptions{Vertical: true}).Style(s.Height(201))
	})
	must(t, tt.Click("Remove"))
	if got := sizes.Peek(); !slices.Equal(got, []float32{0.5, 0.5}) || tt.HasText("content a") || built["b"] != 1 || built["c"] != 1 {
		t.Errorf("sizes %v, shows %q, built %v", got, tt.Texts(), built)
	}
	if h := access(t, tt, "Second").Bounds.H; h != 100 {
		t.Errorf("a panel of a stack is %v high", h)
	}
	keys(tt, ui.KeyTab, ui.KeyDown)
	if got := sizes.Peek(); !tt.Focused("Resize Second and Three") || math.Abs(float64(got[0]-0.58)) > 0.001 {
		t.Errorf("Down in a stack: %v", got)
	}
}

// TestResizablePanelGroupTooNarrow has less room than the minimums: no key may break the sizes.
func TestResizablePanelGroupTooNarrow(t *testing.T) {
	sizes := panelSizes(0.5, 0.5)
	fold := ResizablePanel{ID: "a", Label: "A", Collapsible: true, Build: func() {}}
	tt := open(t, 61, 100, func() {
		ResizablePanelGroup(sizes, []ResizablePanel{fold, {ID: "b", Label: "B", Min: 90, Build: func() {}}}, ResizablePanelGroupOptions{}).Style(s.Size(61, 100))
	})
	keys(tt, ui.KeyTab, ui.KeyRight, ui.KeyEnd, ui.KeyEnter, ui.KeyEnter, ui.KeyHome, ui.KeyLeft)
	if got := sizes.Peek(); !slices.Equal(got, []float32{0, 1}) {
		t.Errorf("sizes %v", got)
	}
}

func TestResizablePanelGroupRejects(t *testing.T) {
	a, b := ResizablePanel{ID: "a", Label: "A", Build: func() {}}, ResizablePanel{ID: "b", Label: "B", Build: func() {}}
	const few = "mujica: ResizablePanelGroup needs sizes and two panels or more"
	const invalid = "mujica: ResizablePanelGroup panel 1 is invalid"
	ran := 0
	for name, tc := range map[string]struct {
		sizes  *ui.Signal[[]float32]
		panels []ResizablePanel
		want   string
	}{
		"no sizes":   {nil, []ResizablePanel{a, b}, few},
		"one panel":  {panelSizes(), []ResizablePanel{a}, few},
		"count":      {panelSizes(1), []ResizablePanel{a, b}, "mujica: ResizablePanelGroup has 1 sizes for 2 panels"},
		"sum":        {panelSizes(0.5, 0.25), []ResizablePanel{a, b}, "mujica: ResizablePanelGroup sizes sum to 0.75, not 1"},
		"zero fixed": {panelSizes(1, 0), []ResizablePanel{a, b}, invalid},
		"no label":   {panelSizes(), []ResizablePanel{a, {ID: "b", Build: func() {}}}, invalid},
		"no build":   {panelSizes(), []ResizablePanel{a, {ID: "b", Label: "B"}}, invalid},
		"twins":      {panelSizes(), []ResizablePanel{a, a}, "mujica: ResizablePanelGroup duplicate key a (keys must be unique)"},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			panics(t, tc.want, func() { ResizablePanelGroup(tc.sizes, tc.panels, ResizablePanelGroupOptions{}) })
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
	sizes := panelSizes()
	tt := open(t, 300, 200, func() { ResizablePanelGroup(sizes, []ResizablePanel{a, b}, ResizablePanelGroupOptions{}) })
	panicsLater(t, tt, "mujica: ResizablePanelGroup sizes sum to 0.75, not 1", func() { sizes.Set([]float32{0.5, 0.25}) })
	sizes.Set([]float32{0.5, 0.5})
}

func TestResizablePanelGroupSnapshot(t *testing.T) {
	snapshot(t, "resizable_panel_group", 560, 260, func() {
		k := core.Tokens()
		pane := func(name string) ResizablePanel {
			return ResizablePanel{ID: name, Label: name, Build: func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Background(k.Surface)).Children(func() { ui.Text(name) })
			}}
		}
		editor := ResizablePanel{ID: "Editor", Label: "Editor", Build: func() {
			ResizablePanelGroup(panelSizes(0.6, 0.4), []ResizablePanel{pane("Code"), pane("Terminal")}, ResizablePanelGroupOptions{Vertical: true}).Style(s.Size(s.Fill, s.Fill))
		}}
		ui.Row().Style(s.Padding(16)).Children(func() {
			ResizablePanelGroup(panelSizes(0.25, 0.5, 0.25), []ResizablePanel{pane("Files"), editor, pane("Outline")}, ResizablePanelGroupOptions{}).Style(s.Size(528, 228))
		})
	})
}

func TestResizablePanelGroupSizesEditedInPlace(t *testing.T) {
	r := panelTester(t, 0.5, 0.25, 0.25)
	r.want(t, "given sizes", 0, 0, 300, 150, 150)
	sizes := r.sizes.Peek()
	sizes[0], sizes[1] = 0.25, 0.5
	r.sizes.Notify()
	r.want(t, "swapped in place", 0, 0, 150, 300, 150)
}
