package datetime

import (
	"cmp"
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DateRange is an inclusive span of days. The zero value means no range.
type DateRange struct {
	Start, End core.Date
}

// IsZero reports whether r is the empty range.
func (r DateRange) IsZero() bool { return r == DateRange{} }

// Days returns how many days r covers, counting both ends.
func (r DateRange) Days() int {
	if r.Start.IsZero() || r.End.IsZero() {
		return 0
	}
	return int(r.End.Civil().Sub(r.Start.Civil()).Hours()/24) + 1
}

// DateRangePickerOptions configure a DateRangePicker.
type DateRangePickerOptions struct {
	// Layout follows: the Go time layout shown; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound both ends; nil or zero leaves a side open.
	Min, Max func() core.Date
	// DisableDate marks days that neither end nor the span may include; it may read signals.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
	// OnCancel runs as the popup closes without Confirm or Clear.
	OnCancel func()
}

// DateRangePicker picks start and end; Confirm writes value.
func DateRangePicker(value *ui.Signal[DateRange], opts DateRangePickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("DateRangePicker", opts.Label)))
	}
	layout, bounds, today := dateLayout(opts.Layout), dateBounds("DateRangePicker", opts.Min, opts.Max), core.DatetimeToday(opts.Today)
	enabled := func(x core.Date) bool {
		lo, hi := bounds()
		return calendarEnabled(lo, hi, opts.DisableDate)(x)
	}
	text := ui.NewMemo(func() string {
		v := value.Get()
		dateRangeCheck(v)
		bounds()
		if v.IsZero() {
			return ""
		}
		return v.Start.Format(layout()) + " – " + v.End.Format(layout())
	})
	k, d := core.Tokens(), core.Density()
	open, draft, problem := ui.NewSignal(false), ui.NewSignal(DateRange{}), ui.NewSignal("")
	cursor, hover := ui.NewSignal(core.Date{}), ui.NewSignal(core.Date{})
	root := ui.Column().Style(s.Width(d.ControlHeight()*9), s.Gap(d.Unit()), s.Align(s.Stretch))
	done := pickerClosed(open, "date_range_picker", problem, opts.OnCancel)
	finish := func(to DateRange, how string) {
		done()
		if from := value.Peek(); to != from {
			slog.Debug("mujica: date_range_picker change", "from", from, "to", to, "by", how)
			value.Set(to)
			root.SetChanged()
		}
	}
	panel := func() {
		ui.Text(func() string { return dateRangeSummary(draft.Get(), layout()) }).
			Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum")).Role(ui.RoleStatus)
		calendarMonth(cursor, calendarConfig{
			chosen: func(x core.Date) bool { return x == draft.Get().Start || x == draft.Get().End },
			inRange: func(x core.Date) bool {
				r := draft.Get()
				return !r.Start.IsZero() && x.Within(r.Start, cmp.Or(r.End, hover.Get(), cursor.Get()))
			},
			enabled:   enabled,
			today:     today,
			weekStart: opts.WeekStart,
			autoFocus: true,
			onHover:   hover.Set,
			onPick: func(day core.Date) {
				to, bad := dateRangePick(draft.Peek(), day, enabled, layout())
				draft.Set(to)
				problem.Set(bad)
			},
		})
		core.DatetimeError(problem)
		core.DatetimeFooter(func() {
			input.Button(core.Msg("calendar.clear"), func() { finish(DateRange{}, "clear") }, input.ButtonOptions{Variant: buttonVariant(input.Ghost)}).
				Disabled(func() bool { return value.Get().IsZero() && draft.Get().IsZero() })
			input.Button(core.Msg("calendar.cancel"), func() { open.Set(false) }, input.ButtonOptions{Variant: buttonVariant(input.Secondary)})
			input.Button(core.Msg("calendar.confirm"), func() {
				lo, hi := bounds()
				if bad := dateRangeProblem(draft.Peek(), lo, hi, enabled, layout()); bad != "" {
					slog.Debug("mujica: date_range_picker invalid confirm", "draft", draft.Peek())
					problem.Set(bad)
					return
				}
				finish(draft.Peek(), "confirm")
			}, input.ButtonOptions{}).Disabled(func() bool { return draft.Get().Start.IsZero() || draft.Get().End.IsZero() })
		})
	}
	return root.Children(func() {
		field := pickerTrigger{text: text.Get, placeholder: core.Msg("date_range_picker.placeholder"), icon: "calendar",
			label: cmp.Or(opts.Label, core.Msg("date_range_picker.label")), problem: problem.Get, readOnly: opts.ReadOnly,
			opened: func() {
				draft.Set(value.Peek())
				hover.Set(core.Date{})
				cursor.Set(cmp.Or(value.Peek().Start, today()))
				slog.Debug("mujica: date_range_picker open")
			}}.field(open)
		core.DatetimePopup(field, open, opts.ReadOnly, panel)
	})
}

// pickerClosed clears problem as open turns false, and runs onCancel unless the returned func closed it.
func pickerClosed(open *ui.Signal[bool], name string, problem *ui.Signal[string], onCancel func()) (done func()) {
	finished := false
	ui.Watch(open.Get, func(on, was bool) {
		if on {
			finished = false
			return
		}
		problem.Set("")
		if was && !finished {
			slog.Debug("mujica: " + name + " cancel")
			if onCancel != nil {
				onCancel()
			}
		}
	})
	return func() {
		finished = true
		open.Set(false)
	}
}

// dateRangeCheck panics on half a range or an inverted one.
func dateRangeCheck(v DateRange) {
	core.DatetimeCheckDate("DateRangePicker Start", v.Start)
	core.DatetimeCheckDate("DateRangePicker End", v.End)
	if v.Start.IsZero() != v.End.IsZero() || !v.IsZero() && v.End.Compare(v.Start) < 0 {
		panic(fmt.Sprintf("mujica: DateRangePicker value %v..%v is not a range", v.Start, v.End))
	}
}

// dateRangeProblem checks a whole draft against the current bounds and filter.
func dateRangeProblem(r DateRange, lo, hi core.Date, enabled func(core.Date) bool, layout string) string {
	for _, d := range []core.Date{r.Start, r.End} {
		if p := datePickerProblem(d, lo, hi, enabled, layout); p != "" {
			return p
		}
	}
	return dateRangeBlocked(r.Start, r.End, enabled, layout)
}

// dateRangeBlocked names the first day from a to b that cannot be chosen, or returns "".
func dateRangeBlocked(a, b core.Date, enabled func(core.Date) bool, layout string) string {
	for x := a; x.Compare(b) <= 0; x = x.AddDays(1) {
		if !enabled(x) {
			return fmt.Sprintf(core.Msg("date_range_picker.blocked"), x.Format(layout))
		}
	}
	return ""
}

// dateRangePick applies a picked day to a draft and returns any problem.
func dateRangePick(draft DateRange, day core.Date, enabled func(core.Date) bool, layout string) (DateRange, string) {
	if draft.Start.IsZero() || !draft.End.IsZero() || day.Compare(draft.Start) < 0 {
		return DateRange{Start: day}, ""
	}
	if bad := dateRangeBlocked(draft.Start, day, enabled, layout); bad != "" {
		return draft, bad
	}
	return DateRange{draft.Start, day}, ""
}

// dateRangeSummary describes the draft: what to pick next, or the span chosen.
func dateRangeSummary(r DateRange, layout string) string {
	switch {
	case r.Start.IsZero():
		return core.Msg("date_range_picker.pick_start")
	case r.End.IsZero():
		return fmt.Sprintf(core.Msg("date_range_picker.pick_end"), r.Start.Format(layout))
	}
	return fmt.Sprintf(core.Msg("date_range_picker.summary"), r.Start.Format(layout), r.End.Format(layout), r.Days())
}
