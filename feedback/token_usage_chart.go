package feedback

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

// TokenUsage is the tokens one session or step used.
type TokenUsage struct {
	Label         string
	Input, Output int
}

// TokenUsageChartOptions configure a TokenUsageChart.
type TokenUsageChartOptions struct {
	// Frame names, sizes and states the chart.
	Frame chart.ChartFrame
	// Line draws lines instead of stacked bars.
	Line bool
	// Version follows and changes when usage is edited in place.
	Version func() int
}

type tokenUsageData struct {
	labels []string
	series []chart.ChartSeries
}

// TokenUsageChart shows input and output tokens per step.
func TokenUsageChart[V ui.ListValue[TokenUsage]](usage V, opts TokenUsageChartOptions) ui.Element {
	if core.IsNil(usage) {
		panic("mujica: TokenUsageChart requires non-nil usage")
	}
	if opts.Frame.Label == "" {
		opts.Frame.Label = core.Msg("token_usage_chart.label")
	}
	read, version := core.List[TokenUsage](usage), option(opts.Version)
	input, output := core.Msg("token_usage_chart.input"), core.Msg("token_usage_chart.output")
	data := ui.NewMemoFunc(func() *tokenUsageData {
		version()
		all := read()
		step := max(1, (len(all)+255)/256)
		n := (len(all) + step - 1) / step
		in, out := make([]float64, n), make([]float64, n)
		labels := make([]string, n)
		for i, u := range all {
			if u.Input < 0 || u.Output < 0 {
				panic("mujica: TokenUsage counts must not be negative")
			}
			at := i / step
			in[at] += float64(u.Input)
			out[at] += float64(u.Output)
			if i%step == 0 {
				labels[at] = u.Label
			}
			if step > 1 && (i%step == step-1 || i == len(all)-1) {
				labels[at] += " … " + u.Label
			}
		}
		return &tokenUsageData{labels, []chart.ChartSeries{{Name: input, Values: in}, {Name: output, Values: out}}}
	}, nil)
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }
	series := func() []chart.ChartSeries { return data.Get().series }
	holder := ui.Column().Style(s.Align(s.Stretch))
	return holder.Children(func() {
		var plot ui.Element
		if opts.Line {
			plot = chart.LineChart(series, chart.LineChartOptions{Frame: opts.Frame, Format: format})
		} else {
			plot = chart.BarChart(func() []string { return data.Get().labels }, series, chart.BarChartOptions{Frame: opts.Frame, Stacked: true, Format: format})
		}
		plot.OnChange(func() { holder.SetChanged() })
	})
}
