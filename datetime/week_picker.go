package datetime

import (
	"cmp"
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// WeekPickerOptions configure a WeekPicker.
type WeekPickerOptions struct {
	// WeekStart follows; nil takes the locale's.
	WeekStart func() WeekStart
	// Min and Max follow and bound the chosen week's days.
	Min, Max func() core.Date
	// Today is marked; zero uses the window's clock.
	Today     core.Date
	Clearable bool
	Label     string
}

// WeekPicker chooses a week; value is its first day.
func WeekPicker(value *ui.Signal[core.Date], opts WeekPickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("WeekPicker", opts.Label)))
	}
	bounds, weekStart, today := dateBounds("WeekPicker", opts.Min, opts.Max), followed(opts.WeekStart), core.DatetimeToday(opts.Today)
	weekOf := func(x core.Date) core.Date {
		return x.AddDays(-((int(x.Weekday()) - int(CalendarFirstWeekday(weekStart())) + 7) % 7))
	}
	text := ui.NewMemo(func() string {
		v := value.Get()
		core.DatetimeCheckDate("WeekPicker value", v)
		bounds()
		if v.IsZero() {
			return ""
		}
		if weekOf(v) != v {
			panic(fmt.Sprintf("mujica: WeekPicker value %v does not start a week", v))
		}
		return WeekViewTitle(v, v.AddDays(6))
	})
	enabled := func(x core.Date) bool {
		lo, hi := bounds()
		w := weekOf(x)
		return w.AddDays(6).Within(lo, core.Date{}) && w.Within(core.Date{}, hi)
	}
	d, open := core.Density(), ui.NewSignal(false)
	cursor, hover := ui.NewSignal(core.Date{}), ui.NewSignal(core.Date{})
	root := ui.Column().Style(s.Width(d.ControlHeight()*8), s.Gap(d.Unit()), s.Align(s.Stretch))
	choose := func(to core.Date) {
		if from := value.Peek(); to != from {
			slog.Debug("mujica: week_picker change", "from", from, "to", to)
			value.Set(to)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		field := pickerTrigger{text: text.Get, placeholder: core.Msg("week_picker.placeholder"), icon: "calendar",
			label: cmp.Or(opts.Label, core.Msg("week_picker.label")),
			opened: func() {
				hover.Set(core.Date{})
				cursor.Set(cmp.Or(value.Peek(), today()))
			},
			more: func() {
				ui.Show(func() bool { return opts.Clearable && !value.Get().IsZero() }, func() {
					core.IconAction(icons.Must("x"), core.Msg("calendar.clear"), func() { choose(core.Date{}) })
				})
			}}.field(open)
		core.DatetimePopup(field, open, nil, func() {
			ui.DynamicOn(weekStart, func(start WeekStart) {
				calendarMonth(cursor, calendarConfig{
					chosen:    func(x core.Date) bool { return !value.Get().IsZero() && weekOf(x) == value.Get() },
					inRange:   func(x core.Date) bool { return weekOf(x) == weekOf(cmp.Or(hover.Get(), cursor.Get())) },
					enabled:   enabled,
					today:     today,
					weekStart: start,
					autoFocus: true,
					onHover:   hover.Set,
					onPick: func(x core.Date) {
						open.Set(false)
						choose(weekOf(x))
					},
				})
			})
		})
	})
}
