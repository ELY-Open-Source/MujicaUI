package finance

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RiskLevel is one step of a RiskMeter's scale.
type RiskLevel struct {
	Label       string
	Description string
}

// RiskMeterOptions configure a RiskMeter.
type RiskMeterOptions struct {
	// Levels rise in risk; nil uses five built-in levels.
	Levels []RiskLevel
	// Label names the meter; empty uses the built-in "Risk level".
	Label string
}

// RiskMeter shows level, from 1, on a named graded scale.
func RiskMeter(level func() int, opts RiskMeterOptions) ui.Element {
	if level == nil {
		panic("mujica: RiskMeter requires non-nil level")
	}
	levels := opts.Levels
	if levels == nil {
		for i := range 5 {
			levels = append(levels, RiskLevel{Label: core.Msg(fmt.Sprintf("risk_meter.level%d", i+1))})
		}
	}
	at := ui.NewMemo(func() int {
		n := level()
		if len(levels) < 2 || n < 1 || n > len(levels) {
			panic(fmt.Sprintf("mujica: RiskMeter level %d outside 1..%d", n, len(levels)))
		}
		return n
	})
	at.Peek()
	k, u := core.Tokens(), core.Density().Unit()
	label := opts.Label
	if label == "" {
		label = core.Msg("risk_meter.label")
	}
	spokenForm := core.Msg("risk_meter.value")
	cur := func() RiskLevel { return levels[at.Get()-1] }
	root := ui.Column().Style(s.Gap(u*2), s.MinWidth(200)).Role(ui.RoleMeter).Label(label).Description(func() string {
		return fmt.Sprintf(spokenForm, at.Get(), len(levels), cur().Label) + " " + cur().Description
	})
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return cur().Label }).Style(s.TextColor(func() s.Color { return riskMeterColor(k, at.Get(), len(levels)) }),
				s.FontWeight(600), s.SingleLine(true))
			ui.Text(func() string { return fmt.Sprintf("%d / %d", at.Get(), len(levels)) }).Style(s.TextColor(k.TextMuted),
				s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"))
		})
		bar := ui.Box().Style(s.Height(18), s.Width(s.Fill))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			n, level := len(levels), at.Peek()
			const gap = 3
			w := (r.W - gap*float32(n-1)) / float32(n)
			for i := range n {
				seg := ui.Rect{X: r.X + float32(i)*(w+gap), Y: r.Y + 8, W: w, H: 8}
				if i < level {
					p.Fill(seg, riskMeterColor(k, i+1, n), theme.ControlRadius)
				} else {
					p.Border(seg, k.ControlBorder, theme.BorderWidth, theme.ControlRadius)
				}
				if i == level-1 {
					p.FillPath(internal.Diamond(seg.X+seg.W/2, r.Y+3, 7), k.Text)
				}
			}
		})
		ui.Effect(func() {
			at.Get()
			bar.Repaint()
		})
		ui.Show(func() bool { return cur().Description != "" }, func() {
			ui.Text(func() string { return cur().Description }).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	})
}

// riskMeterColor grades from success through warning to danger.
func riskMeterColor(k theme.Tokens, level, n int) s.Color {
	switch f := float64(level-1) / float64(n-1); {
	case f < 0.34:
		return k.Success
	case f < 0.67:
		return k.Warning
	}
	return k.Danger
}
