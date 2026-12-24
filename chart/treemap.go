package chart

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TreemapOptions configure a Treemap.
type TreemapOptions struct {
	Frame  ChartFrame
	Format func(v float64) string
}

// Treemap tiles the children at path; branches drill in.
func Treemap(path *ui.Signal[[]string], root func() ChartNode, opts TreemapOptions) ui.Element {
	if path == nil {
		panic(fmt.Sprintf("mujica: Treemap %q requires non-nil value signal", opts.Frame.Label))
	}
	if root == nil {
		panic(fmt.Sprintf("mujica: Treemap %q requires non-nil root", opts.Frame.Label))
	}
	size := core.FontSize(theme.CaptionSize)
	opens := core.Msg("chart.opens")
	wrap := ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0))
	drill := func(to []string) {
		path.Set(to)
		wrap.SetChanged()
	}
	return wrap.Children(func() {
		chartPath(func() string { return root().Name }, path, func() { wrap.SetChanged() })
		ch := NewChart(opts.Frame)
		ch.Build(func() ChartSpec {
			sp := treemapSpec(root(), path.Get(), opts, size, opens, drill)
			sp.Input = func(plot ui.Element) {
				plot.OnShortcut(0, ui.KeyBackspace, func() {
					if at := path.Peek(); len(at) > 0 {
						drill(slices.Clone(at[:len(at)-1]))
					}
				})
			}
			return sp
		})
	})
}

func treemapSpec(root ChartNode, at []string, opts TreemapOptions, size float32, opens string, drill func([]string)) ChartSpec {
	chartCheckTree(root)
	node := chartDescend(root, at)
	k := core.Resolved()
	pal := internal.Palette(k)
	var kids []ChartNode
	for _, ch := range node.Children {
		if ch.total() > 0 {
			kids = append(kids, ch)
		}
	}
	slices.SortStableFunc(kids, func(a, b ChartNode) int { return cmp.Compare(b.total(), a.total()) })
	sum := node.total()
	values := make([]float64, len(kids))
	for i, ch := range kids {
		values[i] = ch.total()
	}
	tiles := func(r ui.Rect) []ui.Rect { return squarify(values, r) }
	spec := ChartSpec{Marks: len(kids)}
	spec.Readout = func(i int) string {
		text := fmt.Sprintf("%s · %s · %.1f%%", kids[i].Name, ChartValue(values[i], opts.Format), 100*values[i]/sum)
		if len(kids[i].Children) > 0 {
			text += " · " + opens
		}
		return text
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		for i, t := range tiles(r) {
			if t.Contains(ui.Point{X: x, Y: y}) {
				return i
			}
		}
		return -1
	}
	spec.Activate = func(i int) {
		if len(kids[i].Children) > 0 {
			to := append(slices.Clone(at), kids[i].Name)
			slog.Debug("mujica: treemap drill", "path", strings.Join(to, "/"))
			drill(to)
		}
	}
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) {
		for i, t := range tiles(r) {
			bg := pal[i%len(pal)]
			p.Fill(t, bg, 2)
			p.Border(t, k.Surface, 2, 2)
			if i == active {
				p.Border(ui.Rect{X: t.X + 3, Y: t.Y + 3, W: t.W - 6, H: t.H - 6}, ChartInk(k, bg), 2, 1)
			}
			// Labels show only where tiles have room.
			if t.W >= 36 && t.H >= 22 {
				ink := ChartInk(k, bg)
				ChartText(p, chartFit(p, kids[i].Name, t.W-12, size), t.X+6, t.Y+5, size, ink, 0, 0)
				if t.H >= 40 {
					ChartText(p, chartFit(p, ChartValue(values[i], opts.Format), t.W-12, size), t.X+6, t.Y+22, size, ink, 0, 0)
				}
			}
		}
	}
	return spec
}
