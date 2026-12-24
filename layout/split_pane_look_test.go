package layout

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TestSplitPaneColorsDividerInUse reads the line and a collapsed pane's tab at rest, hovered and held.
func TestSplitPaneColorsDividerInUse(t *testing.T) {
	rgba := func(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
	for _, dark := range []bool{false, true} {
		k := theme.Light()
		if dark {
			k = theme.Dark()
		}
		for _, vertical := range []bool{false, true} {
			// tab is a pixel of the tab beside the line.
			for side, c := range map[SplitPaneSide]struct{ line, tab float32 }{SplitPaneFirst: {0, 1}, SplitPaneSecond: {400, 399}} {
				point := func(along, across float32) ui.Point {
					if vertical {
						return at(across, along)
					}
					return at(along, across)
				}
				st := ui.NewSignal(SplitPaneState{Size: 100, Collapsed: true})
				tt := snaptest.Open(t, 401, 401, core.Settings{}, ui.TesterOptions{Dark: dark}, func() {
					SplitPane(st, SplitPaneOptions{Vertical: vertical, Collapsible: side}, func() { ui.Button("Go") }, func() { ui.Button("Go") }).
						Style(s.Width(s.Fill), s.Height(s.Fill))
				})
				want := func(what string, c1 s.Color) {
					t.Helper()
					tt.Frame()
					img := tt.Image()
					line, tab := point(c.line, 20), point(c.tab, 200)
					if l, m := img.RGBAAt(int(line.X), int(line.Y)), img.RGBAAt(int(tab.X), int(tab.Y)); l != rgba(c1) || m != rgba(c1) {
						t.Errorf("dark %v vertical %v side %v, %s: line %v, tab %v, want %v", dark, vertical, side, what, l, m, rgba(c1))
					}
				}
				want("at rest", k.ControlBorder)
				tt.MoveTo(point(c.line, 100))
				want("hovered", k.AccentText)
				tt.MoveTo(point(200, 100))
				want("left", k.ControlBorder)
				tt.Press(point(c.line, 100), 0)
				tt.MoveTo(point(c.line, 900))
				want("held from outside", k.AccentText)
				tt.Release(point(c.line, 900))
				want("released outside", k.ControlBorder)
				in, _ := tt.Find("Go")
				tt.Press(at(in.X+in.W/2, in.Y+in.H/2), 0)
				tt.MoveTo(point(c.line, 100))
				want("a button of a pane held over it", k.ControlBorder)
				tt.Release(point(c.line, 100))
			}
		}
	}
}

// TestSplitPaneTabRightToLeft marks the right edge, where the first pane is.
func TestSplitPaneTabRightToLeft(t *testing.T) {
	st := ui.NewSignal(SplitPaneState{Size: 100, Collapsed: true})
	tt := open(t, 401, 200, func() {
		SplitPane(st, SplitPaneOptions{Collapsible: SplitPaneFirst}, func() {}, func() {}).Style(s.Width(s.Fill), s.Height(s.Fill))
	})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	img, edge := tt.Image(), theme.Light().ControlBorder
	want := color.RGBA{edge.R, edge.G, edge.B, 255}
	if left, right := img.RGBAAt(0, 100), img.RGBAAt(399, 100); left == want || right != want {
		t.Fatalf("left edge %v, right edge %v; want the tab on the right in %v", left, right, want)
	}
}

// TestSplitPaneHugsWhatItShows has no size along the split: the root follows the panes as they show.
func TestSplitPaneHugsWhatItShows(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		st, long := ui.NewSignal(SplitPaneState{Size: 80}), ui.NewSignal(float32(90))
		var root, second ui.Element
		box, along := ui.Row, func(e ui.Element) (from, size float32) { return e.Bounds().X, e.Bounds().W }
		length := func(v func() float32) s.Attr { return s.Of(s.Width(v), s.Height(20)) }
		if vertical {
			box, along = ui.Column, func(e ui.Element) (from, size float32) { return e.Bounds().Y, e.Bounds().H }
			length = func(v func() float32) s.Attr { return s.Of(s.Height(v), s.Width(20)) }
		}
		tt := open(t, 600, 600, func() {
			box().Style(s.Align(s.Start)).Children(func() {
				root = SplitPane(st, SplitPaneOptions{Vertical: vertical, Collapsible: SplitPaneFirst}, func() {
					ui.Box().Style(length(func() float32 { return 60 }), s.NoShrink(true))
				}, func() { second = ui.Box().Style(length(long.Get), s.NoShrink(true)) })
			})
		})
		want := func(what string, size, at float32) {
			t.Helper()
			tt.Frame()
			tt.Frame()
			_, got := along(root)
			if from, _ := along(second); got != size || from != at {
				t.Errorf("vertical %v, %s: root %v, second pane at %v; want %v and %v", vertical, what, got, from, size, at)
			}
		}
		want("size 80", 171, 81)
		st.Set(SplitPaneState{Size: 100})
		want("size 100", 191, 101)
		long.Set(120)
		want("a longer second pane", 221, 101)
		st.Set(SplitPaneState{Size: 100, Collapsed: true})
		want("collapsed", 121, 1)
	}
}

// TestSplitPaneKeepsItsLeastWidth is in a row too narrow for it: it gives no room up that its panes need, nor its size.
func TestSplitPaneKeepsItsLeastWidth(t *testing.T) {
	st, long := ui.NewSignal(SplitPaneState{Size: 200}), ui.NewSignal(float32(200))
	var root ui.Element
	tt := open(t, 600, 600, func() {
		ui.Row().Style(s.Size(300, 300)).Children(func() {
			root = SplitPane(st, SplitPaneOptions{}, func() { ui.Text("Files") }, func() {
				ui.Box().Style(s.Width(long), s.Height(20), s.NoShrink(true))
			})
			block(100, 100).Style(s.NoShrink(true))
		})
	})
	for _, c := range []struct{ second, root float32 }{{200, 401}, {250, 451}, {120, 321}} {
		long.Set(c.second)
		tt.Frame()
		tt.Frame()
		if w := root.Bounds().W; w != c.root || st.Peek().Size != 200 {
			t.Errorf("second pane of %v: root %v wide, size %v; want %v and 200", c.second, w, st.Peek().Size, c.root)
		}
	}
}

// TestSplitPaneHugsAcross is as high as the panes' text is at the widths they show.
func TestSplitPaneHugsAcross(t *testing.T) {
	const words = "The quick brown fox jumps over the lazy dog"
	var root, first, second ui.Element
	open(t, 600, 600, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			root = SplitPane(ui.NewSignal(SplitPaneState{Size: 80}), SplitPaneOptions{},
				func() { first = ui.Text(words) }, func() { second = ui.Text(words) })
		})
	})
	h, a, b := root.Bounds().H, first.Bounds(), second.Bounds()
	if a.W != 80 || b.W != 219 || a.H <= b.H || h != a.H {
		t.Fatalf("root %v high around panes %+v and %+v", h, a, b)
	}
}

// TestSplitPaneTakesNaNAsUnset starts at half, at the mount and later.
func TestSplitPaneTakesNaNAsUnset(t *testing.T) {
	nan := SplitPaneState{Size: float32(math.NaN())}
	p := splitPaneTester(t, nan, SplitPaneOptions{}, 401, 200)
	half := func(when string) {
		t.Helper()
		if r, _ := p.Find("Editor"); p.size() != 200 || r.X != 201 {
			t.Fatalf("%s: size %v, second pane at %v; want 200 and 201", when, p.size(), r.X)
		}
	}
	half("mounted")
	p.st.Set(SplitPaneState{Size: 120})
	p.Frame()
	p.st.Set(nan)
	p.Frame()
	half("set later")
}
