package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DateTimePickerOptions configure a DateTimePicker.
type DateTimePickerOptions struct {
	// Location is the time zone the user edits in; required.
	Location *time.Location
	// Layout follows: the Go layout of the date part; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound the instant; nil or zero leaves a side open.
	Min, Max   func() time.Time
	Seconds    bool
	Hour12     bool
	MinuteStep int
	WeekStart  WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
	// OnCancel runs as the popup closes without Confirm.
	OnCancel func()
}

// dateTimeRules is what a DateTimePicker's drafts must meet.
type dateTimeRules struct {
	loc    *time.Location
	layout func() string
	lo, hi func() time.Time
	clock  timeConfig
}

// check panics when Min is after Max.
func (r dateTimeRules) check() {
	if lo, hi := r.lo(), r.hi(); !lo.IsZero() && !hi.IsZero() && lo.After(hi) {
		panic(fmt.Sprintf("mujica: DateTimePicker Min %v is after Max %v", lo, hi))
	}
}

// day is the day of an instant in the picker's zone, or none.
func (r dateTimeRules) day(at time.Time) core.Date {
	if at.IsZero() {
		return core.Date{}
	}
	return core.DateOf(at.In(r.loc))
}

// text formats an instant with the picker's date layout and clock style.
func (r dateTimeRules) text(at time.Time) string {
	w := at.In(r.loc)
	return w.Format(r.layout()) + " " + timeText(TimeOfDay{w.Hour(), w.Minute(), w.Second()}, r.clock) + " " + w.Format("MST")
}

// DateTimePicker edits value as wall time in opts.Location.
func DateTimePicker(value *ui.Signal[time.Time], opts DateTimePickerOptions) ui.Element {
	if opts.Location == nil {
		panic("mujica: DateTimePicker needs a Location")
	}
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("DateTimePicker", opts.Label)))
	}
	rules := dateTimeRules{loc: opts.Location, layout: dateLayout(opts.Layout), lo: followed(opts.Min), hi: followed(opts.Max),
		clock: timePickerConfig("DateTimePicker", TimePickerOptions{Seconds: opts.Seconds, Hour12: opts.Hour12, MinuteStep: opts.MinuteStep})}
	rules.clock.label = core.Msg("date_time_picker.time")
	text := ui.NewMemo(func() string {
		rules.check()
		if v := value.Get(); !v.IsZero() {
			return rules.text(v)
		}
		return ""
	})
	k, d, today := core.Tokens(), core.Density(), core.DatetimeToday(opts.Today)
	open, problem, clock := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(TimeOfDay{})
	day, cursor := ui.NewSignal(core.Date{}), ui.NewSignal(core.Date{})
	root := ui.Column().Style(s.Width(d.ControlHeight()*9), s.Gap(d.Unit()), s.Align(s.Stretch))
	done := pickerClosed(open, "date_time_picker", problem, opts.OnCancel)
	confirm := func(bad string) {
		at, invalid := dateTimeConfirm(day.Peek(), clock.Peek(), rules)
		if invalid = cmp.Or(bad, invalid); invalid != "" {
			problem.Set(invalid)
			return
		}
		done()
		if from := value.Peek(); !at.Equal(from) {
			slog.Debug("mujica: date_time_picker change", "from", from, "to", at)
			value.Set(at)
			root.SetChanged()
		}
	}
	panel := func() {
		editor := newTimeEditor(clock, rules.clock)
		// An invalid segment outlasts a picked day.
		look := func() { problem.Set(editor.bad()) }
		calendarMonth(cursor, calendarConfig{
			chosen:    func(x core.Date) bool { return x == day.Get() },
			enabled:   func(x core.Date) bool { return x.Within(rules.day(rules.lo()), rules.day(rules.hi())) },
			today:     today,
			weekStart: opts.WeekStart,
			autoFocus: true,
			onPick: func(x core.Date) {
				day.Set(x)
				look()
			},
		})
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			editor.show(problem.Get, look)
			ui.Text(rules.loc.String()).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		})
		core.DatetimeError(problem)
		core.DatetimeFooter(func() {
			input.Button(core.Msg("calendar.cancel"), func() { open.Set(false) }, input.ButtonOptions{Variant: buttonVariant(input.Secondary)})
			input.Button(core.Msg("calendar.confirm"), func() { confirm(editor.bad()) }, input.ButtonOptions{})
		})
	}
	return root.Children(func() {
		placeholder := core.Msg("date_time_picker.placeholder")
		field := pickerTrigger{text: text.Get, placeholder: placeholder, icon: "calendar", label: cmp.Or(opts.Label, placeholder),
			problem: problem.Get, readOnly: opts.ReadOnly,
			opened: func() {
				day.Set(today())
				clock.Set(TimeOfDay{})
				if v := value.Peek(); !v.IsZero() {
					w := v.In(rules.loc)
					day.Set(core.DateOf(w))
					clock.Set(TimeOfDay{w.Hour(), w.Minute(), w.Second()})
				}
				cursor.Set(day.Peek())
				slog.Debug("mujica: date_time_picker open")
			}}.field(open)
		core.DatetimePopup(field, open, opts.ReadOnly, panel)
	})
}

// dateTimeConfirm turns the draft into an instant, or explains why it cannot.
func dateTimeConfirm(d core.Date, t TimeOfDay, rules dateTimeRules) (time.Time, string) {
	if p := timePickerProblem(t, rules.clock); p != "" {
		return time.Time{}, p
	}
	wall, zone := d.Format(rules.layout())+" "+timeText(t, rules.clock), rules.loc.String()
	at, n := dateTimeResolve(d, t, rules.loc)
	lo, hi := rules.lo(), rules.hi()
	switch {
	case n == 0:
		slog.Debug("mujica: date_time_picker gap", "wall", wall, "zone", zone)
		return at, fmt.Sprintf(core.Msg("date_time_picker.gap"), wall, zone)
	case n > 1:
		slog.Debug("mujica: date_time_picker ambiguous", "wall", wall, "zone", zone)
		return at, fmt.Sprintf(core.Msg("date_time_picker.ambiguous"), wall, zone)
	case !lo.IsZero() && at.Before(lo):
		return at, fmt.Sprintf(core.Msg("calendar.before_min"), rules.text(lo))
	case !hi.IsZero() && at.After(hi):
		return at, fmt.Sprintf(core.Msg("calendar.after_max"), rules.text(hi))
	}
	return at, ""
}

// dateTimeResolve counts instants for a wall time: 0 gap, 2 overlap.
func dateTimeResolve(d core.Date, t TimeOfDay, loc *time.Location) (time.Time, int) {
	wall := time.Date(d.Year, d.Month, d.Day, t.Hour, t.Minute, t.Second, 0, time.UTC)
	guess := time.Date(d.Year, d.Month, d.Day, t.Hour, t.Minute, t.Second, 0, loc)
	var hits []time.Time
	for _, probe := range []time.Time{guess.Add(-24 * time.Hour), guess, guess.Add(24 * time.Hour)} {
		_, off := probe.Zone()
		u := wall.Add(-time.Duration(off) * time.Second).In(loc)
		y, m, dd := u.Date()
		if (core.Date{Year: y, Month: m, Day: dd}) != d || u.Hour() != t.Hour || u.Minute() != t.Minute || u.Second() != t.Second {
			continue
		}
		seen := false
		for _, h := range hits {
			seen = seen || h.Equal(u)
		}
		if !seen {
			hits = append(hits, u)
		}
	}
	if len(hits) == 0 {
		return time.Time{}, 0
	}
	return hits[0], len(hits)
}
