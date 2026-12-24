package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// DatePickerOptions configure a DatePicker.
type DatePickerOptions struct {
	// Layout follows: the Go time layout typed and shown; nil or empty uses 2006-01-02.
	Layout func() string
	// Min and Max follow and bound the dates accepted; nil or zero leaves a side open.
	Min, Max func() core.Date
	// DisableDate marks single days that cannot be chosen; it may read signals.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked in the calendar; zero uses the window's clock.
	Today core.Date
	// Clearable shows a clear button and accepts empty text as no date.
	Clearable bool
	// Placeholder shows in the empty field; empty uses the built-in copy.
	Placeholder string
	// ReadOnly follows and keeps the text focusable and copyable but blocks edits and the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}

// DatePicker types or picks value; invalid text is kept and reported. in is the text field inside root, for labels and focus.
func DatePicker(value *ui.Signal[core.Date], opts DatePickerOptions) (root, in ui.Element) {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("DatePicker", opts.Label)))
	}
	c, d := ui.Current(), core.Density()
	p := &datePicker{value: value, opts: opts, layout: dateLayout(opts.Layout), readOnly: followed(opts.ReadOnly),
		today: core.DatetimeToday(opts.Today), bounds: dateBounds("DatePicker", opts.Min, opts.Max),
		text: ui.NewSignal(""), problem: ui.NewSignal(""), open: ui.NewSignal(false), cursor: ui.NewSignal(core.Date{})}
	p.enabled = func(x core.Date) bool {
		lo, hi := p.bounds()
		return calendarEnabled(lo, hi, opts.DisableDate)(x)
	}
	p.follow()
	root = ui.Column().Style(s.Width(d.ControlHeight()*7), s.Gap(d.Unit()), s.Align(s.Stretch))
	p.root = root
	off := core.Disabled(root)
	placeholder := cmp.Or(opts.Placeholder, core.Msg("date_picker.placeholder"))
	openKey := func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyDown || ev.Mods != 0 && ev.Mods != ui.Alt || p.open.Peek() || p.readOnly() {
			return false
		}
		p.show()
		return true
	}
	root.Children(func() {
		field := core.DatetimeField(ui.Row(), func() bool { return p.problem.Get() != "" }, p.readOnly).OnKey(openKey)
		field.Children(func() {
			in = ui.TextInputBase(p.text).Placeholder(placeholder).ReadOnly(p.readOnly).OnSubmit(func() {
				if !p.readOnly() {
					p.submit()
				}
			}).Label(cmp.Or(opts.Label, placeholder)).Error(p.problem).
				Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.FontFeatures("tnum")).OnKey(openKey)
			in.OnFocus(func(on bool) {
				if on {
					return
				}
				// Turning off takes the focus too, and must not commit the draft.
				c.Post(func() {
					if root.Valid() && !off() && !p.readOnly() && p.text.Peek() != p.format(value.Peek()) {
						p.submit()
					}
				})
			})
			ui.Show(func() bool { return !p.readOnly() }, func() {
				ui.Show(func() bool { return opts.Clearable && !value.Get().IsZero() }, func() {
					core.IconAction(icons.Must("x"), core.Msg("calendar.clear"), func() { p.commit(core.Date{}, "clear") })
				})
				core.IconAction(icons.Must("calendar"), core.Msg("date_picker.open"), func() {
					if p.open.Peek() {
						p.open.Set(false)
					} else {
						p.show()
					}
				}).Role(ui.RolePopUpButton)
			})
		})
		core.DatetimePopup(field, p.open, p.readOnly, func() {
			calendarMonth(p.cursor, calendarConfig{
				chosen:    func(x core.Date) bool { return x == value.Get() },
				enabled:   p.enabled,
				today:     p.today,
				weekStart: opts.WeekStart,
				autoFocus: true,
				onPick: func(day core.Date) {
					p.commit(day, "calendar")
					p.open.Set(false)
				},
			})
		})
		core.DatetimeError(p.problem)
	})
	return root, in
}

// datePicker is the state of one DatePicker.
type datePicker struct {
	value         *ui.Signal[core.Date]
	opts          DatePickerOptions
	root          ui.Element
	layout        func() string
	readOnly      func() bool
	today         func() core.Date
	bounds        func() (lo, hi core.Date)
	enabled       func(core.Date) bool
	text, problem *ui.Signal[string]
	open          *ui.Signal[bool]
	cursor        *ui.Signal[core.Date]
}

func (p *datePicker) format(d core.Date) string { return dateText(d, p.layout()) }

// follow checks what the app sets and shows it; a draft outlives a new layout.
func (p *datePicker) follow() {
	type shown struct {
		date   core.Date
		layout string
	}
	ui.Watch(func() shown {
		v := p.value.Get()
		core.DatetimeCheckDate("DatePicker value", v)
		p.bounds()
		return shown{v, p.layout()}
	}, func(v, was shown) {
		if v.date != was.date {
			p.problem.Set("")
		} else if p.text.Peek() != dateText(was.date, was.layout) {
			return
		}
		p.text.Set(dateText(v.date, v.layout))
	})
}

// commit writes a date of the user.
func (p *datePicker) commit(to core.Date, how string) {
	if from := p.value.Peek(); to != from {
		slog.Debug("mujica: date_picker change", "from", from, "to", to, "by", how)
		p.value.Set(to)
		p.root.SetChanged()
	}
	// The caller may have answered with another value.
	p.text.Set(p.format(p.value.Peek()))
	p.problem.Set("")
}

// submit commits the typed text or says what is wrong with it.
func (p *datePicker) submit() {
	text := strings.TrimSpace(p.text.Peek())
	if text == "" && p.opts.Clearable {
		p.commit(core.Date{}, "text")
		return
	}
	t, err := time.Parse(p.layout(), text)
	if err != nil {
		p.problem.Set(fmt.Sprintf(core.Msg("date_picker.invalid"), p.format(p.today())))
		slog.Debug("mujica: date_picker invalid", "text", text)
		return
	}
	lo, hi := p.bounds()
	if problem := datePickerProblem(core.DateOf(t), lo, hi, p.enabled, p.layout()); problem != "" {
		p.problem.Set(problem)
		return
	}
	p.commit(core.DateOf(t), "text")
}

// show opens the calendar on the value's month.
func (p *datePicker) show() {
	p.cursor.Set(cmp.Or(p.value.Peek(), p.today()))
	p.open.Set(true)
}

// dateLayout reads a Layout option.
func dateLayout(layout func() string) func() string {
	return func() string { return cmp.Or(followed(layout)(), "2006-01-02") }
}

// dateBounds reads and checks the Min and Max options.
func dateBounds(name string, lo, hi func() core.Date) func() (core.Date, core.Date) {
	return func() (core.Date, core.Date) {
		a, b := followed(lo)(), followed(hi)()
		core.DatetimeCheckBounds(name, a, b)
		return a, b
	}
}

// dateText formats d, or returns "" for none.
func dateText(d core.Date, layout string) string {
	if d.IsZero() {
		return ""
	}
	return d.Format(layout)
}

// datePickerProblem explains why an existing day d cannot be chosen, or returns "".
func datePickerProblem(d, lo, hi core.Date, enabled func(core.Date) bool, layout string) string {
	switch {
	case !lo.IsZero() && d.Compare(lo) < 0:
		return fmt.Sprintf(core.Msg("calendar.before_min"), lo.Format(layout))
	case !hi.IsZero() && d.Compare(hi) > 0:
		return fmt.Sprintf(core.Msg("calendar.after_max"), hi.Format(layout))
	case !enabled(d):
		return fmt.Sprintf(core.Msg("calendar.unavailable"), d.Format(layout))
	}
	return ""
}
