package chart

import (
	"fmt"
	"log/slog"
	"math"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// RealtimeBuffer keeps the latest samples of named series.
type RealtimeBuffer struct {
	names []string
	limit int
	times []time.Time
	vals  [][]float64
	// changes repaints the charts of the buffer after an Append.
	changes *ui.Signal[int]
}

// NewRealtimeBuffer keeps up to capacity samples of the named series.
func NewRealtimeBuffer(capacity int, names ...string) *RealtimeBuffer {
	if capacity < 2 || len(names) == 0 {
		panic("mujica: RealtimeBuffer needs a capacity of 2 or more and a series name")
	}
	return &RealtimeBuffer{names: names, limit: capacity, vals: make([][]float64, len(names)), changes: ui.NewSignal(0)}
}

// Append adds one sample per series at a non-decreasing t.
func (b *RealtimeBuffer) Append(t time.Time, values ...float64) {
	if len(values) != len(b.names) || len(b.times) > 0 && t.Before(b.times[len(b.times)-1]) {
		panic("mujica: RealtimeBuffer.Append needs one value per series and a time not before the last")
	}
	b.times = append(b.times, t)
	defer func() { b.changes.Set(b.changes.Peek() + 1) }()
	for i, v := range values {
		b.vals[i] = append(b.vals[i], v)
	}
	// Old samples are dropped in blocks, so appends stay cheap.
	if len(b.times) >= 2*b.limit {
		drop := len(b.times) - b.limit
		b.times = append([]time.Time(nil), b.times[drop:]...)
		for i := range b.vals {
			b.vals[i] = append([]float64(nil), b.vals[i][drop:]...)
		}
	}
}

// Len is how many samples the buffer keeps.
func (b *RealtimeBuffer) Len() int { return min(len(b.times), b.limit) }

// RealtimeChartOptions configure a RealtimeChart.
type RealtimeChartOptions struct {
	Frame ChartFrame
	// Window is the time shown up to the newest sample.
	Window time.Duration
	Format func(v float64) string
}

// RealtimeChartState holds whether the view is paused, and where.
type RealtimeChartState struct {
	Paused bool
	end    time.Time
}

// RealtimeChart shows a fixed window ending at the newest sample.
func RealtimeChart(state *ui.Signal[RealtimeChartState], buf *RealtimeBuffer, opts RealtimeChartOptions) ui.Element {
	if opts.Window <= 0 {
		panic("mujica: RealtimeChart needs a positive Window")
	}
	if state == nil {
		panic(fmt.Sprintf("mujica: RealtimeChart %q requires non-nil value signal", opts.Frame.Label))
	}
	if buf == nil {
		panic(fmt.Sprintf("mujica: RealtimeChart %q requires non-nil buf", opts.Frame.Label))
	}
	pause, resume := core.Msg("realtime_chart.pause"), core.Msg("realtime_chart.resume")
	newest := func() time.Time {
		if n := len(buf.times); n > 0 {
			return buf.times[n-1]
		}
		return time.Time{}
	}
	// A pause holds the newest time of its moment; an empty buffer holds the first to come.
	ui.Watch(func() bool {
		buf.changes.Get()
		return state.Get().Paused && state.Get().end.IsZero() && !newest().IsZero()
	}, func(hold, _ bool) {
		if hold {
			st := state.Peek()
			st.end = newest()
			state.Set(st)
		}
	})
	ui.Watch(func() bool { return state.Get().Paused }, func(paused, _ bool) {
		if st := state.Peek(); !paused && !st.end.IsZero() {
			st.end = time.Time{}
			state.Set(st)
		}
	})
	wrap := ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0))
	return wrap.Children(func() {
		label := func() string {
			if state.Get().Paused {
				return resume
			}
			return pause
		}
		b := input.Button(label, func() {
			st := state.Peek()
			st.Paused = !st.Paused
			state.Set(st)
			slog.Debug("mujica: realtime_chart pause", "paused", st.Paused)
			wrap.SetChanged()
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		b.Style(s.AlignSelf(s.Start))
		ch := NewChart(opts.Frame)
		chartLines(ch, func() chartLineData {
			buf.changes.Get()
			st := state.Get()
			end := st.end
			if !st.Paused || end.IsZero() {
				end = newest()
			}
			return realtimeData(ch, buf, end, opts)
		})
	})
}

// realtimeData is the window of samples ending at end.
func realtimeData(ch *chart, buf *RealtimeBuffer, end time.Time, opts RealtimeChartOptions) chartLineData {
	times := buf.times[max(0, len(buf.times)-buf.limit):]
	from := end.Add(-opts.Window)
	i0 := sort.Search(len(times), func(i int) bool { return !times[i].Before(from) })
	i1 := sort.Search(len(times), func(i int) bool { return times[i].After(end) })
	off := len(buf.times) - len(times)
	series := make([]ChartSeries, len(buf.names))
	tops := make([][]float64, len(buf.names))
	for i, name := range buf.names {
		series[i] = ChartSeries{Name: name, Values: buf.vals[i][off+i0 : off+i1]}
		tops[i] = series[i].Values
	}
	n := i1 - i0
	var ax ChartX
	if n > 0 {
		ax = ChartMemo(ch, "x", [2]any{ChartID(times[i0:i1]), end}, func() ChartX {
			a := NewChartX(n, nil, times[i0:i1])
			a.d0, a.d1 = float64(from.UnixNano())/1e9, float64(end.UnixNano())/1e9
			if a.d1 == a.d0 {
				a.d0 -= 1
			}
			return a
		})
	}
	lo, hi, ok := ChartYRange(ch, series, false, nil)
	if !ok || math.IsNaN(lo) {
		n = 0
	}
	return chartLineData{series: series, tops: tops, ax: ax, lo: lo, hi: hi, n: n, format: opts.Format}
}
