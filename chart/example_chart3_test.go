package chart_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chart"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleTrendIndicator() {
	view := func() {
		core.Use(nil, func() {
			chart.TrendIndicator(12.5, chart.TrendIndicatorOptions{Precision: 1, Unit: "%", Note: "vs Lent"})
		})
	}
	ui.Render(view, 400, 100, 1)
}
