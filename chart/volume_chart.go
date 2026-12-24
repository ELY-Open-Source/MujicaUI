package chart

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// VolumeChartOptions configure a VolumeChart.
type VolumeChartOptions struct {
	Frame ChartFrame
	// Sync links the crosshair to other charts under SyncID.
	Sync   *ChartSync
	SyncID string
}

// VolumeChart paints visible volume bars using the shared MarketView.
func VolumeChart[V ui.ListValue[Candle]](candles V, view *ui.Signal[MarketView], opts VolumeChartOptions) ui.Element {
	if view == nil {
		panic("mujica: VolumeChart needs a view")
	}
	_, root := volumeChart(core.List[Candle](candles), view, opts)
	return root
}

func volumeChart(list func() []Candle, view *ui.Signal[MarketView], opts VolumeChartOptions) (*mktCore, ui.Element) {
	if opts.Sync != nil && opts.SyncID == "" {
		panic("mujica: VolumeChart Sync needs a SyncID")
	}
	if opts.Frame.Height == 0 {
		opts.Frame.Height = 120
	}
	ch := NewChart(opts.Frame)
	m := newMktCore(ch, view)
	k := m.k
	size := core.FontSize(theme.CaptionSize)
	shown := func() []Candle {
		candles := list()
		ChartMemo(ch, "check", ChartID(candles), func() bool { marketCheckCandles(candles); return true })
		return candles
	}
	var off func() bool
	var rev *ui.Signal[int]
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
	var hi float64
	geom := func(r ui.Rect) (ui.Rect, internal.Band, internal.Linear, []float64, float64) {
		plot := ChartInset(r, 60, 4)
		lo, top, step := internal.Nice(0, max(hi, 1), 2)
		return plot, internal.Band{N: m.to - m.from, R0: plot.X, R1: plot.X + plot.W, Pad: 0.3},
			internal.Linear{D0: lo, D1: top, R0: float64(plot.Y + plot.H), R1: float64(plot.Y)}, internal.Ticks(lo, top, step), step
	}
	draw := func(p *ui.Painter, r ui.Rect, active int) {
		plot, band, ys, ticks, step := geom(r)
		internal.AxisY(p, plot, ys, ticks, func(v float64) string { return volumeShort(v, step) }, size, k)
		w := max(1, band.Width())
		at := active
		if at < 0 && opts.Sync != nil {
			at = opts.Sync.cursorIndex(opts.SyncID, m.candles)
		}
		for i := m.from; i < m.to; i++ {
			cd := m.candles[i]
			x := chartSnap(p, band.Center(i-m.from))
			y := ys.Map(cd.Volume)
			bar := ui.Rect{X: x - w/2, Y: y, W: w, H: plot.Y + plot.H - y}
			up := cd.Close >= cd.Open
			col := m.words.up
			if !up {
				col = m.words.down
			}
			if up && w >= 3 {
				p.Fill(bar, k.Surface, 0)
				p.Border(bar, col, 1, 0)
			} else {
				p.Fill(bar, col, 0)
			}
		}
		m.st.drawn = m.to - m.from
		if at >= m.from && at < m.to {
			x := chartSnap(p, band.Center(at-m.from))
			p.Line(x, plot.Y, x, plot.Y+plot.H, 1, k.TextMuted)
		}
	}
	// keys pans with Shift and an arrow and keeps the keyboard mark inside the window.
	keys := func(plot ui.Element) {
		pan := func(sign int) func() {
			return func() {
				m.move(func(v *MarketView) { marketPan(v, len(m.candles), m.room(), sign*max(1, (m.to-m.from)/10)) })
			}
		}
		plot.OnShortcut(ui.Shift, ui.KeyLeft, pan(-1)).OnShortcut(ui.Shift, ui.KeyRight, pan(1))
		ui.Watch(ch.focus.Get, func(f, _ int) {
			if f >= 0 && m.to > m.from && (f < m.from || f >= m.to) {
				ch.focus.Set(max(m.from, min(m.to-1, f)))
			}
		})
	}
	root := ch.Build(func() ChartSpec {
		if rev != nil {
			rev.Get()
		}
		m.candles = shown()
		m.window()
		hi = ChartMemo(ch, "vmax", [3]any{ChartID(m.candles), m.from, m.to}, func() float64 {
			v := 0.0
			for i := m.from; i < m.to; i++ {
				v = max(v, m.candles[i].Volume)
			}
			return v
		})
		spec := ChartSpec{Marks: len(m.candles), Draw: draw, Input: keys}
		if m.to <= m.from {
			spec.Marks = 0
		}
		spec.Pick = func(r ui.Rect, x, y float32) int {
			plot, band, _, _, _ := geom(r)
			if !plot.Contains(ui.Point{X: x, Y: y}) {
				return -1
			}
			return max(m.from, min(m.to-1, m.from+int((x-band.R0)/band.Step())))
		}
		spec.Readout = func(i int) string {
			cd := m.candles[i]
			return strings.Join([]string{cd.Time.Format("2006-01-02 15:04"), m.words.volume + " " + data.StatisticFormat(cd.Volume, 0),
				core.TrendWord(core.TrendSign(cd.Close - cd.Open))}, " · ")
		}
		return spec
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
	return m, root
}
