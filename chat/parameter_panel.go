package chat

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ModelParam is one generation parameter, as temperature or top-p.
type ModelParam struct {
	// Label and Value are required.
	Label string
	Value *ui.Signal[float64]
	// Min, Max and Step define the grid; Default selects reset.
	Min, Max, Step, Default float64
}

// ParameterPanel displays bounded generation sliders and reset actions.
func ParameterPanel(params []ModelParam) ui.Element {
	params = append([]ModelParam(nil), params...)
	specs := make([]input.NumberInputSpec, len(params))
	for i, p := range params {
		if p.Label == "" || p.Value == nil || !(p.Min < p.Max) || !(p.Step > 0) || !(p.Default >= p.Min && p.Default <= p.Max) {
			panic("mujica: ModelParam needs Label, Value, Min < Max, Step > 0 and Default in range")
		}
		for _, v := range []float64{p.Min, p.Max, p.Step, p.Default} {
			parameterFinite(v)
		}
		specs[i] = input.NumberInputResolve(input.NumberInputOptions{Min: p.Min, Max: p.Max, Step: p.Step, Precision: input.SliderDecimals(p.Min, p.Step)})
		if specs[i].StepBy(p.Default, 0) != p.Default {
			panic("mujica: ModelParam default must lie on the step grid")
		}
	}
	u := core.Density().Unit()
	root := ui.Column().Style(s.Gap(u*4), s.MinWidth(240)).Role(ui.RoleGroup).Label(core.Msg("parameter_panel.label"))
	// The values follow, so they are checked before any slider reads one.
	for i, p := range params {
		ui.Effect(func() {
			v := p.Value.Get()
			parameterFinite(v)
			if v < p.Min || v > p.Max {
				panic("mujica: ModelParam value must be in range")
			}
			if specs[i].StepBy(v, 0) != v {
				panic("mujica: ModelParam value must lie on the step grid")
			}
		})
	}
	set := func(p ModelParam, v float64) bool {
		if p.Value.Peek() == v {
			return false
		}
		p.Value.Set(v)
		slog.Debug("mujica: parameter_panel set", "param", p.Label, "value", v)
		return true
	}
	return root.Children(func() {
		for _, p := range params {
			parameterRow(root, p, set)
		}
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			input.Button(core.Msg("parameter_panel.reset_all"), func() {
				changed := false
				for _, p := range params {
					changed = set(p, p.Default) || changed
				}
				if changed {
					root.SetChanged()
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Icon: func() *ui.SVG { return icons.Must("rotate-ccw") }})
		})
	})
}

func parameterFinite(v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		panic("mujica: ModelParam values must be finite")
	}
}

// parameterRow is a parameter's name, value, reset, slider and bounds.
func parameterRow(root ui.Element, p ModelParam, set func(ModelParam, float64) bool) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	format := func(v float64) string {
		return strconv.FormatFloat(v, 'f', input.SliderDecimals(p.Min, p.Step, p.Default), 64)
	}
	def := fmt.Sprintf(core.Msg("parameter_panel.default"), format(p.Default))
	ui.Column().Style(s.Gap(u)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(p.Label).Style(s.FontWeight(600), s.Grow(1), s.SingleLine(true))
			ui.Text(func() string { return format(p.Value.Get()) }).Style(s.FontFeatures("tnum"), s.TextColor(k.AccentText), s.SingleLine(true))
			reset := core.IconAction(icons.Must("rotate-ccw"), fmt.Sprintf(core.Msg("parameter_panel.reset"), p.Label), func() {
				if set(p, p.Default) {
					root.SetChanged()
				}
			}).Tooltip(def)
			atDefault := func() bool { return p.Value.Get() == p.Default }
			// Turning off the focused button would drop the focus.
			off := func() bool { return atDefault() && reset.Focused() }
			clear := s.Background(s.Palette.Surface.Alpha(0))
			reset.Disabled(func() bool { return atDefault() && !reset.Focused() }).AccessDisabled(atDefault).
				Style(s.When(off, s.Opacity(0.5), s.Hover(clear, s.TextColor(s.Palette.TextMuted)), s.Pressed(clear, s.TextColor(s.Palette.TextMuted))))
		})
		input.Slider(p.Value, input.SliderOptions{Min: p.Min, Max: p.Max, Step: p.Step, Label: p.Label}).OnChange(func() { root.SetChanged() })
		ui.Row().Children(func() {
			ui.Text(format(p.Min)).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.Grow(1))
			ui.Text(def).Style(s.FontSize(small), s.TextColor(k.TextMuted))
			ui.Text(format(p.Max)).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.Grow(1), s.TextAlign(s.End))
		})
	})
}
