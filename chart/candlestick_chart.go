package chart

import (
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartType selects the price chart shape.
type ChartType int

const (
	ChartCandles ChartType = iota
	ChartOHLC
	ChartLine
	ChartArea
	ChartHeikinAshi
)

// CandlestickOptions configure a CandlestickChart and its layers.
type CandlestickOptions struct {
	Frame ChartFrame
	Type  ChartType
	// Decimals of prices; zero means 2.
	Decimals int
	// Overlays draw indicators over the prices.
	Overlays func() []IndicatorOverlay
	// Compare switches the chart to normalized percent prices.
	Compare *ui.Signal[[]CompareSymbol]
	// Alerts provides draggable lines and price-crossing callbacks.
	Alerts  *ui.Signal[[]PriceAlertLine]
	OnAlert func(a PriceAlertLine, last Candle)
	// Drawings, when set, takes clicks for the current tool.
	Drawings *DrawingTools
	// Sync links the window and crosshair under SyncID.
	Sync   *ChartSync
	SyncID string
}

// mktState is a price chart's own state between bindings and handlers.
type mktState struct {
	drawn      int // candles painted last
	lastClose  float64
	alertSeen  bool
	keyed      bool // Enter or Space is activating a mark
	alertFocus int
	plot       ui.Rect
	ys         internal.Linear // the price scale as last painted
}

// mktWords is the chart's copy, read in the component's body.
type mktWords struct {
	ohlc, volume, daily, selected, note string
	up, down                            s.Color
}

// mktCore is one price chart.
type mktCore struct {
	k        theme.Tokens
	ch       *chart
	candles  []Candle
	view     *ui.Signal[MarketView]
	kind     ChartType
	from, to int
	lo, hi   float64
	base     float64 // percent mode divides by this close; 0 is prices
	dec      int
	opts     CandlestickOptions
	st       *mktState
	overlays []mktLine
	words    mktWords
	area     ui.Element // the plot, once made
}

func newMktCore(ch *chart, view *ui.Signal[MarketView]) *mktCore {
	return &mktCore{k: core.Tokens(), ch: ch, view: view, st: &mktState{alertFocus: -1}, words: mktWords{
		core.Msg("candlestick_chart.ohlc"), core.Msg("candlestick_chart.volume"), core.Msg("candlestick_chart.daily_time"),
		core.Msg("drawing_tools.selected"), core.Msg("drawing_tools.note"), core.TrendColor(1), core.TrendColor(-1)}}
}

// local is the plot's box in its own coordinates.
func (m *mktCore) local() ui.Rect {
	size := m.area.Size().Peek()
	return ui.Rect{W: size.Width, H: size.Height}
}

// mktLine is one drawn indicator or compare line.
type mktLine struct {
	name   string
	values []float64
	color  s.Color
	shape  int
}

// CandlestickChart paints visible candles with hollow rises and filled falls.
func CandlestickChart[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], opts CandlestickOptions) ui.Element {
	if view == nil {
		panic("mujica: CandlestickChart needs a view")
	}
	if opts.Type < ChartCandles || opts.Type > ChartHeikinAshi {
		panic(fmt.Sprintf("mujica: unknown ChartType %d", opts.Type))
	}
	kind := opts.Type
	_, root := candlestickChart(core.List[Candle](candles), view, func() ChartType { return kind }, opts)
	return root
}

func candlestickChart(list func() []Candle, view *ui.Signal[MarketView], kind func() ChartType, opts CandlestickOptions) (*mktCore, ui.Element) {
	if opts.Sync != nil && opts.SyncID == "" {
		panic("mujica: CandlestickChart Sync needs a SyncID")
	}
	ch := NewChart(opts.Frame)
	m := newMktCore(ch, view)
	m.opts, m.dec = opts, core.PriceDecimals("CandlestickChart", opts.Decimals)
	shown := func() []Candle {
		candles, t := list(), kind()
		return ChartMemo(ch, "candles", [2]any{ChartID(candles), t}, func() []Candle {
			marketCheckCandles(candles)
			if t == ChartHeikinAshi {
				return HeikinAshi(candles)
			}
			return candles
		})
	}
	var off func() bool
	var rev, drawn *ui.Signal[int]
	point := -1
	store := func() {
		if off == nil || off() {
			return
		}
		v := view.Peek()
		candles := ui.Untrack(shown)
		opts.Sync.store(opts.SyncID, candles, &v, min(point, len(candles)-1))
	}
	if opts.Sync != nil {
		rev = opts.Sync.changes()
		on := ch.frame.OnPoint
		ch.frame.OnPoint = func(i int) {
			point = i
			store()
			if on != nil {
				on(i)
			}
		}
	}
	if d := opts.Drawings; d != nil {
		drawn = d.changes()
	}
	root := ch.Build(func() ChartSpec {
		if rev != nil {
			rev.Get()
		}
		if drawn != nil {
			drawn.Get()
		}
		m.refresh(shown(), list(), kind())
		return m.spec()
	})
	off = core.Disabled(root)
	if opts.Sync != nil {
		ui.Watch(func() string { return fmt.Sprint(rev.Get(), ChartID(shown())) }, func(string, string) {
			if off() {
				return
			}
			v := view.Peek()
			opts.Sync.load(opts.SyncID, ui.Untrack(shown), &v)
			view.Set(v)
		})
		ui.Watch(view.Get, func(MarketView, MarketView) { store() })
	}
	if opts.Alerts != nil {
		ui.Watch(func() string {
			candles := list()
			alerts := opts.Alerts.Get()
			if len(candles) == 0 {
				return fmt.Sprint(alerts)
			}
			return fmt.Sprint(len(candles), candles[len(candles)-1].Close, alerts)
		}, func(string, string) {
			m.candles = ui.Untrack(shown)
			m.alertsCheck(off())
		})
	}
	return m, root
}

// refresh reads what the chart follows.
func (m *mktCore) refresh(shown, raw []Candle, kind ChartType) {
	m.candles, m.kind, m.base = shown, kind, 0
	m.window()
	// The series palette mixes channels, which only resolved colors have.
	m.k = core.Resolved()
	m.overlays = mktOverlayLines(m.ch, m, raw)
	m.compareLines()
	m.k = core.Tokens()
	m.yDomain()
}

// OHLCChart is CandlestickChart drawn as open-high-low-close bars.
func OHLCChart[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], opts CandlestickOptions) ui.Element {
	opts.Type = ChartOHLC
	return CandlestickChart(candles, view, opts)
}

// HeikinAshiChart switches between smoothed candles and raw OHLC.
func HeikinAshiChart[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], raw *ui.Signal[bool], opts CandlestickOptions) ui.Element {
	if raw == nil {
		panic("mujica: HeikinAshiChart needs raw")
	}
	if view == nil {
		panic("mujica: CandlestickChart needs a view")
	}
	col := ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0))
	items := []input.ToggleItem[bool]{{Value: false, Label: core.Msg("heikin_ashi_chart.smoothed")}, {Value: true, Label: core.Msg("heikin_ashi_chart.raw")}}
	name := core.Msg("heikin_ashi_chart.switch")
	return col.Children(func() {
		ui.Row().Children(func() {
			v := ui.NewSignalFunc([]bool{raw.Peek()}, slices.Equal[[]bool])
			ui.Watch(raw.Get, func(on, _ bool) { v.Set([]bool{on}) })
			group := input.ToggleGroup(v, items, input.ToggleGroupOptions{Label: name})
			group.OnChange(func() {
				if on := v.Peek()[0]; on != raw.Peek() {
					raw.Set(on)
					slog.Debug("mujica: heikin_ashi switch", "raw", on)
					col.SetChanged()
				}
			})
		})
		_, root := candlestickChart(core.List[Candle](candles), view, func() ChartType {
			if raw.Get() {
				return ChartCandles
			}
			return ChartHeikinAshi
		}, opts)
		root.OnChange(func() { col.SetChanged() })
	})
}

// window resolves visible candles using the last measured width.
func (m *mktCore) window() {
	m.from, m.to = marketWindow(m.view.Get(), len(m.candles), m.room())
}

// room is how many candles fit, three DIPs each.
func (m *mktCore) room() int {
	w := m.ch.root.Size().Get().Width - 64
	if w <= 0 {
		return 200
	}
	return max(10, int(w/3))
}

// yDomain caches visible prices, indicators, and alerts.
func (m *mktCore) yDomain() {
	if m.to <= m.from {
		return
	}
	var alerts []PriceAlertLine
	if m.opts.Alerts != nil {
		alerts = m.opts.Alerts.Get()
	}
	ids := fmt.Sprintf("%s|%d|%d|%v|%d|%v", ChartID(m.candles), m.from, m.to, m.base, len(m.overlays), alerts)
	for _, l := range m.overlays {
		ids += ChartID(l.values)
	}
	d := ChartMemo(m.ch, "ydomain", ids, func() [2]float64 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for i := m.from; i < m.to; i++ {
			lo, hi = min(lo, m.val(m.candles[i].Low)), max(hi, m.val(m.candles[i].High))
			for _, l := range m.overlays {
				if v := l.values[i]; !math.IsNaN(v) {
					lo, hi = min(lo, v), max(hi, v)
				}
			}
		}
		if m.base == 0 {
			for _, a := range alerts {
				lo, hi = min(lo, a.Price), max(hi, a.Price)
			}
		}
		return [2]float64{lo, hi}
	})
	m.lo, m.hi = d[0], d[1]
}

// val converts price to the current axis unit.
func (m *mktCore) val(p float64) float64 {
	if m.base == 0 {
		return p
	}
	return (p/m.base - 1) * 100
}

// mktGeom places candles and prices in a plot.
type mktGeom struct {
	plot  ui.Rect
	band  internal.Band
	ys    internal.Linear
	ticks []float64
	step  float64
}

func (m *mktCore) geom(r ui.Rect) mktGeom {
	plot := ChartInset(r, 60, 26)
	lo, hi, step := internal.Nice(m.lo, m.hi, 4)
	return mktGeom{
		plot:  plot,
		band:  internal.Band{N: m.to - m.from, R0: plot.X, R1: plot.X + plot.W, Pad: 0.3},
		ys:    internal.Linear{D0: lo, D1: hi, R0: float64(plot.Y + plot.H), R1: float64(plot.Y)},
		ticks: internal.Ticks(lo, hi, step),
		step:  step,
	}
}

func (g mktGeom) x(m *mktCore, i int) float32 { return g.band.Center(i - m.from) }

// index is the candle under x, clamped to the window.
func (g mktGeom) index(m *mktCore, x float32) int {
	i := m.from + int((x-g.band.R0)/g.band.Step())
	return max(m.from, min(m.to-1, i))
}

func (m *mktCore) spec() ChartSpec {
	n := len(m.candles)
	var keys []ChartLegendItem
	for _, l := range m.overlays {
		keys = append(keys, ChartLegendItem{Name: l.name, Color: l.color, Shape: l.shape})
	}
	if n == 0 && m.opts.Compare != nil {
		pal := internal.Palette(core.Resolved())
		for i, s := range m.opts.Compare.Get() {
			keys = append(keys, ChartLegendItem{Name: s.Name, Color: pal[(i+1)%len(pal)], Shape: i + 1})
		}
	}
	spec := ChartSpec{Marks: n, Legend: keys, Input: func(plot ui.Element) {
		m.area = plot
		m.input(plot)
	}}
	if m.to <= m.from {
		spec.Marks = 0
	}
	spec.Pick = func(r ui.Rect, x, y float32) int {
		g := m.geom(r)
		if m.opts.Drawings != nil {
			m.opts.Drawings.hover(m, g, x, y)
		}
		if !g.plot.Contains(ui.Point{X: x, Y: y}) {
			return -1
		}
		return g.index(m, x)
	}
	spec.Move = func(i int, key ui.Key) int {
		if key == ui.KeyLeft || key == ui.KeyUp {
			return max(i-1, 0)
		}
		return min(i+1, n-1)
	}
	spec.Activate = m.activate
	spec.Readout = m.readout
	spec.Draw = func(p *ui.Painter, r ui.Rect, active int) { m.paint(p, r, active) }
	return spec
}

// readout describes time, OHLC, volume, direction, and indicators.
func (m *mktCore) readout(i int) string {
	c := m.candles[i]
	f := func(v float64) string { return core.PriceUngrouped(v, m.dec) }
	prev := c.Open
	if i > 0 {
		prev = m.candles[i-1].Close
	}
	sign := core.TrendSign(c.Close - prev)
	pct := 0.0
	if prev != 0 {
		pct = (c.Close/prev - 1) * 100
	}
	parts := []string{
		c.Time.Format("2006-01-02 15:04"),
		fmt.Sprintf(m.words.ohlc, f(c.Open), f(c.High), f(c.Low), f(c.Close)),
		fmt.Sprintf("%+.2f%% %s", pct, core.TrendWord(sign)),
		m.words.volume + " " + data.StatisticFormat(c.Volume, 0),
	}
	for _, l := range m.overlays {
		parts = append(parts, l.name+" "+ChartValue(l.values[i], f))
	}
	return strings.Join(parts, " · ")
}
