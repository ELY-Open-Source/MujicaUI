package datetime

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TimeOfDay is a wall-clock time with no date and no location.
type TimeOfDay struct {
	Hour, Minute, Second int
}

// Valid reports whether t is a time between 00:00:00 and 23:59:59.
func (t TimeOfDay) Valid() bool {
	return t.Hour >= 0 && t.Hour < 24 && t.Minute >= 0 && t.Minute < 60 && t.Second >= 0 && t.Second < 60
}

// String formats t as 15:04:05.
func (t TimeOfDay) String() string { return fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second) }

// Compare returns -1, 0 or 1 as t is before, equal to or after o.
func (t TimeOfDay) Compare(o TimeOfDay) int {
	a, b := t.seconds(), o.seconds()
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func (t TimeOfDay) seconds() int { return t.Hour*3600 + t.Minute*60 + t.Second }

// TimePickerOptions configure a TimePicker; all but ReadOnly is read once.
type TimePickerOptions struct {
	// Seconds shows and edits the seconds.
	Seconds bool
	// Hour12 shows a 12-hour clock with AM and PM.
	Hour12 bool
	// MinuteStep and SecondStep must divide 60; zero means 1.
	MinuteStep, SecondStep int
	// Min and Max bound the time; a zero Max means 23:59:59.
	Min, Max TimeOfDay
	// ReadOnly follows and keeps the segments focusable and copyable but blocks edits and the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}

// TimePicker edits value in segments or a popup.
func TimePicker(value *ui.Signal[TimeOfDay], opts TimePickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("TimePicker", opts.Label)))
	}
	cfg := timePickerConfig("TimePicker", opts)
	draft := ui.NewSignal(value.Peek())
	ui.Watch(func() TimeOfDay {
		v := value.Get()
		if !v.Valid() {
			panic(fmt.Sprintf("mujica: TimePicker value %v is not a time of day", v))
		}
		return v
	}, func(v, _ TimeOfDay) { draft.Set(v) })
	editor := newTimeEditor(draft, cfg)
	problem := func() string {
		if bad := editor.bad(); bad != "" {
			return bad
		}
		return timePickerProblem(draft.Get(), cfg)
	}
	root := ui.Column().Style(s.Gap(core.Density().Unit()), s.Align(s.Start))
	return root.Children(func() {
		editor.show(problem, func() {
			from, to := value.Peek(), draft.Peek()
			if to == from || problem() != "" {
				return
			}
			slog.Debug("mujica: time_picker change", "from", from, "to", to)
			value.Set(to)
			root.SetChanged()
			// The caller may answer with another value.
			draft.Set(value.Peek())
		})
		core.DatetimeError(problem)
	})
}

// pickerTitle names a component and its label in a panic.
func pickerTitle(component, label string) string {
	if label == "" {
		return component
	}
	return fmt.Sprintf("%s %q", component, label)
}

// followed reads an option; nil is the zero.
func followed[T any](option func() T) func() T {
	if option == nil {
		return func() (zero T) { return zero }
	}
	return option
}

// timeConfig is the resolved behavior of a time editor.
type timeConfig struct {
	seconds, hour12        bool
	minuteStep, secondStep int
	min, max               TimeOfDay
	label                  string
	readOnly               func() bool
}

// timePickerConfig checks opts and fills in defaults.
func timePickerConfig(name string, opts TimePickerOptions) timeConfig {
	cfg := timeConfig{seconds: opts.Seconds, hour12: opts.Hour12, minuteStep: max(opts.MinuteStep, 1),
		secondStep: max(opts.SecondStep, 1), min: opts.Min, max: opts.Max, label: opts.Label, readOnly: followed(opts.ReadOnly)}
	for _, step := range []int{opts.MinuteStep, opts.SecondStep} {
		if step < 0 || step > 0 && 60%step != 0 {
			panic(fmt.Sprintf("mujica: %s step %d does not divide 60", name, step))
		}
	}
	if cfg.max == (TimeOfDay{}) {
		cfg.max = TimeOfDay{23, 59, 59}
	}
	if !cfg.min.Valid() || !cfg.max.Valid() || cfg.min.Compare(cfg.max) > 0 {
		panic(fmt.Sprintf("mujica: %s range %v..%v is not valid", name, cfg.min, cfg.max))
	}
	return cfg
}

// timePickerProblem explains why t cannot be written, or returns "".
func timePickerProblem(t TimeOfDay, cfg timeConfig) string {
	switch {
	case t.Minute%cfg.minuteStep != 0:
		return fmt.Sprintf(core.Msg("time_picker.minute_step"), cfg.minuteStep)
	case cfg.seconds && t.Second%cfg.secondStep != 0:
		return fmt.Sprintf(core.Msg("time_picker.second_step"), cfg.secondStep)
	case t.Compare(cfg.min) < 0 || t.Compare(cfg.max) > 0:
		return fmt.Sprintf(core.Msg("time_picker.out_of_range"), timeText(cfg.min, cfg), timeText(cfg.max, cfg))
	}
	return ""
}

// timeText formats t for messages, honoring the 12-hour clock and seconds.
func timeText(t TimeOfDay, cfg timeConfig) string {
	text := fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
	if cfg.hour12 {
		text = fmt.Sprintf("%d:%02d", timeHour12(t.Hour), t.Minute)
	}
	if cfg.seconds {
		text += fmt.Sprintf(":%02d", t.Second)
	}
	if cfg.hour12 {
		text = fmt.Sprintf(core.Msg("time_picker.with_period"), text, timePeriod(t.Hour))
	}
	return text
}

func timeHour12(h int) int {
	if h%12 == 0 {
		return 12
	}
	return h % 12
}

func timePeriod(h int) string {
	if h < 12 {
		return core.Msg("time_picker.am")
	}
	return core.Msg("time_picker.pm")
}

// timePart is one segment of a time editor.
type timePart int

const (
	timeHourPart timePart = iota
	timeMinutePart
	timeSecondPart
	timePeriodPart
)

var timePartNames = [...]string{"time_picker.hours", "time_picker.minutes", "time_picker.seconds", "time_picker.period"}

func timeParts(cfg timeConfig) []timePart {
	parts := []timePart{timeHourPart, timeMinutePart}
	if cfg.seconds {
		parts = append(parts, timeSecondPart)
	}
	if cfg.hour12 {
		parts = append(parts, timePeriodPart)
	}
	return parts
}

// timeBad is a segment's invalid typed text and the value it was typed over.
type timeBad struct {
	text  string
	value int
}

// timeEditor is the segments and the popup that edit draft.
type timeEditor struct {
	draft *ui.Signal[TimeOfDay]
	cfg   timeConfig
	// bads holds each part's invalid entry.
	bads    [len(timePartNames)]*ui.Signal[timeBad]
	problem func() string
	// onEdit runs after each entry of the user, an invalid one too.
	onEdit func()
}

func newTimeEditor(draft *ui.Signal[TimeOfDay], cfg timeConfig) *timeEditor {
	e := &timeEditor{draft: draft, cfg: cfg}
	for i := range e.bads {
		e.bads[i] = ui.NewSignal(timeBad{})
	}
	ui.Watch(draft.Get, func(t, _ TimeOfDay) {
		for i, bad := range e.bads {
			if b := bad.Peek(); b.text != "" && b.value != timePartValue(t, timePart(i), cfg) {
				bad.Set(timeBad{})
			}
		}
	})
	return e
}

// bad explains the first invalid entry, or returns "".
func (e *timeEditor) bad() string {
	for _, part := range timeParts(e.cfg) {
		if e.bads[part].Get().text != "" {
			lo, hi := timeLimits(part, e.cfg)
			return fmt.Sprintf(core.Msg("time_picker.part_range"), core.Msg(timePartNames[part]), lo, hi)
		}
	}
	return ""
}

// set takes a valid entry in part.
func (e *timeEditor) set(part timePart, t TimeOfDay) {
	e.bads[part].Set(timeBad{})
	e.draft.Set(t)
	e.onEdit()
}

// show makes the field and its popup; problem follows and marks them invalid.
func (e *timeEditor) show(problem func() string, onEdit func()) ui.Element {
	e.problem, e.onEdit = problem, onEdit
	c, k, d, cfg := ui.Current(), core.Tokens(), core.Density(), e.cfg
	open := ui.NewSignal(false)
	field := core.DatetimeField(ui.Row(), func() bool { return problem() != "" }, cfg.readOnly).Style(s.Gap(d.Unit() * 2))
	field.Children(func() {
		group := ui.Row().Style(s.Align(s.Center), s.Gap(d.Unit()*1.5)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(cfg.label).
			OnShortcut(ui.Cmd, ui.KeyC, func() { c.WriteClipboard(timeText(e.draft.Peek(), cfg)) })
		group.Children(func() {
			parts := timeParts(cfg)
			segs := make([]ui.Element, len(parts))
			for i, part := range parts {
				if part == timePeriodPart {
					ui.Box().Style(s.Width(d.Unit()))
				} else if i > 0 {
					ui.Text(":").Style(s.TextColor(k.TextMuted)).Role(ui.RoleNone)
				}
				segs[i] = e.segment(part, func() {
					if i+1 < len(segs) {
						segs[i+1].Focus()
					}
				})
			}
		})
		ui.Show(func() bool { return !cfg.readOnly() }, func() {
			core.IconAction(icons.Must("clock"), core.Msg("time_picker.open"), func() { open.Set(!open.Peek()) }).Role(ui.RolePopUpButton)
		})
	})
	field.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != ui.Alt || ev.Key != ui.KeyDown || open.Peek() || cfg.readOnly() {
			return false
		}
		open.Set(true)
		return true
	})
	core.DatetimePopup(field, open, cfg.readOnly, e.columns)
	return field
}

// timeLimits returns the lowest and highest value a segment accepts.
func timeLimits(part timePart, cfg timeConfig) (lo, hi int) {
	switch {
	case part != timeHourPart:
		return 0, 59
	case cfg.hour12:
		return 1, 12
	}
	return 0, 23
}

// segment makes the segment of part; done runs after a complete valid entry.
func (e *timeEditor) segment(part timePart, done func()) ui.Element {
	k, cfg, bad := core.Tokens(), e.cfg, e.bads[part]
	name := core.Msg(timePartNames[part])
	if cfg.label != "" {
		name = cfg.label + ": " + name
	}
	lo, hi := timeLimits(part, cfg)
	text := func() string {
		if b := bad.Get(); b.text != "" {
			return b.text
		}
		return timePartText(e.draft.Get(), part, cfg)
	}
	typed := ""
	seg := ui.Box().Focusable().Role(ui.RoleStepper).Label(name).
		Description(func() string { return timeSegmentDescription(part, text(), lo, hi) }).Error(e.problem).
		OnFocus(func(bool) { typed = "" }).
		OnKey(func(ev ui.KeyEvent) bool { return e.key(part, ev, &typed, done) })
	seg.Style(s.Padding(0, core.Density().Unit()), s.Radius(theme.ControlRadius), s.MinWidth(theme.BodySize*1.6), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			switch {
			case bad.Get().text != "":
				return s.TextColor(k.Danger)
			case seg.Focused() && !cfg.readOnly():
				return s.Of(s.Background(k.Accent), s.TextColor(k.OnAccent))
			case seg.Focused():
				return s.Of(s.Background(k.Selection), s.TextColor(k.Text))
			}
			return s.Of(s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)))
		}))
	return seg.Children(func() { ui.Text(text).Style(s.FontFeatures("tnum"), s.SingleLine(true)) })
}

// key edits part with a key; typed holds the digits of an entry begun.
func (e *timeEditor) key(part timePart, ev ui.KeyEvent, typed *string, done func()) bool {
	if ev.Mods != 0 || e.cfg.readOnly() {
		return false
	}
	t := e.draft.Peek()
	switch n := int(ev.Key - ui.Key0); {
	case ev.Key == ui.KeyUp:
		e.set(part, timeStepPart(t, part, e.cfg, 1))
	case ev.Key == ui.KeyDown:
		e.set(part, timeStepPart(t, part, e.cfg, -1))
	case part == timePeriodPart:
		if ev.Key != ui.KeyA && ev.Key != ui.KeyP {
			return false
		}
		if (ev.Key == ui.KeyA) == (t.Hour >= 12) {
			e.set(part, timeStepPart(t, part, e.cfg, 1))
		}
	case ev.Key >= ui.Key0 && n < 10:
		lo, hi := timeLimits(part, e.cfg)
		v, ok, complete := timeType(typed, n, lo, hi)
		switch {
		case ok:
			e.set(part, timeWithPart(t, part, v, e.cfg))
			if complete {
				done()
			}
		case complete:
			e.bads[part].Set(timeBad{fmt.Sprintf("%02d", v), timePartValue(t, part, e.cfg)})
			slog.Debug("mujica: time_picker invalid segment", "part", int(part), "typed", v)
			e.onEdit()
		}
	default:
		return false
	}
	return true
}

// timePartText is the text of a segment.
func timePartText(t TimeOfDay, part timePart, cfg timeConfig) string {
	switch {
	case part == timePeriodPart:
		return timePeriod(t.Hour)
	case part == timeHourPart && cfg.hour12:
		return fmt.Sprintf("%2d", timeHour12(t.Hour))
	}
	return fmt.Sprintf("%02d", timePartValue(t, part, cfg))
}

// timeSegmentDescription gives assistive technology a segment's value and range.
func timeSegmentDescription(part timePart, text string, lo, hi int) string {
	if part == timePeriodPart {
		return text
	}
	return fmt.Sprintf(core.Msg("time_picker.segment"), strings.TrimSpace(text), lo, hi)
}

// timePartValue is the value a segment shows, so other segments' edits keep its error.
func timePartValue(t TimeOfDay, part timePart, cfg timeConfig) int {
	switch part {
	case timeHourPart:
		if cfg.hour12 {
			return timeHour12(t.Hour)
		}
		return t.Hour
	case timeMinutePart:
		return t.Minute
	case timeSecondPart:
		return t.Second
	}
	return t.Hour / 12
}

// timeStepPart steps one segment of t by dir, wrapping round its cycle.
func timeStepPart(t TimeOfDay, part timePart, cfg timeConfig, dir int) TimeOfDay {
	switch part {
	case timeHourPart:
		t.Hour = (t.Hour + dir + 24) % 24
	case timeMinutePart:
		t.Minute = timeStep(t.Minute, cfg.minuteStep, dir)
	case timeSecondPart:
		t.Second = timeStep(t.Second, cfg.secondStep, dir)
	case timePeriodPart:
		t.Hour = (t.Hour + 12) % 24
	}
	return t
}

// timeWithPart sets one segment of t to v, keeping the period on a 12-hour clock.
func timeWithPart(t TimeOfDay, part timePart, v int, cfg timeConfig) TimeOfDay {
	switch part {
	case timeHourPart:
		if cfg.hour12 {
			v = v%12 + t.Hour/12*12
		}
		t.Hour = v
	case timeMinutePart:
		t.Minute = v
	case timeSecondPart:
		t.Second = v
	}
	return t
}

// timeStep moves v to the next multiple of step in dir, wrapping within an hour.
func timeStep(v, step, dir int) int {
	if dir > 0 {
		return (v/step*step + step) % 60
	}
	if v%step != 0 {
		return v / step * step
	}
	return (v - step + 60) % 60
}

// timeType appends digit n; reports value, validity and completion.
func timeType(typed *string, n, lo, hi int) (v int, ok, complete bool) {
	s := *typed + strconv.Itoa(n)
	if len(s) > 2 {
		s = strconv.Itoa(n)
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	complete = len(s) == 2 || v*10 > hi
	if complete {
		s = ""
	}
	*typed = s
	return v, v >= lo && v <= hi, complete
}
