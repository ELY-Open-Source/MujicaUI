package devtools

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

// UptimeDay holds availability; NaN marks missing data.
type UptimeDay struct {
	Date   core.Date
	Uptime float64
	// Note says what happened, as "12 min outage".
	Note string
}

// UptimeBarOptions configure an UptimeBar; Frame.Height 0 means 36.
type UptimeBarOptions struct {
	Frame chart.ChartFrame
	// Degraded and Down default to 0.999 and 0.95.
	Degraded, Down float64
}

type uptimeData struct {
	days  []UptimeDay
	cache uptimeCache
}

// UptimeBar shows daily availability with pointer and keyboard readouts.
func UptimeBar[V ui.ListValue[UptimeDay]](days V, opts UptimeBarOptions) ui.Element {
	deg, down := opts.Degraded, opts.Down
	if deg == 0 {
		deg = 0.999
	}
	if down == 0 {
		down = 0.95
	}
	if !(down < deg && deg <= 1 && down > 0) {
		panic("mujica: UptimeBar needs 0 < Down < Degraded <= 1")
	}
	read := core.List[UptimeDay](days)
	if read == nil {
		panic(fmt.Sprintf("mujica: UptimeBar %q requires non-nil days", opts.Frame.Label))
	}
	if opts.Frame.Height == 0 {
		opts.Frame.Height = 36
	}
	all := ui.NewMemoFunc(func() *uptimeData {
		list := read()
		for i, d := range list {
			if !math.IsNaN(d.Uptime) && (d.Uptime < 0 || d.Uptime > 1) {
				panic(fmt.Sprintf("mujica: UptimeBar day %d outside 0..1", i))
			}
		}
		return &uptimeData{days: list, cache: uptimeCache{width: -1}}
	}, nil)
	ui.Effect(func() { all.Get() })
	level := func(v float64) int { // 0 ok, 1 degraded, 2 down, 3 no data
		switch {
		case math.IsNaN(v):
			return 3
		case v < down:
			return 2
		case v < deg:
			return 1
		}
		return 0
	}
	k := core.Tokens()
	words := [...]string{core.Msg("uptime_bar.ok"), core.Msg("uptime_bar.degraded"), core.Msg("uptime_bar.down"), core.Msg("uptime_bar.nodata")}
	return chart.Chart(opts.Frame, func() chart.ChartSpec {
		data := all.Get()
		n := len(data.days)
		pal := internal.Palette(core.Resolved())
		band := func(r ui.Rect) internal.Band { return internal.Band{N: n, R0: r.X, R1: r.X + r.W, Pad: 0.25} }
		return chart.ChartSpec{
			Marks: n,
			Draw: func(p *ui.Painter, r ui.Rect, active int) {
				b := band(r)
				data.cache.prepare(data.days, max(1, int(math.Ceil(float64(r.W*p.Scale())))))
				for _, slot := range data.cache.slots {
					d := data.days[slot.index]
					x, w := uptimeSnap(p, b.Start(slot.first)), max(b.Start(slot.last)+b.Width()-b.Start(slot.first), 1)
					lv := level(d.Uptime)
					col := [...]s.Color{pal[2], pal[3], k.Danger, k.TextMuted}[lv]
					// Shorter bars distinguish degraded days and outages.
					h := r.H * [...]float32{1, 0.75, 0.5, 1}[lv]
					bar := ui.Rect{X: x, Y: r.Y + r.H - h, W: w, H: h}
					if lv == 3 {
						p.Border(bar, col, 1, 1)
					} else {
						p.Fill(bar, col, 1)
					}
					if active >= slot.first && active <= slot.last {
						p.Border(ui.Rect{X: x - 2, Y: r.Y - 2, W: w + 4, H: r.H + 4}, k.Focus, 1.5, 2)
					}
				}
			},
			Pick: func(r ui.Rect, x, _ float32) int {
				b := band(r)
				return max(0, min(n-1, int((x-r.X)/b.Step())))
			},
			Readout: func(i int) string {
				d := data.days[i]
				text := fmt.Sprintf("%s · %s", d.Date.String(), words[level(d.Uptime)])
				if !math.IsNaN(d.Uptime) {
					text += fmt.Sprintf(" · %.2f%%", d.Uptime*100)
				}
				if d.Note != "" {
					text += " · " + d.Note
				}
				return text
			},
		}
	})
}

type uptimeSlot struct{ first, last, index int }
type uptimeCache struct {
	width int
	slots []uptimeSlot
}

func (c *uptimeCache) prepare(days []UptimeDay, width int) {
	if c.width == width {
		return
	}
	c.width, c.slots = width, c.slots[:0]
	n := len(days)
	for first := 0; first < n; {
		last := min(n-1, max(first, ((first*width/n+1)*n-1)/width))
		index := first
		for i := first + 1; i <= last; i++ {
			if math.IsNaN(days[index].Uptime) || !math.IsNaN(days[i].Uptime) && days[i].Uptime < days[index].Uptime {
				index = i
			}
		}
		c.slots = append(c.slots, uptimeSlot{first, last, index})
		first = last + 1
	}
}

// uptimeSnap rounds v to a quarter of a physical pixel.
func uptimeSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
