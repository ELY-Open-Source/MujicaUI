package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

// PriceAlertLine holds a draggable, caller-owned price threshold.
type PriceAlertLine struct {
	ID    string
	Price float64
	// Label shows beside the price; empty shows the price only.
	Label string
}

// CompareSymbol holds aligned closes for percent comparison.
type CompareSymbol struct {
	Name   string
	Closes []float64
}

// compareLines normalizes prices and compared symbols into percentages.
func (m *mktCore) compareLines() {
	if m.opts.Compare == nil || len(m.opts.Compare.Get()) == 0 || m.to <= m.from {
		return
	}
	m.base = m.candles[m.from].Close
	if m.base == 0 {
		panic("mujica: percent comparison needs a nonzero base close")
	}
	pal := internal.Palette(m.k)
	for i := range m.overlays {
		line := &m.overlays[i]
		values := line.values
		base := m.base
		line.values = ChartMemo(m.ch, fmt.Sprint("compare.overlay.", i), [2]any{ChartID(values), base}, func() []float64 {
			out := make([]float64, len(values))
			for j, v := range values {
				out[j] = (v/base - 1) * 100
			}
			return out
		})
	}
	for i, s := range m.opts.Compare.Get() {
		if s.Name == "" || len(s.Closes) != len(m.candles) {
			panic(fmt.Sprintf("mujica: CompareSymbol %q needs a Name and one close per candle", s.Name))
		}
		ChartMemo(m.ch, "compare.check."+s.Name, ChartID(s.Closes), func() bool {
			for _, v := range s.Closes {
				if math.IsInf(v, 0) || (!math.IsNaN(v) && v <= 0) {
					panic("mujica: compared closes must be positive or NaN")
				}
			}
			return true
		})
		base := math.NaN()
		for j := m.from; j < m.to && math.IsNaN(base); j++ {
			base = s.Closes[j]
		}
		closes := s.Closes
		vals := ChartMemo(m.ch, "compare."+s.Name, [2]any{ChartID(closes), math.Float64bits(base)}, func() []float64 {
			out := make([]float64, len(closes))
			for j, v := range closes {
				out[j] = (v/base - 1) * 100
			}
			return out
		})
		m.overlays = append(m.overlays, mktLine{name: s.Name, values: vals, color: pal[(i+1)%len(pal)], shape: i + 1})
	}
}

// CompareLegend shows series markers and removal actions.
func CompareLegend(symbols *ui.Signal[[]CompareSymbol]) ui.Element {
	if symbols == nil {
		panic("mujica: CompareLegend needs symbols")
	}
	k, u := core.Tokens(), core.Density().Unit()
	name := func(v CompareSymbol) string { return v.Name }
	listed := func() []CompareSymbol {
		list := symbols.Get()
		core.Unique(list, name, "mujica: CompareLegend")
		return list
	}
	remove := core.Msg("compare_symbol.remove")
	row := ui.Row().Style(s.Wrap(true), s.Gap(u*2)).Role(ui.RoleList).Label(core.Msg("compare_symbol.label"))
	return row.Children(func() {
		ui.For(listed, name, func(v CompareSymbol) {
			symbol := v.Name
			index := func() int {
				return slices.IndexFunc(symbols.Get(), func(o CompareSymbol) bool { return o.Name == symbol })
			}
			item := ui.Row().Style(s.Align(s.Center), s.Gap(u), s.Padding(0, 0, 0, u*2), s.Radius(6), s.BorderWidth(1), s.BorderColor(k.Border))
			item.Role(ui.RoleListItem).Label(symbol).Children(func() {
				mark := ui.Box().Style(s.Size(10, 10))
				at := 0
				var col s.Color
				mark.Draw(func(p *ui.Painter, r ui.Rect) { internal.Marker(p, at+1, r.X+5, r.Y+5, 9, col) })
				ui.Effect(func() {
					pal := internal.Palette(core.Resolved())
					at = max(index(), 0)
					col = pal[(at+1)%len(pal)]
					mark.Repaint()
				})
				ui.Text(symbol).Style(s.SingleLine(true))
				core.IconAction(icons.Must("x"), fmt.Sprintf(remove, symbol), func() {
					list := symbols.Peek()
					i := slices.IndexFunc(list, func(o CompareSymbol) bool { return o.Name == symbol })
					if i < 0 {
						return
					}
					slog.Debug("mujica: compare_symbol removed", "name", symbol)
					symbols.Set(append(list[:i:i], list[i+1:]...))
					row.SetChanged()
				})
			})
		})
	})
}

// alertsCheck fires callbacks when the latest close crosses thresholds.
func (m *mktCore) alertsCheck(off bool) {
	if m.opts.Alerts != nil {
		seen := map[string]bool{}
		for _, a := range m.opts.Alerts.Peek() {
			if a.ID == "" || seen[a.ID] || math.IsNaN(a.Price) || math.IsInf(a.Price, 0) {
				panic("mujica: alerts need unique IDs and finite prices")
			}
			seen[a.ID] = true
		}
	}
	if m.opts.Alerts == nil || len(m.candles) == 0 {
		return
	}
	last := m.candles[len(m.candles)-1]
	if !off && m.st.alertSeen && last.Close != m.st.lastClose && m.opts.OnAlert != nil {
		for _, a := range m.opts.Alerts.Peek() {
			if (m.st.lastClose-a.Price)*(last.Close-a.Price) <= 0 && m.st.lastClose != a.Price {
				slog.Debug("mujica: price_alert_line crossed", "id", a.ID)
				m.opts.OnAlert(a, last)
			}
		}
	}
	m.st.lastClose, m.st.alertSeen = last.Close, true
}

// alertAt is the threshold under a press, or -1.
func (m *mktCore) alertAt(g mktGeom, x, y float32) int {
	found := -1
	if m.opts.Alerts == nil || m.base != 0 {
		return found
	}
	for i, a := range m.opts.Alerts.Peek() {
		if g.plot.Contains(ui.Point{X: x, Y: y}) && math.Abs(float64(g.ys.Map(a.Price)-y)) <= 14 {
			found = i
		}
	}
	return found
}

// alertDrag moves the threshold captured by the initial press.
func (m *mktCore) alertDrag(g mktGeom, i int, y float32) {
	if m.base != 0 || i >= len(m.opts.Alerts.Peek()) {
		return
	}
	spec := input.NumberInputResolve(input.NumberInputOptions{Step: math.Pow10(-m.dec), Precision: m.dec})
	m.alertSet(i, spec.Round(g.ys.Invert(y)))
}

// paintAlerts draws dashed thresholds and price labels.
func (m *mktCore) paintAlerts(p *ui.Painter, g mktGeom, size float32) {
	if m.opts.Alerts == nil || m.base != 0 {
		return
	}
	for i, a := range m.opts.Alerts.Peek() {
		y := chartSnap(p, g.ys.Map(a.Price))
		if i == m.st.alertFocus {
			p.FillPath(internal.Diamond(chartSnap(p, g.plot.X+8), y, 9), m.k.Warning)
		}
		for x := g.plot.X; x < g.plot.X+g.plot.W; x += 8 {
			p.Line(x, y, min(x+4, g.plot.X+g.plot.W), y, 1, m.k.Warning)
		}
		text := core.PriceUngrouped(a.Price, m.dec)
		if a.Label != "" {
			text = a.Label + " " + text
		}
		mktTag(p, g.plot.X+g.plot.W, y, fmt.Sprintf(core.Msg("price_alert_line.tag"), text), size, m.k.Warning, m.k.Surface)
	}
}
