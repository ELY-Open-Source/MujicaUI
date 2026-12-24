package chart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

// ChartEmptyStateOptions configure a ChartEmptyState.
type ChartEmptyStateOptions struct {
	// Height keeps the chart's size; 0 means 240.
	Height float32
	// Error describes a DataFailed status; empty uses the built-in text.
	Error func() string
	// Empty replaces the built-in "No data" text.
	Empty func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

// ChartEmptyState preserves plot size; status follows and nil is DataReady.
func ChartEmptyState(status func() data.DataStatus, opts ChartEmptyStateOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: ChartEmptyState Height must be ≥ 0")
	}
	h := opts.Height
	if h == 0 {
		h = 240
	}
	return ui.Column().Style(s.Height(h), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		data.DataPlaceholder(status, opts.Error, opts.Empty, core.Msg("chart_empty_state.empty"), opts.OnRetry)
	})
}
