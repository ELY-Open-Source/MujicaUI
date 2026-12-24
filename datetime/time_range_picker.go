package datetime

import (
	"cmp"
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TimeRange is a span of day; End before Start means next day.
type TimeRange struct {
	Start, End TimeOfDay
}

// Overnight reports whether r crosses midnight.
func (r TimeRange) Overnight() bool { return r.End.Compare(r.Start) < 0 }

// TimeRangePickerOptions configure a TimeRangePicker; all but ReadOnly is read once.
type TimeRangePickerOptions struct {
	Seconds bool
	Hour12  bool
	// MinuteStep and SecondStep must divide 60; zero means 1.
	MinuteStep, SecondStep int
	// Min and Max bound both ends; a zero Max means 23:59:59.
	Min, Max TimeOfDay
	// AllowOvernight accepts an end before the start, meaning the next day.
	AllowOvernight bool
	// ReadOnly follows and keeps both ends focusable and copyable but blocks edits.
	ReadOnly func() bool
	// Label names the pair for assistive technology.
	Label string
}

// TimeRangePicker edits value and writes it only when the range is valid.
func TimeRangePicker(value *ui.Signal[TimeRange], opts TimeRangePickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("TimeRangePicker", opts.Label)))
	}
	cfg := timePickerConfig("TimeRangePicker", TimePickerOptions{Seconds: opts.Seconds, Hour12: opts.Hour12,
		MinuteStep: opts.MinuteStep, SecondStep: opts.SecondStep, Min: opts.Min, Max: opts.Max, ReadOnly: opts.ReadOnly})
	start, end := ui.NewSignal(value.Peek().Start), ui.NewSignal(value.Peek().End)
	draft := func() TimeRange { return TimeRange{start.Get(), end.Get()} }
	reset := func(v TimeRange) {
		start.Set(v.Start)
		end.Set(v.End)
	}
	ui.Watch(func() TimeRange {
		v := value.Get()
		if !v.Start.Valid() || !v.End.Valid() {
			panic(fmt.Sprintf("mujica: TimeRangePicker value %v is not a pair of times", v))
		}
		if v.Overnight() && !opts.AllowOvernight {
			panic(fmt.Sprintf("mujica: TimeRangePicker value %v crosses midnight without AllowOvernight", v))
		}
		return v
	}, func(v, _ TimeRange) { reset(v) })
	startCfg, endCfg := cfg, cfg
	startCfg.label, endCfg.label = core.Msg("time_range_picker.start"), core.Msg("time_range_picker.end")
	first, last := newTimeEditor(start, startCfg), newTimeEditor(end, endCfg)
	problem := func() string {
		if bad := cmp.Or(first.bad(), last.bad()); bad != "" {
			return bad
		}
		return timeRangeProblem(draft(), cfg, opts.AllowOvernight)
	}
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()), s.Align(s.Start)).Role(ui.RoleGroup)
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	commit := func() {
		from, to := value.Peek(), draft()
		if to == from || problem() != "" {
			return
		}
		slog.Debug("mujica: time_range_picker change", "from", from, "to", to)
		value.Set(to)
		root.SetChanged()
		// The caller may answer with another value.
		reset(value.Peek())
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			first.show(problem, commit)
			ui.Text("–").Style(s.TextColor(k.TextMuted)).Role(ui.RoleNone)
			last.show(problem, commit)
			ui.Show(func() bool { return opts.AllowOvernight && draft().Overnight() }, func() {
				ui.Text(core.Msg("time_range_picker.next_day")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.AccentText))
			})
		})
		core.DatetimeError(problem)
	})
}

// timeRangeProblem explains why r cannot be written, or returns "".
func timeRangeProblem(r TimeRange, cfg timeConfig, overnight bool) string {
	for _, t := range []TimeOfDay{r.Start, r.End} {
		if p := timePickerProblem(t, cfg); p != "" {
			return p
		}
	}
	switch {
	case r.Start == r.End:
		return core.Msg("time_range_picker.same")
	case r.Overnight() && !overnight:
		return core.Msg("time_range_picker.order")
	}
	return ""
}
