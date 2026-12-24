package chart

import (
	"fmt"
	"log/slog"
	"maps"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartLegendItem is a series key: name, color and marker shape.
type ChartLegendItem struct {
	Name  string
	Color s.Color
	// Shape selects circle, square, diamond, triangle, or inverted triangle.
	Shape int
}

// ChartLegendOptions configure a ChartLegend.
type ChartLegendOptions struct {
	Vertical bool
	// MaxItems folds overflow; zero shows all items.
	MaxItems int
	// OnToggle runs as a key switches a series.
	OnToggle func(name string)
	// OnExpand runs as the overflow opens or folds.
	OnExpand func(open bool)
}

// ChartLegend lists series; hidden, when set, enables visibility toggles.
func ChartLegend[V ui.ListValue[ChartLegendItem]](hidden *ui.Signal[map[string]bool], items V, opts ChartLegendOptions) ui.Element {
	if opts.MaxItems < 0 {
		panic("mujica: ChartLegend MaxItems must be ≥ 0")
	}
	list := core.List[ChartLegendItem](items)
	// Read through a memo, an entry's effect follows a signal even for fixed items.
	listed := ui.NewMemoFunc(list, nil)
	checked := func() []ChartLegendItem {
		all := list()
		seen := map[string]bool{}
		for _, it := range all {
			if it.Name == "" || seen[it.Name] {
				panic("mujica: ChartLegend items need unique names")
			}
			seen[it.Name] = true
		}
		return all
	}
	k, u := core.Tokens(), core.Density().Unit()
	root := ui.Row().Style(s.Gap(u*3), s.Wrap(true))
	orient := ui.Horizontal
	if opts.Vertical {
		root.Style(s.Direction(s.Vertical), s.Gap(u), s.Align(s.Start))
		orient = ui.Vertical
	}
	open := ui.NewSignal(false)
	more := func() int {
		if opts.MaxItems > 0 {
			return max(0, len(checked())-opts.MaxItems)
		}
		return 0
	}
	shown := func() []ChartLegendItem {
		all := checked()
		if opts.MaxItems > 0 && len(all) > opts.MaxItems && !open.Get() {
			return all[:opts.MaxItems]
		}
		return all
	}
	moreText, fewerText := core.Msg("chart_legend.more"), core.Msg("chart_legend.fewer")
	return root.FocusGroup(orient).Children(func() {
		ui.For(shown, func(it ChartLegendItem) string { return it.Name }, func(it ChartLegendItem) {
			name := it.Name
			item := func() ChartLegendItem {
				for _, v := range listed.Get() {
					if v.Name == name {
						return v
					}
				}
				return it
			}
			chartLegendEntry(root, hidden, name, item, opts.OnToggle)
		})
		ui.Show(func() bool { return more() > 0 }, func() {
			b := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.TextColor(k.AccentText), s.Hover(s.Background(k.SurfaceHover)))
			b.OnClick(func() {
				open.Set(!open.Peek())
				slog.Debug("mujica: chart_legend fold", "open", open.Peek())
				if opts.OnExpand != nil {
					opts.OnExpand(open.Peek())
				}
			}).Children(func() {
				ui.Text(func() string {
					if open.Get() {
						return fewerText
					}
					return fmt.Sprintf(moreText, more())
				}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			})
		})
	})
}

// chartLegendEntry builds a series visibility control, or a plain key without hidden.
func chartLegendEntry(root ui.Element, hidden *ui.Signal[map[string]bool], name string, item func() ChartLegendItem, onToggle func(string)) {
	k, u := core.Tokens(), core.Density().Unit()
	on := func() bool { return hidden == nil || !hidden.Get()[name] }
	style := s.Of(s.Direction(s.Horizontal), s.MinWidth(theme.MinHitSize), s.MinHeight(core.Density().ControlHeight()), s.Gap(u*2), s.Align(s.Center), s.Padding(0, u), s.Radius(theme.ControlRadius))
	var e ui.Element
	if hidden == nil {
		e = ui.Row().Style(style)
	} else {
		box := ui.NewSignal(!hidden.Peek()[name])
		ui.Watch(on, func(v, _ bool) { box.Set(v) })
		e = ui.CheckboxBase(box).Style(style, s.Hover(s.Background(k.SurfaceHover))).Label(name)
		e.OnChange(func() {
			m := maps.Clone(hidden.Peek())
			if m == nil {
				m = map[string]bool{}
			}
			m[name] = !box.Peek()
			hidden.Set(m)
			slog.Debug("mujica: chart_legend toggle", "series", name, "visible", box.Peek())
			root.SetChanged()
			if onToggle != nil {
				onToggle(name)
			}
		})
	}
	e.Children(func() {
		mark := ui.Box().Style(s.Size(12, 12), s.Shrink(0))
		var it ChartLegendItem
		var lit bool
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			if lit {
				internal.Marker(p, it.Shape, r.X+6, r.Y+6, 10, it.Color)
			} else {
				p.Border(r, k.TextMuted, 1, 2)
			}
		})
		ui.Effect(func() {
			lit, it = on(), item()
			mark.Repaint()
		})
		ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.Dynamic(func() s.Attr {
			if on() {
				return s.TextColor(k.Text)
			}
			return s.Of(s.Strikethrough(true), s.TextColor(k.TextMuted))
		}))
	})
}
