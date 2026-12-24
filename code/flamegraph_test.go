package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func flameSample() *FlameNode {
	return &FlameNode{Name: "main", Value: 100, Children: []FlameNode{
		{Name: "court.Seal", Value: 60, Children: []FlameNode{
			{Name: "wax.Melt", Value: 40},
			{Name: "ink.Dry", Value: 15},
		}},
		{Name: "ledger.Write", Value: 30},
	}}
}

type flameProbe struct {
	root     *ui.Signal[*FlameNode]
	state    *ui.Signal[FlamegraphState]
	opts     FlamegraphOptions
	disabled bool
	changed  int
}

func newFlameProbe(root *FlameNode, st FlamegraphState, opts FlamegraphOptions) *flameProbe {
	return &flameProbe{root: ui.NewSignal(root), state: ui.NewSignalFunc(st, nil), opts: opts}
}

func (p *flameProbe) view() {
	Flamegraph(p.root.Get, p.state, p.opts).OnChange(func() { p.changed++ }).Disabled(p.disabled)
}

func TestFlamegraphPaletteContrast(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		for i, col := range FlamegraphPalette(k) {
			if r := theme.Contrast(col, k.Surface); r < 3 {
				t.Errorf("dark=%v color %d contrast %.2f < 3", k.Dark, i, r)
			}
		}
	}
}

func TestFlamegraphClickZoomAndEscape(t *testing.T) {
	p := newFlameProbe(flameSample(), FlamegraphState{}, FlamegraphOptions{Unit: "ms"})
	tt := open(t, 600, 300, p.view)
	g, _ := tt.Find("Flame graph")
	// Row 1, at 30% of the width, is court.Seal.
	tt.ClickAt(ui.Point{X: g.X + g.W*0.3, Y: g.Y + flameRow*1.5})
	zoom := p.state.Peek().Zoom
	if len(zoom) != 1 || zoom[0] != 0 || p.changed != 1 {
		t.Fatalf("zoom %v changed %d", zoom, p.changed)
	}
	if x, w := flameSpan(p.root.Peek(), zoom, []int{0, 0}); x != 0 || w < 0.66 || w > 0.67 {
		t.Fatalf("wax.Melt spans %v+%v of the zoomed width", x, w)
	}
	if !tt.HasText("court.Seal: 60.0 ms, 60.0% of total") {
		t.Fatalf("readout %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if len(p.state.Peek().Zoom) != 0 {
		t.Fatalf("Escape left zoom %v", p.state.Peek().Zoom)
	}
}

func TestFlamegraphKeyboardReadout(t *testing.T) {
	p := newFlameProbe(flameSample(), FlamegraphState{}, FlamegraphOptions{Unit: "ms"})
	tt := open(t, 600, 300, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Flame graph") {
		t.Fatal("Tab did not reach the graph")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if f := p.state.Peek().Focus; len(f) != 2 || f[1] != 1 || p.changed != 3 {
		t.Fatalf("focus %v changed %d", f, p.changed)
	}
	want := "ink.Dry: 15.0 ms, 15.0% of total"
	if !tt.HasText(want) {
		t.Fatalf("readout %q", tt.Texts())
	}
	found := false
	for _, a := range tt.Announcements() {
		found = found || a == want
	}
	if !found {
		t.Fatalf("readout not announced: %q", tt.Announcements())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if len(p.state.Peek().Zoom) != 1 {
		t.Fatalf("Enter zoomed to %v", p.state.Peek().Zoom)
	}
}

func TestFlamegraphFollowsOutsideAndSearch(t *testing.T) {
	p := newFlameProbe(flameSample(), FlamegraphState{}, FlamegraphOptions{Unit: "ms"})
	tt := open(t, 600, 300, p.view)
	p.state.Set(FlamegraphState{Focus: []int{1}})
	tt.Frame()
	if !tt.HasText("ledger.Write: 30.0 ms, 30.0% of total") || p.changed != 0 {
		t.Fatalf("readout %q changed %d", tt.Texts(), p.changed)
	}
	if err := tt.Click("Highlight frames"); err != nil {
		t.Fatal(err)
	}
	tt.Type("wax")
	if p.state.Peek().Query != "wax" || p.changed == 0 {
		t.Fatalf("query %q changed %d", p.state.Peek().Query, p.changed)
	}
	p.root.Set(nil)
	tt.Frame()
	if !tt.HasText("No profile") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFlamegraphSearchAndStates(t *testing.T) {
	root := flameSample()
	if hit := flameHit(root, nil, 0.2, 2); len(hit) != 2 || flameAt(root, hit).Name != "wax.Melt" {
		t.Fatalf("hit %v", hit)
	}
	q := newFlameProbe(root, FlamegraphState{Query: "wax"}, FlamegraphOptions{})
	if tt := open(t, 600, 300, q.view); !tt.HasText("wax") || q.changed != 0 {
		t.Fatalf("query not shown: %q changed %d", tt.Texts(), q.changed)
	}
	status := func() data.DataStatus { return data.DataFailed }
	p := newFlameProbe(nil, FlamegraphState{}, FlamegraphOptions{Status: status, Error: func() string { return "profile unreadable" }})
	tt := open(t, 600, 300, p.view)
	if !tt.HasText("profile unreadable") {
		t.Fatalf("texts %q", tt.Texts())
	}
	p = newFlameProbe(nil, FlamegraphState{}, FlamegraphOptions{})
	tt = open(t, 600, 300, p.view)
	if !tt.HasText("No profile") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFlamegraphInvalidAndDisabled(t *testing.T) {
	p := newFlameProbe(flameSample(), FlamegraphState{}, FlamegraphOptions{})
	p.disabled = true
	tt := open(t, 600, 300, p.view)
	g, _ := tt.Find("Flame graph")
	tt.ClickAt(ui.Point{X: g.X + g.W*0.3, Y: g.Y + flameRow*1.5})
	if len(p.state.Peek().Zoom) != 0 {
		t.Fatal("disabled graph zoomed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("children above their parent did not panic")
		}
	}()
	bad := &FlameNode{Name: "x", Value: 1, Children: []FlameNode{{Name: "y", Value: 2}}}
	open(t, 600, 300, newFlameProbe(bad, FlamegraphState{}, FlamegraphOptions{}).view)
}

func TestFlamegraphSnapshot(t *testing.T) {
	snapshot(t, "flamegraph", 560, 200, func() {
		p := newFlameProbe(flameSample(), FlamegraphState{Focus: []int{0, 1}}, FlamegraphOptions{Unit: "ms"})
		ui.Column().Style(s.Padding(12)).Children(p.view)
	})
}
