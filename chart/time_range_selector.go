package chart

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// RangePreset names a time range; zero selects Range1D.
type RangePreset int

const (
	Range1D RangePreset = iota
	Range5D
	Range1M
	Range3M
	RangeYTD
	Range1Y
	Range5Y
	RangeCustom
)

var rangePresetNames = []string{"1D", "5D", "1M", "3M", "YTD", "1Y", "5Y"}

// MarketRange stores a preset or custom date range.
type MarketRange struct {
	Preset RangePreset
	// Custom holds the dates when Preset is RangeCustom.
	Custom datetime.DateRange
}

// Bounds returns local boundaries, including the custom end date.
func (r MarketRange) Bounds(now time.Time, loc *time.Location) (from, to time.Time) {
	now = now.In(loc)
	switch r.Preset {
	case Range1D:
		return now.AddDate(0, 0, -1), now
	case Range5D:
		return now.AddDate(0, 0, -5), now
	case Range1M:
		return now.AddDate(0, -1, 0), now
	case Range3M:
		return now.AddDate(0, -3, 0), now
	case RangeYTD:
		return time.Date(now.Year(), 1, 1, 0, 0, 0, 0, loc), now
	case Range1Y:
		return now.AddDate(-1, 0, 0), now
	case Range5Y:
		return now.AddDate(-5, 0, 0), now
	case RangeCustom:
		if r.Custom.IsZero() {
			panic("mujica: custom MarketRange without dates")
		}
		s, e := r.Custom.Start, r.Custom.End
		return time.Date(s.Year, s.Month, s.Day, 0, 0, 0, 0, loc), time.Date(e.Year, e.Month, e.Day, 0, 0, 0, 0, loc).AddDate(0, 0, 1)
	}
	panic(fmt.Sprintf("mujica: unknown RangePreset %d", r.Preset))
}

// TimeRangeSelectorOptions configure a TimeRangeSelector.
type TimeRangeSelectorOptions struct {
	// Today marks the calendar's today; zero uses the clock.
	Today core.Date
}

// TimeRangeSelector chooses presets and custom dates through keyboard-accessible controls.
func TimeRangeSelector(value *ui.Signal[MarketRange], opts TimeRangeSelectorOptions) ui.Element {
	if value == nil {
		panic("mujica: TimeRangeSelector needs a value")
	}
	ui.Effect(func() {
		v := value.Get()
		if v.Preset < Range1D || v.Preset > RangeCustom {
			panic(fmt.Sprintf("mujica: unknown RangePreset %d", v.Preset))
		}
		if v.Preset == RangeCustom && v.Custom.IsZero() {
			panic("mujica: custom MarketRange without dates")
		}
	})
	items := make([]input.ToggleItem[RangePreset], len(rangePresetNames)+1)
	for i, n := range rangePresetNames {
		items[i] = input.ToggleItem[RangePreset]{Value: RangePreset(i), Label: n}
	}
	items[len(items)-1] = input.ToggleItem[RangePreset]{Value: RangeCustom, Label: core.Msg("time_range_selector.custom")}
	row := ui.Row().Style(s.Gap(core.Density().Unit()*2), s.Align(s.Center), s.Wrap(true))
	edit := func(v MarketRange) {
		if v == value.Peek() {
			return
		}
		value.Set(v)
		slog.Debug("mujica: time_range_selector changed", "preset", v.Preset, "custom", v.Custom)
		row.SetChanged()
	}
	return row.Children(func() {
		today := core.DatetimeToday(opts.Today)
		sel := ui.NewSignalFunc([]RangePreset{value.Peek().Preset}, slices.Equal[[]RangePreset])
		ui.Watch(func() RangePreset { return value.Get().Preset }, func(p, _ RangePreset) { sel.Set([]RangePreset{p}) })
		group := input.ToggleGroup(sel, items, input.ToggleGroupOptions{Label: core.Msg("time_range_selector.label")})
		group.OnChange(func() {
			v := value.Peek()
			v.Preset = sel.Peek()[0]
			if v.Preset == RangeCustom && v.Custom.IsZero() {
				now := today()
				v.Custom = datetime.DateRange{Start: now.AddMonths(-1), End: now}
			}
			edit(v)
		})
		ui.Show(func() bool { return value.Get().Preset == RangeCustom }, func() {
			custom := ui.NewSignal(value.Peek().Custom)
			ui.Watch(func() datetime.DateRange { return value.Get().Custom }, func(r, _ datetime.DateRange) { custom.Set(r) })
			picker := datetime.DateRangePicker(custom, datetime.DateRangePickerOptions{Today: opts.Today, Max: today})
			picker.OnChange(func() {
				v := value.Peek()
				v.Custom = custom.Peek()
				edit(v)
			})
		})
	})
}
