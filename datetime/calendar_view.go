package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// calendarView is what the month, week and day views share: their events and what the user does with them.
type calendarView struct {
	calendarSource
	loc    *time.Location
	hour12 bool
	// problem is why the last gesture changed nothing.
	problem  *ui.Signal[string]
	log      func(CalendarChange)
	onOpen   func(id string)
	onDay    func(core.Date)
	onChange func(CalendarChange)
}

// monthDrag is the event id a month view chip drags.
type monthDrag string

func (v *calendarView) open(id string) {
	if v.onOpen != nil {
		v.onOpen(id)
	}
}

func (v *calendarView) choose(day core.Date) {
	if v.onDay != nil {
		v.onDay(day)
	}
}

// apply reports a change, or shows the problem that prevents it.
func (v *calendarView) apply(ch CalendarChange, problem string) {
	v.problem.Set(problem)
	if problem != "" {
		return
	}
	v.log(ch)
	if v.onChange != nil {
		v.onChange(ch)
	}
}

// drop moves the event of an id to day.
func (v *calendarView) drop(id monthDrag, day core.Date) {
	if ev, ok := v.find(string(id)); ok {
		v.apply(eventShift(ev, monthDays(ev.Start.In(v.loc), day), v.loc))
	}
}

// chip is a draggable chip; Alt+arrows move it.
func (v *calendarView) chip(id string, ev func() CalendarEvent) ui.Element {
	chip := eventChip(ev, func() { v.open(id) }, v.loc, func() bool { return true }, EventChipOptions{Hour12: v.hour12})
	return chip.Style(s.Grow(1), s.Basis(0), s.MinWidth(theme.MinHitSize)).Drag(monthDrag(id)).OnKey(func(k ui.KeyEvent) bool {
		days, ok := map[ui.Key]int{ui.KeyLeft: -1, ui.KeyRight: 1, ui.KeyUp: -7, ui.KeyDown: 7}[k.Key]
		if !ok || k.Mods != ui.Alt {
			return false
		}
		v.apply(eventShift(ev(), days, v.loc))
		return true
	})
}

// calendarViewHeader is the title row with previous and next buttons.
func calendarViewHeader(title func() string, prev, next string, step func(dir int)) {
	ui.Row().Style(s.Align(s.Center), s.Gap(core.Density().Unit())).Children(func() {
		core.IconAction(icons.Must("chevron-left"), prev, func() { step(-1) })
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(core.Tokens().Text), s.Grow(1), s.TextAlign(s.Center))
		core.IconAction(icons.Must("chevron-right"), next, func() { step(1) })
	})
}

// calendarLabel names a view: as the caller says, else by its title.
func calendarLabel(label string, title func() string) func() string {
	if label == "" {
		return title
	}
	return func() string { return label }
}

// monthDays counts calendar days from t's day to day.
func monthDays(t time.Time, day core.Date) int {
	return int(day.Civil().Sub(core.DateOf(t).Civil()).Hours() / 24)
}
