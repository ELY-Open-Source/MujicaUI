package finance

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func TestPerformanceChartBenchmarkDrawdownAndKeys(t *testing.T) {
	values := []float64{100, 110, 88, 120}
	times := mktTimes(4)
	point := -1
	tt := chatTester(t, 760, 420, func() {
		PerformanceChart(values, PerformanceChartOptions{Frame: chart.ChartFrame{Label: "Performance", OnPoint: func(i int) { point = i }},
			Times: func() []time.Time { return times }, Benchmark: func() []float64 { return []float64{100, 105, 108, 112} }})
	})
	if dd := MaxDrawdown(values); dd.Peak != 1 || dd.Trough != 2 || math.Abs(dd.Percent+20) > 1e-9 {
		t.Fatalf("drawdown %+v", dd)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 3 || !tt.HasText("2026-01-04 · Portfolio +20.00% · Benchmark +12.00%") {
		t.Fatalf("point %d text %q", point, tt.Texts())
	}
	_ = tt.Click("Benchmark")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("2026-01-04 · Portfolio +20.00%") {
		t.Fatalf("legend %q", tt.Texts())
	}
	marketsPanic(t, func() {
		PerformanceChart([]float64{-1}, PerformanceChartOptions{Frame: chart.ChartFrame{Label: "x"}, Times: func() []time.Time { return mktTimes(1) }})
	})
}

func TestPerformanceChartSnapshot(t *testing.T) {
	snapshot(t, "performance_chart", 720, 380, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			PerformanceChart(mktSeries(120, 0), PerformanceChartOptions{Frame: chart.ChartFrame{Label: "Performance"},
				Times: func() []time.Time { return mktTimes(120) }, Benchmark: func() []float64 { return mktSeries(120, 1) }})
		})
	})
}

func TestPerformanceChartRequiresTimes(t *testing.T) {
	marketsPanic(t, func() {
		PerformanceChart([]float64{100, 110}, PerformanceChartOptions{Frame: chart.ChartFrame{Label: "x"}})
	})
}

func TestPerformanceChartDateVersion(t *testing.T) {
	values := []float64{100, 105, 110}
	times := mktTimes(3)
	version := ui.NewSignal(0)
	tt := chatTester(t, 760, 420, func() {
		PerformanceChart(values, PerformanceChartOptions{Frame: chart.ChartFrame{Label: "Performance"},
			Times: func() []time.Time { return times }, Version: version.Get})
	})
	times[2] = times[0].AddDate(0, 0, 9)
	values[2] = 120
	version.Set(1)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("2026-01-10 · Portfolio +20.00%") {
		t.Fatalf("axis time %q", tt.Texts())
	}
}

func TestPerformanceChartLoadingAndRetry(t *testing.T) {
	for _, status := range []data.DataStatus{data.DataLoading, data.DataFailed} {
		retried := false
		frame := chart.ChartFrame{Label: "Chart", Height: 180, Status: func() data.DataStatus { return status },
			Error: func() string { return "Caller failed" }, OnRetry: func() { retried = true }}
		tt := chatTester(t, 960, 420, func() {
			PerformanceChart([]float64{100, 110}, PerformanceChartOptions{Frame: frame, Times: func() []time.Time { return mktTimes(2) }})
		})
		if status == data.DataFailed {
			_ = tt.Click("Retry")
			if !retried {
				t.Fatal("retry missing")
			}
		} else if !strings.Contains(strings.Join(tt.Texts(), "|"), "Loading") {
			t.Fatalf("loading %q", tt.Texts())
		}
	}
}
