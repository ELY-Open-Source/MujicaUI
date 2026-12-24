package chart

import (
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartNode is a hierarchy node; branches sum their leaves.
type ChartNode struct {
	Name     string
	Value    float64
	Children []ChartNode
}

// total is the node's value, or its children's sum.
func (n ChartNode) total() float64 {
	if len(n.Children) == 0 {
		return n.Value
	}
	s := 0.0
	for _, ch := range n.Children {
		s += ch.total()
	}
	return s
}

// chartCheckTree panics on unnamed, duplicate-sibling or negative nodes.
func chartCheckTree(n ChartNode) {
	if n.Name == "" || n.Value < 0 || math.IsNaN(n.Value) || math.IsInf(n.Value, 0) {
		panic("mujica: chart nodes need a name and a finite value ≥ 0")
	}
	seen := map[string]bool{}
	for _, ch := range n.Children {
		if seen[ch.Name] {
			panic("mujica: chart node has two children named " + ch.Name)
		}
		seen[ch.Name] = true
		chartCheckTree(ch)
	}
}

// chartDescend returns the node at path, panicking if unknown.
func chartDescend(root ChartNode, path []string) ChartNode {
	n := root
	for _, name := range path {
		i := slices.IndexFunc(n.Children, func(ch ChartNode) bool { return ch.Name == name })
		if i < 0 {
			panic("mujica: chart path has no node " + name)
		}
		n = n.Children[i]
	}
	return n
}

// chartPath shows Back and the breadcrumb; moved runs after a move up.
func chartPath(root func() string, path *ui.Signal[[]string], moved func()) {
	k, u := core.Tokens(), core.Density().Unit()
	back := core.Msg("chart.back")
	up := func(to []string) {
		path.Set(to)
		slog.Debug("mujica: chart path", "path", strings.Join(to, "/"))
		moved()
	}
	ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Wrap(true)).Children(func() {
		core.IconAction(icons.Must("chevron-left"), back, func() {
			if at := path.Peek(); len(at) > 0 {
				up(slices.Clone(at[:len(at)-1]))
			}
		}).Disabled(func() bool { return len(path.Get()) == 0 })
		names := func() []string { return append([]string{root()}, path.Get()...) }
		ui.DynamicOn(func() string { return strings.Join(names(), "\x00") }, func(string) {
			all := ui.Untrack(names)
			for i, name := range all {
				if i > 0 {
					ui.Text("›").Style(s.TextColor(k.TextMuted))
				}
				if i == len(all)-1 {
					ui.Text(name).Style(s.FontWeight(600), s.SingleLine(true))
					continue
				}
				crumb := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.Padding(0, u), s.Radius(theme.ControlRadius), s.TextColor(k.AccentText))
				crumb.OnClick(func() { up(slices.Clone(all[1 : i+1])) }).Children(func() {
					ui.Text(name).Style(s.Underline(true), s.SingleLine(true))
				})
			}
		})
	})
}

// chartFit shortens str with an ellipsis to fit w.
func chartFit(p *ui.Painter, str string, w, size float32) string {
	r := []rune(str)
	for len(r) > 0 {
		t := string(r)
		if len(r) < len([]rune(str)) {
			t += "…"
		}
		if p.ShapeText(t, s.FontSize(size), 0).Width <= w {
			return t
		}
		r = r[:len(r)-1]
	}
	return ""
}

// squarify tiles descending values into near-square rectangles.
func squarify(values []float64, r ui.Rect) []ui.Rect {
	out := make([]ui.Rect, len(values))
	total := 0.0
	for _, v := range values {
		total += v
	}
	if total <= 0 {
		return out
	}
	scale := float64(r.W*r.H) / total
	for i := 0; i < len(values); {
		side := float64(min(r.W, r.H))
		j, best := i+1, math.Inf(1)
		for ; j <= len(values); j++ {
			worst := squarifyWorst(values[i:j], side, scale)
			if worst > best {
				break
			}
			best = worst
		}
		j--
		row := 0.0
		for _, v := range values[i:j] {
			row += v * scale
		}
		thick := float32(row / side)
		at := float32(0)
		for k := i; k < j; k++ {
			l := float32(values[k]*scale) / thick
			if r.W >= r.H {
				out[k] = ui.Rect{X: r.X, Y: r.Y + at, W: thick, H: l}
			} else {
				out[k] = ui.Rect{X: r.X + at, Y: r.Y, W: l, H: thick}
			}
			at += l
		}
		if r.W >= r.H {
			r.X, r.W = r.X+thick, r.W-thick
		} else {
			r.Y, r.H = r.Y+thick, r.H-thick
		}
		i = j
	}
	return out
}

// squarifyWorst is a row's worst aspect ratio along side.
func squarifyWorst(row []float64, side, scale float64) float64 {
	sum, lo, hi := 0.0, math.Inf(1), 0.0
	for _, v := range row {
		a := v * scale
		sum, lo, hi = sum+a, min(lo, a), max(hi, a)
	}
	if lo == 0 {
		return math.Inf(1)
	}
	s2 := side * side
	return max(s2*hi/(sum*sum), sum*sum/(s2*lo))
}
