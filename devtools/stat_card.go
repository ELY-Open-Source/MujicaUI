package devtools

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StatCardOptions configure a StatCard. Label is required.
type StatCardOptions struct {
	Label string
	// Change follows and is relative; 0.12 means +12%, shown with HasChange.
	Change    func() float64
	HasChange func() bool
	// LowerIsBetter colors a fall as good, as for latency.
	LowerIsBetter bool
	// Trend follows and draws a sparkline; nil hides it.
	Trend  func() []float64
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

type statDelta struct {
	change float64
	has    bool
}

// StatCard shows values, changes, trends, loading and errors.
func StatCard[V ui.StringValue](value V, opts StatCardOptions) ui.Element {
	if opts.Label == "" {
		panic("mujica: StatCard needs a Label")
	}
	if core.IsNil(value) {
		panic(fmt.Sprintf("mujica: StatCard %q requires non-nil value", opts.Label))
	}
	read := core.Str(value)
	delta := ui.NewMemo(func() statDelta {
		var d statDelta
		if opts.Change != nil {
			d.change = opts.Change()
		}
		if math.IsNaN(d.change) || math.IsInf(d.change, 0) {
			panic("mujica: StatCard Change must be finite")
		}
		d.has = opts.HasChange != nil && opts.HasChange()
		return d
	})
	status := ui.NewMemo(func() data.DataStatus {
		st := data.DataReady
		if opts.Status != nil {
			st = opts.Status()
		}
		if st != data.DataReady && st != data.DataLoading && st != data.DataFailed {
			panic(fmt.Sprintf("mujica: StatCard Status %d is not ready, loading or failed", int(st)))
		}
		return st
	})
	ui.Effect(func() {
		delta.Get()
		status.Get()
	})
	k := core.Tokens()
	u := core.Density().Unit()
	card := agent.AgentCard().Style(s.MinHeight(core.FontSize(116)), s.MinWidth(180)).Label(opts.Label)
	return card.Children(func() {
		agent.AgentCaption(opts.Label)
		ui.DynamicOn(status.Get, func(st data.DataStatus) {
			switch st {
			case data.DataLoading:
				ui.Column().Style(s.Grow(1), s.Justify(s.Center)).Children(func() {
					core.Spinner(core.SpinnerOptions{Label: func() string { return core.Msg("list.loading") }, ShowLabel: true})
				})
			case data.DataFailed:
				ui.Column().Style(s.Grow(1), s.Justify(s.Center), s.Gap(u)).Children(func() {
					ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center), s.TextColor(k.Danger)).Children(func() {
						ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16))
						ui.Text(func() string {
							text := ""
							if opts.Error != nil {
								text = opts.Error()
							}
							return data.DataError(text)
						}).Role(ui.RoleStatus).Style(s.FontSize(core.FontSize(theme.CaptionSize + 1)))
					})
					ui.Row().Children(func() {
						agent.AgentToggle(core.Msg("list.retry"), "refresh-cw", func() {
							slog.Debug("mujica: stat_card retry", "label", opts.Label)
							if opts.OnRetry != nil {
								opts.OnRetry()
							}
						})
					})
				})
			default:
				ui.Text(read).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.FontWeight(600), s.FontFeatures("tnum"), s.SingleLine(true))
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
					ui.DynamicOn(delta.Get, func(d statDelta) {
						if d.has {
							statChange(d.change, opts.LowerIsBetter)
						}
					})
					ui.Box().Style(s.Grow(1))
					if opts.Trend != nil {
						ui.Show(func() bool { return len(opts.Trend()) > 0 }, func() {
							chart.Sparkline(opts.Trend, chart.SparklineOptions{Frame: chart.ChartFrame{Label: opts.Label}, Width: 88})
						})
					}
				})
			}
		})
	})
}

// statChange shows a signed percentage and direction arrow.
func statChange(change float64, lowerIsBetter bool) {
	k := core.Tokens()
	icon, tone, sign := "minus", k.TextMuted, ""
	bad := false
	switch {
	case change > 0:
		icon, tone, sign, bad = "arrow-up", k.Success, "+", lowerIsBetter
	case change < 0:
		icon, tone, bad = "arrow-down", k.Danger, !lowerIsBetter
	}
	if lowerIsBetter && change != 0 {
		if bad {
			tone = k.Danger
		} else {
			tone = k.Success
		}
	}
	text := fmt.Sprintf("%s%.1f%%", sign, change*100)
	ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center)).Label(fmt.Sprintf(core.Msg("stat_card.change"), text)).Children(func() {
		ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(tone))
		ui.Text(text).Style(s.TextColor(tone), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.FontFeatures("tnum"))
	})
}
