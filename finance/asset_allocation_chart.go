package finance

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AllocationItem is an asset's value and target percent; ID keys it.
type AllocationItem struct {
	ID     string
	Name   string
	Value  float64
	Target float64
}

// AssetAllocationChartOptions configure an AssetAllocationChart.
type AssetAllocationChartOptions struct {
	Frame     chart.ChartFrame
	Version   func() int
	Tolerance float64
	Format    func(v float64) string
}

type allocationModel struct {
	items   []AllocationItem
	total   float64
	parts   []chart.ChartSlice
	markers map[string]int
}

func (m allocationModel) item(id string) AllocationItem {
	i := slices.IndexFunc(m.items, func(it AllocationItem) bool { return it.ID == id })
	if i < 0 {
		return AllocationItem{}
	}
	return m.items[i]
}

// AssetAllocationChart shows weights in a donut beside their drift from target.
func AssetAllocationChart[V ui.ListValue[AllocationItem]](items V, opts AssetAllocationChartOptions) ui.Element {
	if opts.Tolerance < 0 {
		panic("mujica: AssetAllocationChart Tolerance is negative")
	}
	if core.IsNil(items) {
		panic(fmt.Sprintf("mujica: AssetAllocationChart %q requires non-nil items", opts.Frame.Label))
	}
	tol := opts.Tolerance
	if tol == 0 {
		tol = 5
	}
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	other := core.Msg("pie_chart.other")
	read := core.List[AllocationItem](items)
	model := ui.NewMemoFunc(func() allocationModel {
		if opts.Version != nil {
			opts.Version()
		}
		m := allocationModel{items: read(), markers: map[string]int{}}
		targets := 0.0
		for _, it := range m.items {
			if it.Name == "" || it.Value < 0 || it.Target < 0 || math.IsNaN(it.Value) || math.IsNaN(it.Target) || math.IsInf(it.Value, 0) || math.IsInf(it.Target, 0) {
				panic("mujica: AllocationItem needs a Name and values ≥ 0")
			}
			m.total += it.Value
			targets += it.Target
		}
		if len(m.items) > 0 && math.Abs(targets-100) > 0.01 && targets != 0 {
			panic(fmt.Sprintf("mujica: AllocationItem targets sum to %v, not 100", targets))
		}
		core.Unique(m.items, func(it AllocationItem) string { return it.ID }, fmt.Sprintf("mujica: AssetAllocationChart %q", opts.Frame.Label))
		slicesOf := make([]chart.ChartSlice, len(m.items))
		for i, it := range m.items {
			slicesOf[i] = chart.ChartSlice{Label: it.Name, Value: it.Value}
		}
		m.parts = chart.PieMerge(slicesOf, 1, other)
		for _, it := range m.items {
			at := slices.IndexFunc(m.parts, func(part chart.ChartSlice) bool { return part.Label == it.Name })
			if at < 0 {
				at = len(m.parts) - 1
			}
			m.markers[it.ID] = at
		}
		return m
	}, nil)
	ui.Effect(func() { model.Get() })
	frame := opts.Frame
	if frame.Height == 0 {
		frame.Height = 220
	}
	root := ui.Row().Style(s.Gap(u*6), s.Align(s.Start), s.Wrap(true))
	return root.Children(func() {
		ui.Column().Style(s.Width(max(frame.Height+40, 300))).Children(func() {
			chart.PieChart(func() []chart.ChartSlice { return model.Get().parts }, chart.PieChartOptions{Frame: frame, Donut: true, Format: opts.Format})
		})
		ui.Show(func() bool { return model.Get().total != 0 }, func() {
			size := core.FontSize(theme.CaptionSize)
			columns := s.Columns(s.Tracks(s.Fr(2), s.Fr(1), s.Fr(1), s.Fr(2)))
			ui.Column().Style(s.MinWidth(340), s.Grow(1)).Children(func() {
				ui.Box().Style(columns, s.GapX(u*2), s.GapY(u*2)).Role(ui.RoleTable).Label(frame.Label).Children(func() {
					for _, h := range []string{"asset_allocation_chart.asset", "asset_allocation_chart.weight", "asset_allocation_chart.target", "asset_allocation_chart.drift"} {
						ui.Text(core.Msg(h)).Style(s.FontSize(size), s.TextColor(k.TextMuted)).Role(ui.RoleColumnHeader)
					}
				})
				list := ui.List(func() []AllocationItem { return model.Get().items }, func(it AllocationItem) string { return it.ID },
					func(it AllocationItem, _ ui.ListRow) {
						id := it.ID
						now := func() AllocationItem { return model.Get().item(id) }
						weight := func() float64 { return now().Value / model.Get().total * 100 }
						ui.Box().Style(columns, s.GapX(u*2), s.MinHeight(d.ControlHeight())).Children(func() {
							ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
								mark := ui.Box().Style(s.Size(12, 12))
								mark.Draw(func(p *ui.Painter, r ui.Rect) {
									at := model.Peek().markers[id]
									pal := internal.Palette(core.Resolved())
									internal.Marker(p, at, r.X+6, r.Y+6, 10, pal[at%len(pal)])
								})
								ui.Effect(func() {
									model.Get()
									mark.Repaint()
								})
								ui.Text(func() string { return now().Name }).Style(s.SingleLine(true))
							})
							ui.Text(func() string { return fmt.Sprintf("%.1f%%", weight()) }).Style(s.FontFeatures("tnum"), s.JustifySelf(s.End))
							ui.Text(func() string { return fmt.Sprintf("%.1f%%", now().Target) }).
								Style(s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.JustifySelf(s.End))
							allocationDrift(func() float64 { return weight() - now().Target }, tol)
						})
					})
				ui.Effect(func() {
					list.Style(s.Height(min(float32(len(model.Get().items))*d.ControlHeight(), 240)))
				})
			})
		})
	})
}

func allocationDrift(drift func() float64, tol float64) {
	k := core.Tokens()
	under, above := core.Msg("asset_allocation_chart.under"), core.Msg("asset_allocation_chart.over")
	over := func() bool { return math.Abs(drift()) > tol }
	ink := func() s.Color {
		if over() {
			return k.Warning
		}
		return k.TextMuted
	}
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.JustifySelf(s.End), s.TextColor(ink)).Children(func() {
		ui.Show(over, func() {
			ui.Icon(icons.Must("triangle-alert")).Style(s.Size(12, 12))
			ui.Text(func() string {
				if drift() < 0 {
					return under
				}
				return above
			}).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
		})
		ui.Text(func() string { return data.StatisticSigned(drift(), 1) + " pt" }).Style(s.FontFeatures("tnum"))
	})
}
