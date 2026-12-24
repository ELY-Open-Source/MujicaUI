package project

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// DueDatePickerOptions configure a DueDatePicker.
type DueDatePickerOptions struct {
	// Done follows and stops a past date from showing as overdue.
	Done      func() bool
	WeekStart datetime.WeekStart
	// Today anchors shortcuts and overdue marks; zero uses today.
	Today core.Date
	Label string
}

// DueDatePicker combines date shortcuts, a calendar and overdue marks; in is the date field, for focus.
func DueDatePicker(value *ui.Signal[core.Date], opts DueDatePickerOptions) (root, in ui.Element) {
	projectRequire("DueDatePicker", opts.Label, "value", value)
	ui.Effect(func() { core.DatetimeCheckDate("DueDatePicker value", value.Get()) })
	k := core.Tokens()
	d := core.Density()
	today := core.DatetimeToday(opts.Today)
	first := datetime.CalendarFirstWeekday(opts.WeekStart)
	nextWeek := func() core.Date { t := today(); return t.AddDays(7 - (int(t.Weekday())-int(first)+7)%7) }
	label := opts.Label
	if label == "" {
		label = core.Msg("due_date_picker.label")
	}
	col := ui.Column().Style(s.Gap(d.Unit() * 2)).Role(ui.RoleGroup).Label(label)
	report := func(from core.Date) {
		slog.Debug("mujica: due_date_picker change", "from", from, "to", value.Peek())
		col.SetChanged()
	}
	col.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()), s.Wrap(true)).Children(func() {
			for _, q := range []struct {
				key string
				day func() core.Date
			}{{"due_date_picker.today", today}, {"due_date_picker.tomorrow", func() core.Date { return today().AddDays(1) }}, {"due_date_picker.next_week", nextWeek}} {
				name := core.Msg(q.key)
				chosen := func() bool { return value.Get() == q.day() }
				b := input.Button(func() string {
					if chosen() {
						return "✓ " + name
					}
					return name
				}, func() {
					if from, to := value.Peek(), q.day(); from != to {
						value.Set(to)
						report(from)
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).Label(name)
				b.Style(s.When(chosen, input.ButtonColors(k, input.Outline, false), s.Background(k.Selection), s.TextColor(k.Text)))
			}
		})
		var picker ui.Element
		picker, in = datetime.DatePicker(value, datetime.DatePickerOptions{Label: label, WeekStart: opts.WeekStart, Today: opts.Today, Clearable: true})
		last := value.Peek()
		picker.OnChange(func() {
			report(last)
			last = value.Peek()
		})
		projectDueNote(value.Get, today, opts.Done, "")
	})
	return col, in
}
