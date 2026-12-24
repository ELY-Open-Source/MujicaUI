package chart

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// ChartTypeSwitcher chooses candles, OHLC, line, area, or Heikin-Ashi.
func ChartTypeSwitcher(value *ui.Signal[ChartType]) ui.Element {
	if value == nil {
		panic("mujica: ChartTypeSwitcher needs a value")
	}
	check := func(t ChartType) {
		if t < ChartCandles || t > ChartHeikinAshi {
			panic(fmt.Sprintf("mujica: unknown ChartType %d", t))
		}
	}
	check(value.Peek())
	var items []input.ToggleItem[ChartType]
	for t := ChartCandles; t <= ChartHeikinAshi; t++ {
		items = append(items, input.ToggleItem[ChartType]{Value: t, Label: core.Msg(fmt.Sprintf("chart_type_switcher.type%d", t))})
	}
	sel := ui.NewSignalFunc([]ChartType{value.Peek()}, slices.Equal[[]ChartType])
	ui.Watch(value.Get, func(t, _ ChartType) {
		check(t)
		sel.Set([]ChartType{t})
	})
	group := input.ToggleGroup(sel, items, input.ToggleGroupOptions{Label: core.Msg("chart_type_switcher.label")})
	group.OnChange(func() {
		value.Set(sel.Peek()[0])
		slog.Debug("mujica: chart_type_switcher changed", "type", value.Peek())
	})
	return group
}
