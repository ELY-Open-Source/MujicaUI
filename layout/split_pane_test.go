package layout

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type splitPaneProbe struct {
	*ui.Tester
	st               *ui.Signal[SplitPaneState]
	resized, toggled int
	// calls counts every OnChange, with a change or without.
	calls int
}

func (p *splitPaneProbe) size() float32   { return p.st.Peek().Size }
func (p *splitPaneProbe) collapsed() bool { return p.st.Peek().Collapsed }

func splitPaneTester(t *testing.T, st SplitPaneState, opts SplitPaneOptions, w, h float32) *splitPaneProbe {
	t.Helper()
	p := &splitPaneProbe{st: ui.NewSignal(st)}
	p.Tester = open(t, w, h, func() {
		was := st
		SplitPane(p.st, opts, func() { ui.Text("Files") }, func() { ui.Text("Editor") }).
			Style(s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
			p.calls++
			now := p.st.Peek()
			if now.Collapsed != was.Collapsed {
				p.toggled++
			} else if now.Size != was.Size {
				p.resized++
			}
			was = now
		})
	})
	t.Cleanup(func() {
		t.Helper()
		if p.calls != p.resized+p.toggled {
			t.Errorf("OnChange ran %d times for %d edits", p.calls, p.resized+p.toggled)
		}
	})
	return p
}

func at(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func TestSplitPaneStartsAtHalf(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{}, SplitPaneOptions{}, 401, 200)
	if p.size() != 200 {
		t.Fatalf("size %v, want 200", p.size())
	}
	if r, _ := p.Find("Editor"); r.X != 201 {
		t.Fatalf("second pane at %v, want 201", r.X)
	}
	if p.resized != 0 {
		t.Fatal("the first layout was reported as an edit")
	}
}

func TestSplitPaneKeyboard(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 150}, SplitPaneOptions{MinFirst: 100, MinSecond: 120}, 401, 200)
	p.Key(0, ui.KeyTab)
	if !p.Focused("Divider") {
		t.Fatal("Tab did not focus the divider")
	}
	p.Key(0, ui.KeyRight)
	if p.size() != 166 {
		t.Fatalf("Right moved to %v, want 166", p.size())
	}
	p.Key(0, ui.KeyHome)
	if p.size() != 100 {
		t.Fatalf("Home moved to %v, want the minimum 100", p.size())
	}
	p.Key(0, ui.KeyLeft)
	if p.size() != 100 || p.collapsed() {
		t.Fatalf("Left past the minimum gave %v collapsed=%v", p.size(), p.collapsed())
	}
	p.Key(0, ui.KeyEnd)
	if p.size() != 401-1-120 {
		t.Fatalf("End moved to %v, want 280", p.size())
	}
	p.Key(0, ui.KeyEnter)
	if p.collapsed() || p.toggled != 0 {
		t.Fatal("Enter collapsed a pane that is not collapsible")
	}
	if p.resized != 3 || p.calls != 3 {
		t.Fatalf("resized %d times in %d calls, want 3", p.resized, p.calls)
	}
}

func TestSplitPaneDragClampsToMinimum(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 200}, SplitPaneOptions{MinFirst: 80}, 401, 200)
	p.Press(at(200, 100), 0)
	p.MoveTo(at(240, 100))
	if p.size() != 240 {
		t.Fatalf("dragged to %v, want 240", p.size())
	}
	p.MoveTo(at(10, 100))
	p.MoveTo(at(5, 100))
	p.Release(at(5, 100))
	if p.calls != 2 {
		t.Fatalf("OnChange ran %d times, want 2: none while held at the minimum", p.calls)
	}
	if p.size() != 80 || p.collapsed() {
		t.Fatalf("dragged past the minimum to %v collapsed=%v, want 80", p.size(), p.collapsed())
	}
	if !p.Focused("Divider") {
		t.Fatal("drag did not focus the divider")
	}
}

func TestSplitPaneCollapseFirst(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 200}, SplitPaneOptions{MinFirst: 100, Collapsible: SplitPaneFirst}, 401, 200)
	// Dragging under half the minimum collapses; back over it opens again.
	p.Press(at(200, 100), 0)
	p.MoveTo(at(120, 100))
	if p.collapsed() || p.size() != 120 {
		t.Fatalf("at 120: size %v collapsed=%v", p.size(), p.collapsed())
	}
	p.MoveTo(at(40, 100))
	if !p.collapsed() || p.HasText("Files") {
		t.Fatalf("under half the minimum: collapsed=%v files shown=%v", p.collapsed(), p.HasText("Files"))
	}
	if r, _ := p.Find("Editor"); r.X != 1 {
		t.Fatalf("second pane at %v, want the whole width from 1", r.X)
	}
	p.MoveTo(at(160, 100))
	p.Release(at(160, 100))
	if p.collapsed() || p.size() != 160 {
		t.Fatalf("dragged back: size %v collapsed=%v", p.size(), p.collapsed())
	}
	// Keyboard: Left at the minimum collapses, Right opens, Enter toggles.
	p.Key(0, ui.KeyHome)
	p.Key(0, ui.KeyLeft)
	if !p.collapsed() {
		t.Fatal("Left at the minimum did not collapse")
	}
	p.Key(0, ui.KeyRight)
	if p.collapsed() || p.size() != 100 {
		t.Fatalf("Right did not reopen at 100: size %v collapsed=%v", p.size(), p.collapsed())
	}
	p.Key(0, ui.KeyEnter)
	if !p.collapsed() {
		t.Fatal("Enter did not collapse")
	}
	p.Key(0, ui.KeyEnter)
	if p.collapsed() || !p.HasText("Files") {
		t.Fatal("Enter did not reopen")
	}
	if p.toggled != 6 {
		t.Fatalf("toggled %d times, want 6", p.toggled)
	}
}

func TestSplitPaneCollapseSecondVertical(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 100},
		SplitPaneOptions{Vertical: true, MinSecond: 60, Collapsible: SplitPaneSecond}, 300, 201)
	p.Key(0, ui.KeyTab)
	p.Key(0, ui.KeyDown)
	if p.size() != 116 {
		t.Fatalf("Down moved to %v, want 116", p.size())
	}
	p.Key(0, ui.KeyEnd)
	p.Key(0, ui.KeyDown)
	if !p.collapsed() || p.HasText("Editor") {
		t.Fatal("Down past the second minimum did not collapse it")
	}
	p.Key(0, ui.KeyUp)
	if p.collapsed() || p.size() != 140 {
		t.Fatalf("Up did not reopen at 140: size %v collapsed=%v", p.size(), p.collapsed())
	}
}

func TestSplitPaneCollapseSecondByDrag(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 100},
		SplitPaneOptions{Vertical: true, MinSecond: 60, Collapsible: SplitPaneSecond}, 300, 201)
	p.Press(at(150, 100), 0)
	p.MoveTo(at(150, 185))
	if !p.collapsed() || p.size() != 100 || p.HasText("Editor") {
		t.Fatalf("under half the minimum: %+v", p.st.Peek())
	}
	p.MoveTo(at(150, 120))
	p.Release(at(150, 120))
	if p.collapsed() || p.size() != 120 || p.toggled != 2 {
		t.Fatalf("dragged back: %+v, toggled %d times", p.st.Peek(), p.toggled)
	}
}

// TestSplitPaneSmallMinimums goes under the 40 DIPs that ui.Split keeps for a pane.
func TestSplitPaneSmallMinimums(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 100}, SplitPaneOptions{MinFirst: 20, MinSecond: 25}, 401, 200)
	where := func(what string, size float32) {
		t.Helper()
		if r, _ := p.Find("Editor"); p.size() != size || r.X != size+1 {
			t.Fatalf("%s: size %v, second pane at %v; want %v and %v", what, p.size(), r.X, size, size+1)
		}
	}
	p.Press(at(100, 100), 0)
	p.MoveTo(at(22, 100))
	where("dragged to 22", 22)
	p.MoveTo(at(5, 100))
	p.Release(at(5, 100))
	where("dragged past the minimum", 20)
	p.Key(0, ui.KeyEnd)
	where("End", 375)
	p.Key(0, ui.KeyHome)
	where("Home", 20)
}

func TestSplitPaneDoubleClickToggles(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 200}, SplitPaneOptions{Collapsible: SplitPaneFirst}, 401, 200)
	p.ClickCount(at(200, 100), 1)
	p.ClickCount(at(200, 100), 2)
	if !p.collapsed() || p.size() != 200 {
		t.Fatalf("double click: collapsed=%v size %v, want collapsed keeping 200", p.collapsed(), p.size())
	}
	if p.calls != 1 {
		t.Fatalf("OnChange ran %d times, want 1", p.calls)
	}
}

// TestSplitPaneFollowsOutsideChange shows a change of the app's without a report.
func TestSplitPaneFollowsOutsideChange(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 200}, SplitPaneOptions{Collapsible: SplitPaneFirst}, 401, 200)
	for _, c := range []struct {
		st   SplitPaneState
		want float32
	}{{SplitPaneState{Size: 120}, 121}, {SplitPaneState{Size: 120, Collapsed: true}, 1}, {SplitPaneState{Size: 150}, 151}} {
		p.st.Set(c.st)
		p.Frame()
		if r, _ := p.Find("Editor"); r.X != c.want || p.HasText("Files") == c.st.Collapsed {
			t.Errorf("%+v: second pane at %v, want %v; files shown=%v", c.st, r.X, c.want, p.HasText("Files"))
		}
	}
	if p.resized+p.toggled != 0 {
		t.Errorf("the app's own changes were reported %d times", p.resized+p.toggled)
	}
}

// TestSplitPaneLeavesPaneKeys keeps the divider's keys out of the panes.
func TestSplitPaneLeavesPaneKeys(t *testing.T) {
	st := ui.NewSignal(SplitPaneState{Size: 200})
	tt := open(t, 401, 200, func() {
		SplitPane(st, SplitPaneOptions{Collapsible: SplitPaneFirst}, func() { ui.Text("Files") }, func() { ui.Button("Run") }).
			Style(s.Width(s.Fill), s.Height(s.Fill))
	})
	must(t, tt.Focus("Run"))
	for _, k := range []ui.Key{ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeyLeft} {
		tt.Key(0, k)
	}
	if got := st.Peek(); got != (SplitPaneState{Size: 200}) {
		t.Fatalf("keys in a pane made %+v", got)
	}
}

func TestSplitPaneRejects(t *testing.T) {
	none := func() {}
	pane := func(st SplitPaneState, opts SplitPaneOptions) func() {
		return func() { SplitPane(ui.NewSignal(st), opts, none, none) }
	}
	refuses(t, "mujica: SplitPane collapsed without a Collapsible pane", pane(SplitPaneState{Collapsed: true}, SplitPaneOptions{}))
	for _, bad := range []float32{-1, float32(math.NaN())} {
		for _, opts := range []SplitPaneOptions{{MinFirst: bad}, {MinSecond: bad}} {
			refuses(t, "mujica: SplitPane minimums must not be negative", pane(SplitPaneState{}, opts))
		}
	}
	refuses(t, "mujica: invalid SplitPane Collapsible", pane(SplitPaneState{}, SplitPaneOptions{Collapsible: 3}))
	refuses(t, "mujica: SplitPane needs a state and two panes", func() { SplitPane(nil, SplitPaneOptions{}, none, none) })
	// The app may set a bad state later too.
	p := splitPaneTester(t, SplitPaneState{Size: 200}, SplitPaneOptions{}, 401, 200)
	panics(t, "mujica: SplitPane collapsed without a Collapsible pane", func() { p.st.Set(SplitPaneState{Size: 200, Collapsed: true}) })
}

func TestSplitPaneSnapshot(t *testing.T) {
	snapshot(t, "split_pane", 420, 160, func() {
		k := core.Tokens()
		pane := func(text string, bg s.Color) func() {
			return func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(bg)).Children(func() { ui.Text(text) })
			}
		}
		ui.Column().Style(s.Padding(16)).Children(func() {
			SplitPane(ui.NewSignal(SplitPaneState{Size: 140}), SplitPaneOptions{}, pane("Files", k.Surface), pane("Editor", k.Background)).
				Style(s.Height(128), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4), s.Overflow(s.Clip))
		})
	})
}

func TestSplitPaneSizesInsideBorder(t *testing.T) {
	st := ui.NewSignal(SplitPaneState{Size: 150})
	var second ui.Element
	tt := open(t, 401, 200, func() {
		SplitPane(st, SplitPaneOptions{MinSecond: 120}, func() { ui.Text("Files") }, func() {
			second = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.RGB(0, 0, 0)))
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	// 399 DIPs inside the border: 278 + 1 divider + 120.
	if got, w := st.Peek().Size, second.Bounds().W; got != 278 || w != 120 {
		t.Fatalf("End gave size %v and second pane %v, want 278 and 120", got, w)
	}
	tt.Press(at(1+278, 100), 0)
	tt.MoveTo(at(1+200, 100))
	tt.Release(at(1+200, 100))
	if got := st.Peek().Size; got != 200 {
		t.Fatalf("drag to x=201 gave %v, want 200", got)
	}
}

func TestSplitPaneClampsOnResizeAlone(t *testing.T) {
	p := splitPaneTester(t, SplitPaneState{Size: 299}, SplitPaneOptions{}, 400, 200)
	p.Resize(250, 200)
	// 250 less the divider and the 40 DIP second minimum.
	if r, _ := p.Find("Editor"); p.size() != 209 || r.X != 210 {
		t.Fatalf("after resize: size %v, second pane at %v; want 209 and 210", p.size(), r.X)
	}
}
