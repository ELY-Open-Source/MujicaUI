package chart

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type HeatNode struct {
	Name     string
	Cap      float64
	Change   float64
	Children []HeatNode
}

// MarketHeatmapOptions configure a MarketHeatmap.
type MarketHeatmapOptions struct {
	Frame ChartFrame
	// Version follows; raise it when nodes change in place.
	Version func() int
	Scale   float64
}

type MarketHeatMemo struct {
	id            string
	Tiles         []MarketHeatTile
	Caps          []float64
	width, height float32
	Rects         []ui.Rect
	Visible       []int
	Small         []marketHeatCell
}

type MarketHeatTile struct {
	Name        string
	Cap, Change float64
	branch      bool
}

func MarketHeatmap(path *ui.Signal[[]string], root func() HeatNode, opts MarketHeatmapOptions) ui.Element {
	if opts.Scale < 0 || math.IsNaN(opts.Scale) || math.IsInf(opts.Scale, 0) || path == nil {
		panic("mujica: MarketHeatmap Scale is negative")
	}
	if root == nil {
		panic(fmt.Sprintf("mujica: MarketHeatmap %q requires non-nil root", opts.Frame.Label))
	}
	scale := cmp.Or(opts.Scale, 3)
	k, u := core.Tokens(), core.Density().Unit()
	words := heatWords{opens: core.Msg("chart.opens"), trend: [3]string{core.TrendWord(-1), core.TrendWord(0), core.TrendWord(1)}}
	// Mixes need resolved colors, so the trend is kept as its direction.
	redUp := core.TrendColor(1) == k.Danger
	color := func(ch float64) s.Color {
		r := core.Resolved()
		up, down := r.Success, r.Danger
		if redUp {
			up, down = down, up
		}
		col := r.TextMuted
		switch core.TrendSign(ch) {
		case 1:
			col = up
		case -1:
			col = down
		}
		return r.Surface.Mix(col, float32(0.15+0.85*min(math.Abs(ch)/scale, 1)))
	}
	size := core.FontSize(theme.CaptionSize)
	wrap := ui.Column().Style(s.Gap(u*2), s.MinWidth(0))
	drill := func(to []string) {
		path.Set(to)
		wrap.SetChanged()
	}
	return wrap.Children(func() {
		chartPath(func() string { return root().Name }, path, func() { wrap.SetChanged() })
		memo := &MarketHeatMemo{}
		ch := NewChart(opts.Frame)
		ch.Build(func() ChartSpec {
			all, at := root(), path.Get()
			node := marketHeatDescend(all, at)
			version := 0
			if opts.Version != nil {
				version = opts.Version()
			}
			memo.load(strings.Join(at, "/")+"|"+ChartID(node.Children)+fmt.Sprint(version), all, node)
			sp := marketHeatSpec(memo, at, words, color, size, drill)
			sp.Input = func(plot ui.Element) {
				plot.OnShortcut(0, ui.KeyBackspace, func() {
					if at := path.Peek(); len(at) > 0 {
						drill(slices.Clone(at[:len(at)-1]))
					}
				})
			}
			return sp
		})
		marketHeatLegend(scale, color)
	})
}

// heatWords is the heatmap's copy, read in the component's body.
type heatWords struct {
	opens string
	trend [3]string
}

// load rebuilds the tiles when id changes.
func (m *MarketHeatMemo) load(id string, root, node HeatNode) {
	if id == m.id {
		return
	}
	marketHeatCheck(root)
	m.id, m.Tiles, m.Caps, m.Rects = id, nil, nil, nil
	for _, ch := range node.Children {
		t := MarketHeatTile{ch.Name, ch.total(), ch.change(), len(ch.Children) > 0}
		if t.Cap > 0 {
			m.Tiles = append(m.Tiles, t)
		}
	}
	slices.SortStableFunc(m.Tiles, func(a, b MarketHeatTile) int { return cmp.Compare(b.Cap, a.Cap) })
	for _, t := range m.Tiles {
		m.Caps = append(m.Caps, t.Cap)
	}
}

func marketHeatSpec(memo *MarketHeatMemo, at []string, words heatWords, color func(float64) s.Color, size float32, drill func([]string)) ChartSpec {
	tiles, caps := memo.Tiles, memo.Caps
	spec := ChartSpec{Marks: len(tiles)}
	spec.Readout = func(i int) string {
		t := tiles[i]
		text := fmt.Sprintf("%s · %s %s%% · %s", t.Name, words.trend[core.TrendSign(t.Change)+1], data.StatisticSigned(t.Change, 2), data.StatisticFormat(t.Cap, 0))
		if t.branch {
			text += " · " + words.opens
		}
		return text
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		memo.Layout(caps, r)
		for i, t := range memo.Rects {
			if t.Contains(ui.Point{X: x, Y: y}) {
				return i
			}
		}
		return -1
	}
	spec.Activate = func(i int) {
		if tiles[i].branch {
			to := append(slices.Clone(at), tiles[i].Name)
			slog.Debug("mujica: market_heatmap drill", "path", strings.Join(to, "/"))
			drill(to)
		}
	}
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		k := core.Resolved()
		memo.Layout(caps, r)
		for _, cell := range memo.Small {
			p.Fill(ui.Rect{X: r.X + cell.x, Y: r.Y + cell.y, W: 4, H: 4}, color(cell.change), 0)
		}
		for _, i := range memo.Visible {
			t := memo.Rects[i]
			t.X, t.Y = t.X+r.X, t.Y+r.Y
			bg := color(tiles[i].Change)
			p.Fill(t, bg, 2)
			p.Border(t, k.Surface, 2, 2)
			ink := ChartInk(k, bg)
			if i == active {
				p.Border(ui.Rect{X: t.X + 3, Y: t.Y + 3, W: t.W - 6, H: t.H - 6}, ink, 2, 1)
			}
			// Signed percents say the direction without color.
			if t.W >= 40 && t.H >= 34 {
				ChartText(p, chartFit(p, tiles[i].Name, t.W-12, size), t.X+t.W/2, t.Y+t.H/2-1, size, ink, 0.5, 1)
				ChartText(p, data.StatisticSigned(tiles[i].Change, 2)+"%", t.X+t.W/2, t.Y+t.H/2+1, size, ink, 0.5, 0)
			}
		}
	}
	return spec
}

func marketHeatLegend(scale float64, color func(float64) s.Color) {
	k := core.Tokens()
	size := core.FontSize(theme.CaptionSize)
	ui.Row().Style(s.Gap(2)).Children(func() {
		for _, step := range []float64{-scale, -scale / 2, 0, scale / 2, scale} {
			ui.Column().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Size(44, 10), s.Background(func() s.Color { return color(step) }), s.Radius(1))
				ui.Text(data.StatisticSigned(step, 1)+"%").Style(s.FontSize(size), s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
			})
		}
	})
}

func (n HeatNode) total() float64 {
	if len(n.Children) == 0 {
		return n.Cap
	}
	s := 0.0
	for _, ch := range n.Children {
		s += ch.total()
	}
	return s
}

func (n HeatNode) change() float64 {
	if len(n.Children) == 0 {
		return n.Change
	}
	sum, w := 0.0, 0.0
	for _, ch := range n.Children {
		sum += ch.change() * ch.total()
		w += ch.total()
	}
	if w == 0 {
		return 0
	}
	return sum / w
}

// marketHeatCheck panics on unnamed, duplicate-sibling, negative or non-finite nodes.
func marketHeatCheck(n HeatNode) {
	if n.Name == "" || n.Cap < 0 || math.IsNaN(n.Cap) || math.IsInf(n.Cap, 0) || math.IsNaN(n.Change) || math.IsInf(n.Change, 0) {
		panic("mujica: heat nodes need a name, a finite cap ≥ 0 and a finite change")
	}
	seen := map[string]bool{}
	for _, ch := range n.Children {
		if seen[ch.Name] {
			panic("mujica: heat node has two children named " + ch.Name)
		}
		seen[ch.Name] = true
		marketHeatCheck(ch)
	}
}

func marketHeatDescend(root HeatNode, path []string) HeatNode {
	n := root
	for _, name := range path {
		i := slices.IndexFunc(n.Children, func(ch HeatNode) bool { return ch.Name == name })
		if i < 0 {
			panic("mujica: heatmap path has no node " + name)
		}
		n = n.Children[i]
	}
	return n
}

type marketHeatCell struct {
	x, y   float32
	change float64
}

func (m *MarketHeatMemo) Layout(caps []float64, r ui.Rect) {
	if m.Rects != nil && m.width == r.W && m.height == r.H {
		return
	}
	m.width, m.height = r.W, r.H
	m.Rects = squarify(caps, ui.Rect{W: r.W, H: r.H})
	m.Visible, m.Small = nil, nil
	type aggregate struct{ weight, change float64 }
	bins := map[[2]int]aggregate{}
	for i, t := range m.Rects {
		if t.W >= 4 && t.H >= 4 {
			m.Visible = append(m.Visible, i)
			continue
		}
		key := [2]int{int((t.X + t.W/2) / 4), int((t.Y + t.H/2) / 4)}
		a := bins[key]
		a.weight += caps[i]
		a.change += caps[i] * m.Tiles[i].Change
		bins[key] = a
	}
	for key, a := range bins {
		m.Small = append(m.Small, marketHeatCell{float32(key[0]) * 4, float32(key[1]) * 4, a.change / a.weight})
	}
	slices.SortFunc(m.Small, func(a, b marketHeatCell) int {
		if a.y != b.y {
			return cmp.Compare(a.y, b.y)
		}
		return cmp.Compare(a.x, b.x)
	})
}
