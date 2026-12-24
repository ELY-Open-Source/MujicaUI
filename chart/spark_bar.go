package chart

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// SparkBarOptions configure a SparkBar; Frame.Height 0 means 28 DIPs.
type SparkBarOptions struct {
	Frame ChartFrame
	// BarWidth defaults to 6 DIPs; width fits the window.
	BarWidth float32
	Format   func(v float64) string
}

// SparkBar draws followed values as signed inline bars and highlights the last.
func SparkBar[V ui.ListValue[float64]](values V, opts SparkBarOptions) ui.Element {
	if opts.BarWidth < 0 || math.IsNaN(float64(opts.BarWidth)) || math.IsInf(float64(opts.BarWidth), 0) {
		panic("mujica: SparkBar BarWidth must be ≥ 0")
	}
	bw := opts.BarWidth
	if bw == 0 {
		bw = 6
	}
	c, frame := ui.Current(), opts.Frame
	if frame.Empty == nil {
		empty := core.Msg("spark_bar.empty")
		frame.Empty = func() string { return empty }
	}
	list := core.List[float64](values)
	width := func() float32 {
		return min(max(28, float32(len(list()))*(bw+1)+6), max(28, c.Size().Get().Width-48))
	}
	kind := func() SparklineKind { return SparklineBar }
	return sparkline(list, SparklineOptions{Frame: frame, Kind: kind, Format: opts.Format}, width)
}
