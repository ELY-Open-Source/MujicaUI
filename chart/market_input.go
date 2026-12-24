package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// mktDrag is one primary-button press on a price plot.
type mktDrag struct {
	on   bool
	grab int // alert index dragged, -1 none
	x    float32
	rest float32 // pan drag left over, under a candle
}

// input wires pan, zoom, alerts, drawings and keyboard following, once as the plot is made.
func (m *mktCore) input(plot ui.Element) {
	n := func() int { return len(m.candles) }
	plot.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 {
			return false
		}
		f := 0.9
		if ev.DY > 0 {
			f = 1 / 0.9
		}
		m.move(func(v *MarketView) { marketZoom(v, n(), m.room(), f) })
		return true
	})
	pan := func(sign int) func() {
		return func() {
			m.move(func(v *MarketView) { marketPan(v, n(), m.room(), sign*max(1, (m.to-m.from)/10)) })
		}
	}
	zoom := func(f float64) func() {
		return func() { m.move(func(v *MarketView) { marketZoom(v, n(), m.room(), f) }) }
	}
	plot.OnShortcut(ui.Shift, ui.KeyLeft, pan(-1)).OnShortcut(ui.Shift, ui.KeyRight, pan(1)).
		OnShortcut(0, ui.KeyEqual, zoom(0.8)).OnShortcut(0, ui.KeyMinus, zoom(1.25))
	plot.OnKey(func(ev ui.KeyEvent) bool {
		// The chart activates on these keys too: only a key places a drawing there, a click places its own.
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			m.st.keyed = true
		}
		if d := m.opts.Drawings; d != nil && d.key(m, ev) {
			plot.Repaint()
			return true
		}
		return m.alertsKeyboard(plot, ev)
	})
	// Keep the keyboard mark visible.
	ui.Watch(m.ch.focus.Get, func(f, _ int) {
		switch {
		case f < 0:
		case f < m.from:
			m.move(func(v *MarketView) { marketPan(v, n(), m.room(), f-m.from) })
		case f >= m.to:
			m.move(func(v *MarketView) { marketPan(v, n(), m.room(), f-m.to+1) })
		}
	})
	drag := mktDrag{grab: -1}
	plot.OnPointer(func(ev ui.PointerEvent) { m.pointer(plot, &drag, ev) })
}

// pointer hands a press to the drawings, then to an alert, else pans.
func (m *mktCore) pointer(plot ui.Element, drag *mktDrag, ev ui.PointerEvent) {
	if ev.Kind == ui.PointerPress {
		m.st.keyed = false // a key that activated no mark
	}
	size := plot.Size().Peek()
	g := m.geom(ui.Rect{W: size.Width, H: size.Height})
	used := false
	if d := m.opts.Drawings; d != nil {
		used = d.pointer(m, g, ev)
		if used {
			plot.Repaint()
		}
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			*drag = mktDrag{on: true, grab: -1, x: ev.X}
			if !used {
				drag.grab = m.alertAt(g, ev.X, ev.Y)
			}
		}
	case ui.PointerMove:
		if !drag.on || used {
			return
		}
		dx := ev.X - drag.x
		drag.x = ev.X
		switch {
		case drag.grab >= 0:
			m.alertDrag(g, drag.grab, ev.Y)
		case g.band.Step() > 0:
			drag.rest += dx
			if steps := int(drag.rest / g.band.Step()); steps != 0 {
				drag.rest -= float32(steps) * g.band.Step()
				m.move(func(v *MarketView) { marketPan(v, len(m.candles), m.room(), -steps) })
			}
		}
	case ui.PointerRelease, ui.PointerCancel:
		*drag = mktDrag{grab: -1}
	}
}

// move edits the caller's view and reports a change.
func (m *mktCore) move(edit func(v *MarketView)) {
	before := m.view.Peek()
	v := before
	edit(&v)
	if v == before {
		return
	}
	m.view.Set(v)
	slog.Debug("mujica: candlestick_chart view", "count", v.Count, "end", v.End)
	m.ch.root.SetChanged()
}

// activate places a drawing at the mark a key activated.
func (m *mktCore) activate(i int) {
	keyed := m.st.keyed
	m.st.keyed = false
	if d := m.opts.Drawings; keyed && d != nil && i >= 0 && !d.Locked && d.Tool != ToolSelect {
		d.place(m, DrawingPoint{m.candles[i].Time, m.candles[i].Close})
	}
}

// alertsKeyboard selects alerts with PageUp and PageDown and moves one with Alt and an arrow.
func (m *mktCore) alertsKeyboard(plot ui.Element, ev ui.KeyEvent) bool {
	if m.opts.Alerts == nil || len(m.opts.Alerts.Peek()) == 0 || m.base != 0 {
		return false
	}
	a := m.opts.Alerts.Peek()
	m.st.alertFocus = min(m.st.alertFocus, len(a)-1)
	selected, delta := false, 0
	drawn := m.opts.Drawings != nil && m.opts.Drawings.Selected() >= 0
	switch {
	case ev.Mods == 0 && ev.Key == ui.KeyPageDown:
		m.st.alertFocus = (m.st.alertFocus + 1) % len(a)
		selected = true
	case ev.Mods == 0 && ev.Key == ui.KeyPageUp:
		m.st.alertFocus = (max(m.st.alertFocus, 0) - 1 + len(a)) % len(a)
		selected = true
	case ev.Mods == ui.Alt && ev.Key == ui.KeyUp && !drawn:
		delta = 1
	case ev.Mods == ui.Alt && ev.Key == ui.KeyDown && !drawn:
		delta = -1
	default:
		return false
	}
	if d := m.opts.Drawings; selected && d != nil {
		d.sel, d.pending, d.Tool = 0, nil, ToolSelect
	}
	if i := m.st.alertFocus; i >= 0 {
		spec := input.NumberInputResolve(input.NumberInputOptions{Step: math.Pow10(-m.dec), Precision: m.dec})
		price := a[i].Price
		if delta != 0 {
			price = spec.StepBy(price, delta)
			m.alertSet(i, price)
		}
		ui.Current().Announce(fmt.Sprintf(core.Msg("price_alert_line.tag"), core.PriceUngrouped(price, m.dec)))
		plot.Repaint()
	}
	return true
}

// alertSet stores a moved threshold and reports a change.
func (m *mktCore) alertSet(i int, price float64) {
	a := slices.Clone(m.opts.Alerts.Peek())
	if a[i].Price == price {
		return
	}
	a[i].Price = price
	m.opts.Alerts.Set(a)
	slog.Debug("mujica: price_alert_line moved", "id", a[i].ID)
	m.ch.root.SetChanged()
}
