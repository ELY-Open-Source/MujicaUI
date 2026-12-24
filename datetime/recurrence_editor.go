package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RepeatUnit is how often a rule repeats; zero never does.
type RepeatUnit int

const (
	RepeatNone RepeatUnit = iota
	RepeatDaily
	RepeatWeekly
	RepeatMonthly
	RepeatYearly
)

// RepeatEnd says when a recurrence stops.
type RepeatEnd int

const (
	RepeatForever RepeatEnd = iota
	RepeatCount
	RepeatUntil
)

// Recurrence repeats every Interval units, on Weekdays when weekly.
type Recurrence struct {
	Unit     RepeatUnit
	Interval int
	Weekdays []time.Weekday
	End      RepeatEnd
	Count    int
	Until    core.Date
}

// RecurrenceEditorOptions configure a RecurrenceEditor.
type RecurrenceEditorOptions struct {
	// Start follows and is the first occurrence; Until must not precede it.
	Start     func() core.Date
	WeekStart WeekStart
	Label     string
}

const recurrenceCustom = 5

// RecurrenceEditor edits a repeat rule and when it ends; the caller makes rule with ui.NewSignalFunc.
func RecurrenceEditor(rule *ui.Signal[Recurrence], opts RecurrenceEditorOptions) ui.Element {
	if rule == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("RecurrenceEditor", opts.Label)))
	}
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit() * 3)).Role(ui.RoleGroup).Label(cmp.Or(opts.Label, core.Msg("recurrence_editor.label")))
	e := newRecurrenceForm(rule, root, followed(opts.Start))
	return root.Children(func() {
		e.repeat()
		ui.Show(func() bool { return rule.Get().Unit != RepeatNone }, func() {
			ui.Show(e.custom, e.every)
			ui.Show(func() bool { return rule.Get().Unit == RepeatWeekly }, func() { e.weekdays(opts.WeekStart) })
			e.ends()
			ui.Text(func() string { return RecurrenceSummary(rule.Get()) }).Role(ui.RoleStatus).
				Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			core.DatetimeError(func() string { return RecurrenceProblem(rule.Get(), e.start()) })
		})
	})
}

// recurrenceForm holds a signal for each control, which follow rule.
type recurrenceForm struct {
	rule   *ui.Signal[Recurrence]
	root   ui.Element
	start  func() core.Date
	custom *ui.Signal[bool]
	// mode is a RepeatUnit or recurrenceCustom.
	mode            *ui.Signal[int]
	interval, count *ui.Signal[float64]
	unit            *ui.Signal[RepeatUnit]
	days            *ui.Signal[[]time.Weekday]
	end             *ui.Signal[RepeatEnd]
	until           *ui.Signal[core.Date]
}

func newRecurrenceForm(rule *ui.Signal[Recurrence], root ui.Element, start func() core.Date) *recurrenceForm {
	e := &recurrenceForm{rule: rule, root: root, start: start, custom: ui.NewSignal(rule.Peek().Interval > 1), mode: ui.NewSignal(0),
		interval: ui.NewSignal(0.0), count: ui.NewSignal(0.0), unit: ui.NewSignal(RepeatNone),
		days: ui.NewSignalFunc([]time.Weekday(nil), slices.Equal[[]time.Weekday]), end: ui.NewSignal(RepeatForever), until: ui.NewSignal(core.Date{})}
	ui.WatchFunc(func() Recurrence {
		r := rule.Get()
		recurrenceCheck(r)
		e.custom.Get()
		return r
	}, func(r, _ Recurrence) { e.show(r) }, nil)
	return e
}

// show gives the controls the parts of r.
func (e *recurrenceForm) show(r Recurrence) {
	mode := int(r.Unit)
	if e.custom.Peek() && r.Unit != RepeatNone {
		mode = recurrenceCustom
	}
	e.mode.Set(mode)
	e.interval.Set(float64(r.Interval))
	e.count.Set(float64(r.Count))
	e.unit.Set(r.Unit)
	e.days.Set(slices.Clone(r.Weekdays))
	e.end.Set(r.End)
	e.until.Set(r.Until)
}

// edit applies a change of the user to the rule.
func (e *recurrenceForm) edit(change func(r *Recurrence)) {
	r := e.rule.Peek()
	before := recurrenceKey(r)
	r.Weekdays = slices.Clone(r.Weekdays)
	change(&r)
	if after := recurrenceKey(r); after != before {
		slog.Debug("mujica: recurrence_editor change", "rule", after)
		e.rule.Set(r)
		e.root.SetChanged()
	}
}

// repeat makes the choice of a unit or a custom rule.
func (e *recurrenceForm) repeat() {
	var modes []input.SelectOption[int]
	for i, key := range []string{"none", "daily", "weekly", "monthly", "yearly", "custom"} {
		modes = append(modes, input.SelectOption[int]{Value: i, Label: core.Msg("recurrence_editor." + key)})
	}
	input.Select(e.mode, modes, input.SelectOptions{Label: core.Msg("recurrence_editor.repeat")}).OnChange(func() {
		mode := e.mode.Peek()
		e.custom.Set(mode == recurrenceCustom)
		e.edit(func(r *Recurrence) {
			switch mode {
			case recurrenceCustom:
				r.Unit, r.Interval = max(r.Unit, RepeatDaily), max(r.Interval, 2)
			case int(RepeatNone):
				*r = Recurrence{}
			default:
				r.Unit, r.Interval = RepeatUnit(mode), 1
			}
			if start := e.start(); r.Unit == RepeatWeekly && len(r.Weekdays) == 0 && !start.IsZero() {
				r.Weekdays = []time.Weekday{start.Weekday()}
			}
		})
	})
}

// number makes a field for a whole number from 1 to 999.
func (e *recurrenceForm) number(value *ui.Signal[float64], key string, set func(r *Recurrence, n int)) {
	ui.Box().Style(s.Width(core.Density().ControlHeight() * 4)).Children(func() {
		field, _ := input.NumberInput(value, input.NumberInputOptions{Min: 1, Max: 999, Label: core.Msg(key)})
		field.OnChange(func() { e.edit(func(r *Recurrence) { set(r, int(value.Peek())) }) })
	})
}

// every makes the interval and unit of a custom rule.
func (e *recurrenceForm) every() {
	ui.Row().Style(s.Gap(core.Density().Unit()*2), s.Align(s.Center)).Children(func() {
		ui.Text(core.Msg("recurrence_editor.every"))
		e.number(e.interval, "recurrence_editor.interval", func(r *Recurrence, n int) { r.Interval = n })
		var units []input.SelectOption[RepeatUnit]
		for u := RepeatDaily; u <= RepeatYearly; u++ {
			units = append(units, input.SelectOption[RepeatUnit]{Value: u, Label: core.Msg(recurrenceUnitKeys[u])})
		}
		input.Select(e.unit, units, input.SelectOptions{Label: core.Msg("recurrence_editor.unit")}).
			OnChange(func() { e.edit(func(r *Recurrence) { r.Unit = e.unit.Peek() }) })
	})
}

// weekdays makes the days of a weekly rule.
func (e *recurrenceForm) weekdays(from WeekStart) {
	first := CalendarFirstWeekday(from)
	var items []input.ToggleItem[time.Weekday]
	for i := range 7 {
		wd := time.Weekday((int(first) + i) % 7)
		items = append(items, input.ToggleItem[time.Weekday]{Value: wd, Label: core.Msg(fmt.Sprintf("calendar.weekday_%d", wd)),
			Name: core.Msg(fmt.Sprintf("calendar.weekday_long_%d", wd))})
	}
	input.ToggleGroup(e.days, items, input.ToggleGroupOptions{Multiple: true, AllowEmpty: true, Label: core.Msg("recurrence_editor.on_days")}).
		OnChange(func() { e.edit(func(r *Recurrence) { r.Weekdays = slices.Clone(e.days.Peek()) }) })
}

// ends makes the choice of when the rule stops.
func (e *recurrenceForm) ends() {
	ends := []input.RadioItem[RepeatEnd]{{Value: RepeatForever, Label: core.Msg("recurrence_editor.forever")},
		{Value: RepeatCount, Label: core.Msg("recurrence_editor.after")}, {Value: RepeatUntil, Label: core.Msg("recurrence_editor.until")}}
	ui.Row().Style(s.Gap(core.Density().Unit()*3), s.Align(s.Center), s.Wrap(true)).Children(func() {
		input.RadioGroup(e.end, ends, input.RadioGroupOptions{Horizontal: true, Label: core.Msg("recurrence_editor.ends")}).OnChange(func() {
			e.edit(func(r *Recurrence) {
				r.End = e.end.Peek()
				if r.End == RepeatCount && r.Count == 0 {
					r.Count = 10
				}
				if start := e.start(); r.End == RepeatUntil && r.Until.IsZero() && !start.IsZero() {
					r.Until = start.AddMonths(1)
				}
			})
		})
		ui.Show(func() bool { return e.rule.Get().End == RepeatCount }, func() {
			e.number(e.count, "recurrence_editor.count", func(r *Recurrence, n int) { r.Count = n })
		})
		ui.Show(func() bool { return e.rule.Get().End == RepeatUntil }, func() {
			field, _ := DatePicker(e.until, DatePickerOptions{Label: core.Msg("recurrence_editor.until_date"), Min: e.start})
			field.OnChange(func() { e.edit(func(r *Recurrence) { r.Until = e.until.Peek() }) })
		})
	})
}

var recurrenceUnitKeys = [...]string{"", "recurrence_editor.days", "recurrence_editor.weeks", "recurrence_editor.months", "recurrence_editor.years"}

func recurrenceKey(r Recurrence) string { return fmt.Sprintf("%v", r) }

// recurrenceCheck panics on rules no editor can show.
func recurrenceCheck(r Recurrence) {
	if r.Unit < RepeatNone || r.Unit > RepeatYearly || r.End < RepeatForever || r.End > RepeatUntil || r.Interval < 0 || r.Count < 0 {
		panic(fmt.Sprintf("mujica: Recurrence %+v is out of range", r))
	}
	if r.Unit != RepeatNone && r.Interval == 0 {
		panic("mujica: Recurrence repeats with Interval 0")
	}
	core.DatetimeCheckDate("Recurrence Until", r.Until)
}

// RecurrenceProblem explains why a rule that begins on start cannot be saved, or returns "".
func RecurrenceProblem(r Recurrence, start core.Date) string {
	switch {
	case r.Unit == RepeatNone:
		return ""
	case r.Unit == RepeatWeekly && len(r.Weekdays) == 0:
		return core.Msg("recurrence_editor.no_days")
	case r.End == RepeatCount && r.Count < 1:
		return core.Msg("recurrence_editor.bad_count")
	case r.End == RepeatUntil && (r.Until.IsZero() || !start.IsZero() && r.Until.Compare(start) < 0):
		return core.Msg("recurrence_editor.bad_until")
	}
	return ""
}

// RecurrenceSummary describes a rule in the window's language.
func RecurrenceSummary(r Recurrence) string {
	if r.Unit == RepeatNone {
		return core.Msg("recurrence_editor.never")
	}
	text := fmt.Sprintf(core.Msg("recurrence_editor.every_n"), r.Interval, core.Msg(recurrenceUnitKeys[r.Unit]))
	if r.Interval == 1 {
		text = core.Msg([]string{"", "recurrence_editor.daily", "recurrence_editor.weekly", "recurrence_editor.monthly", "recurrence_editor.yearly"}[r.Unit])
	}
	if r.Unit == RepeatWeekly && len(r.Weekdays) > 0 {
		var days []string
		for _, wd := range r.Weekdays {
			days = append(days, core.Msg(fmt.Sprintf("calendar.weekday_long_%d", wd)))
		}
		text += fmt.Sprintf(core.Msg("recurrence_editor.on"), strings.Join(days, core.Msg("recurrence_editor.list_sep")))
	}
	switch r.End {
	case RepeatCount:
		text += core.CalendarCount("recurrence_editor.times", r.Count)
	case RepeatUntil:
		text += fmt.Sprintf(core.Msg("recurrence_editor.until_text"), r.Until)
	}
	return text
}
