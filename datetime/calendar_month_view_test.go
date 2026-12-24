package datetime

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type monthProbe struct {
	month    *ui.Signal[YearMonth]
	events   []CalendarEvent
	live     *ui.Signal[[]CalendarEvent]
	opts     CalendarMonthViewOptions
	opened   []string
	changes  []CalendarChange
	days     []core.Date
	turns    int
	disabled *ui.Signal[bool]
}

func (p *monthProbe) view() {
	p.opts.OnOpen = func(id string) { p.opened = append(p.opened, id) }
	p.opts.OnEventChange = func(ch CalendarChange) { p.changes = append(p.changes, ch) }
	p.opts.OnDay = func(d core.Date) { p.days = append(p.days, d) }
	CalendarMonthView(p.month, p.live, p.opts).Disabled(p.disabled).OnChange(func() { p.turns++ })
}

func (p *monthProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	if p.month == nil {
		p.month = ui.NewSignal(YearMonth{2026, time.October})
	}
	if p.opts.Location == nil {
		p.opts.Location, p.opts.Today = calTokyo, calendarToday
	}
	p.live, p.disabled = ui.NewSignalFunc(p.events, nil), ui.NewSignal(false)
	return calendarOpen(t, 1000, 900, p.view)
}

func TestCalendarMonthViewOverflowAndPopover(t *testing.T) {
	p := &monthProbe{}
	for i := range 5 {
		p.events = append(p.events, calEvent(fmt.Sprint(i), 14, 8+2*i, 0, 60))
	}
	tt := p.tester(t)
	if !tt.HasText("+2") || tt.HasText("Event 3") {
		t.Fatalf("3 rows then +2 expected: %v", tt.Texts())
	}
	_ = tt.Click("2 more events")
	if !tt.HasText("Event 4") {
		t.Fatal("+N should list the hidden events")
	}
	_ = tt.Click("Event 4, 16:00 – 17:00")
	if len(p.opened) != 1 || p.opened[0] != "4" {
		t.Fatalf("opened %v", p.opened)
	}
}

func TestCalendarMonthViewOverlapSideBySide(t *testing.T) {
	p := &monthProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 120), calEvent("b", 14, 10, 0, 60), calEvent("c", 14, 15, 0, 60)}}
	tt := p.tester(t)
	a, _ := tt.Find("Event a, 09:00 – 11:00")
	b, _ := tt.Find("Event b, 10:00 – 11:00")
	cc, _ := tt.Find("Event c, 15:00 – 16:00")
	if a.Y != b.Y || b.X <= a.X || cc.Y <= a.Y {
		t.Fatalf("overlapping events should share a row: %v %v %v", a, b, cc)
	}
}

func TestCalendarMonthViewDragAndKeys(t *testing.T) {
	p := &monthProbe{events: []CalendarEvent{calEvent("a", 14, 9, 30, 60)}}
	tt := p.tester(t)
	chip, _ := tt.Find("Event a, 09:30 – 10:30")
	target, _ := tt.Find(datetimeTestLabel(oct(16)))
	tt.Press(ui.Point{X: chip.X + 10, Y: chip.Y + 5}, 0)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		tt.MoveTo(ui.Point{X: chip.X + 10 + (target.X+20-chip.X-10)*f, Y: chip.Y + 5 + (target.Y+40-chip.Y-5)*f})
	}
	tt.Release(ui.Point{X: target.X + 20, Y: target.Y + 40})
	want := time.Date(2026, time.October, 16, 9, 30, 0, 0, calTokyo)
	if len(p.changes) != 1 || !p.changes[0].Start.Equal(want) || p.changes[0].End.Sub(p.changes[0].Start) != time.Hour {
		t.Fatalf("drop gave %+v", p.changes)
	}
	_ = tt.Click("Event a, 09:30 – 10:30")
	tt.Key(ui.Alt, ui.KeyDown)
	if len(p.changes) != 2 || !p.changes[1].Start.Equal(time.Date(2026, time.October, 21, 9, 30, 0, 0, calTokyo)) {
		t.Fatalf("Alt+Down gave %+v", p.changes)
	}
}

func TestCalendarMonthViewDSTGapReported(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	ev := CalendarEvent{ID: "g", Title: "Early", Start: time.Date(2026, time.March, 7, 2, 30, 0, 0, ny)}
	ev.End = ev.Start.Add(time.Hour)
	p := &monthProbe{month: ui.NewSignal(YearMonth{2026, time.March}), events: []CalendarEvent{ev}}
	p.opts.Location, p.opts.Today = ny, core.Date{Year: 2026, Month: time.March, Day: 1}
	tt := p.tester(t)
	_ = tt.Click("Early, 02:30 – 03:30")
	tt.Key(ui.Alt, ui.KeyRight)
	if len(p.changes) != 0 || !tt.HasText("2026-03-08 02:30 does not exist in America/New_York") {
		t.Fatalf("gap not reported: %v", tt.Texts())
	}
}

func TestCalendarMonthViewNavigationDayAndDisabled(t *testing.T) {
	p := &monthProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60)}}
	tt := p.tester(t)
	_ = tt.Click(datetimeTestLabel(oct(20)))
	_ = tt.Click("Next month")
	if p.turns != 1 || len(p.days) != 1 || p.days[0] != oct(20) || p.month.Peek() != (YearMonth{2026, time.November}) {
		t.Fatalf("day %v month %v", p.days, p.month.Peek())
	}
	p.month.Set(YearMonth{2026, time.October})
	p.disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Next month")
	_ = tt.Click("Event a, 09:00 – 10:00")
	tt.Key(ui.Alt, ui.KeyRight)
	if p.month.Peek() != (YearMonth{2026, time.October}) || len(p.opened) != 0 || len(p.changes) != 0 {
		t.Fatal("disabled view reacted")
	}
}

func TestCalendarMonthViewLargeDataAndInvalid(t *testing.T) {
	p := &monthProbe{}
	base := time.Date(2000, 1, 1, 9, 0, 0, 0, calTokyo)
	for i := range 100000 {
		s := base.Add(time.Duration(i) * 3 * time.Hour)
		p.events = append(p.events, CalendarEvent{ID: fmt.Sprint(i), Title: "E", Start: s, End: s.Add(time.Hour)})
	}
	tt := p.tester(t)
	if n := len(tt.Texts()); n > 800 {
		t.Fatalf("built %d labels for one month", n)
	}
	view := func(q *monthProbe) func() {
		return func() {
			q.month, q.live, q.disabled = ui.NewSignal(YearMonth{2026, time.October}), ui.NewSignalFunc(q.events, nil), ui.NewSignal(false)
			q.opts.Location = calTokyo
			q.view()
		}
	}
	calendarPanics(t, `mujica: CalendarMonthView event "x" ends before it starts`, view(&monthProbe{events: []CalendarEvent{{ID: "x", Start: base, End: base}}}))
	calendarPanics(t, "mujica: CalendarMonthView event without ID", view(&monthProbe{events: []CalendarEvent{{Start: base, End: base.Add(1)}}}))
	calendarPanics(t, "mujica: CalendarMonthView MaxPerDay is negative", view(&monthProbe{opts: CalendarMonthViewOptions{MaxPerDay: -1}}))
	twin := calEvent("x", 14, 9, 0, 60)
	calendarPanics(t, "mujica: CalendarMonthView duplicate key x (keys must be unique)", view(&monthProbe{events: []CalendarEvent{twin, twin}}))
	calendarPanics(t, "mujica: CalendarMonthView needs a Location", func() {
		CalendarMonthView(ui.NewSignal(YearMonth{2026, time.October}), []CalendarEvent(nil), CalendarMonthViewOptions{})
	})
	calendarPanics(t, "mujica: CalendarMonthView month  is not valid", func() {
		CalendarMonthView(ui.NewSignal(YearMonth{}), []CalendarEvent(nil), CalendarMonthViewOptions{Location: calTokyo})
	})
}

func TestCalendarMonthViewFollowsEventsAndMonth(t *testing.T) {
	p := &monthProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60)}}
	tt := p.tester(t)
	calendarClick(t, tt, "Event a, 09:00 – 10:00")
	moved := calEvent("a", 14, 11, 0, 60)
	p.live.Set([]CalendarEvent{moved, calEvent("b", 14, 8, 0, 30)})
	if tt.Frame(); !tt.HasText("Event b, 08:00 – 08:30") || !tt.Focused("Event a, 11:00 – 12:00") {
		t.Fatalf("a new list should show and leave the focus: %v", tt.Texts())
	}
	p.month.Set(YearMonth{2027, time.March})
	if tt.Frame(); !tt.HasText("March 2027") || tt.HasText("Event a") || p.turns != 0 {
		t.Fatalf("a month set from outside: %v, %d changes", tt.Texts()[:3], p.turns)
	}
}

func TestCalendarMonthViewDisablingClosesOverflow(t *testing.T) {
	p := &monthProbe{}
	for i := range 6 {
		p.events = append(p.events, calEvent(strconv.Itoa(i), 14, 8+2*i, 0, 60))
	}
	tt := p.tester(t)
	calendarClick(t, tt, "+3")
	if !tt.HasText("Event 5") {
		t.Fatalf("setup: the overflow should be open: %v", tt.Texts())
	}
	p.disabled.Set(true)
	tt.Frame()
	if tt.Advance(time.Second); tt.HasText("Event 5") {
		t.Fatal("disabling the view should close the overflow")
	}
	p.disabled.Set(false)
	if tt.Frame(); tt.HasText("Event 5") {
		t.Fatal("the overflow should stay closed")
	}
}

func TestCalendarMonthViewVersionReadsEventsAgain(t *testing.T) {
	events, version := []CalendarEvent{calEvent("a", 14, 9, 0, 60)}, ui.NewSignal(0)
	tt := calendarOpen(t, 1000, 900, func() {
		CalendarMonthView(ui.NewSignal(YearMonth{2026, time.October}), events, CalendarMonthViewOptions{Location: calTokyo, Today: calendarToday, Version: version.Get})
	})
	events[0].Title = "Renamed"
	version.Set(1)
	if tt.Frame(); !tt.HasText("Renamed") || tt.HasText("Event a") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestCalendarMonthViewSnapshot(t *testing.T) {
	m := ui.NewSignal(YearMonth{2026, time.October})
	evs := []CalendarEvent{calEvent("1", 6, 9, 0, 60), calEvent("2", 14, 9, 0, 120), calEvent("3", 14, 10, 0, 30),
		calEvent("4", 14, 13, 0, 30), calEvent("5", 14, 15, 0, 30), calEvent("6", 14, 17, 0, 30), calEvent("7", 22, 18, 0, 60)}
	evs[1].Color, evs[2].Color, evs[6].Color = EventInfo, EventSuccess, EventWarning
	snapshot(t, "calendar_month_view", 900, 860, calendarPage(func() {
		CalendarMonthView(m, evs, CalendarMonthViewOptions{Location: calTokyo, Today: calendarToday})
	}))
}
