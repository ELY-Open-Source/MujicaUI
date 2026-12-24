package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type weekProbe struct {
	week     *ui.Signal[core.Date]
	events   []CalendarEvent
	live     *ui.Signal[[]CalendarEvent]
	opts     CalendarWeekViewOptions
	changes  []CalendarChange
	opened   []string
	days     []core.Date
	turns    int
	disabled bool
}

func (p *weekProbe) view() {
	p.opts.Location, p.opts.Today = calTokyo, calendarToday
	p.opts.Now = time.Date(2026, time.October, 14, 10, 30, 0, 0, calTokyo)
	p.opts.OnOpen = func(id string) { p.opened = append(p.opened, id) }
	p.opts.OnEventChange = func(ch CalendarChange) { p.changes = append(p.changes, ch) }
	p.opts.OnDay = func(d core.Date) { p.days = append(p.days, d) }
	p.week, p.live = ui.NewSignal(oct(14)), ui.NewSignalFunc(p.events, nil)
	CalendarWeekView(p.week, p.live, p.opts).Disabled(p.disabled).OnChange(func() { p.turns++ })
}

func (p *weekProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	return calendarOpen(t, 1100, 900, p.view)
}

func calDrag(tt *ui.Tester, x0, y0, x1, y1 float32) {
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*f, Y: y0 + (y1-y0)*f})
	}
	tt.Release(ui.Point{X: x1, Y: y1})
}

func calAt(t *testing.T, h, m int, day int) time.Time {
	t.Helper()
	return time.Date(2026, time.October, day, h, m, 0, 0, calTokyo)
}

func TestCalendarWeekViewDragCreateAndKeyboardCreate(t *testing.T) {
	p := &weekProbe{}
	tt := p.tester(t)
	col, ok := tt.Find("Schedule, " + datetimeTestLabel(oct(15)))
	if !ok {
		t.Fatal("no column")
	}
	hourH := float32(72)
	// Drag 9:00 to 10:30; Find gives the whole column, scrolled to 8:00.
	y9 := col.Y + 9*hourH + 5
	calDrag(tt, col.X+20, y9, col.X+20, y9+hourH*1.5)
	if len(p.changes) != 1 || p.changes[0].Kind != CalendarCreate || !p.changes[0].Start.Equal(calAt(t, 9, 0, 15)) || !p.changes[0].End.Equal(calAt(t, 11, 0, 15)) {
		t.Fatalf("drag create %+v", p.changes)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.changes) != 2 || !p.changes[1].Start.Equal(calAt(t, 9, 30, 15)) || !p.changes[1].End.Equal(calAt(t, 10, 0, 15)) {
		t.Fatalf("keyboard create %+v", p.changes)
	}
}

func TestCalendarWeekViewMoveResizeAndOverlap(t *testing.T) {
	p := &weekProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60), calEvent("b", 14, 9, 30, 60)}}
	tt := p.tester(t)
	a, _ := tt.Find("Event a, 09:00 – 10:00")
	b, _ := tt.Find("Event b, 09:30 – 10:30")
	if b.X <= a.X || b.X-a.X < a.W/2 || b.Y <= a.Y {
		t.Fatalf("overlapping events should sit side by side: %v %v", a, b)
	}
	calDrag(tt, a.X+10, a.Y+20, a.X+10, a.Y+20+72)
	if len(p.changes) != 1 || p.changes[0].Kind != CalendarMove || !p.changes[0].Start.Equal(calAt(t, 10, 0, 14)) || !p.changes[0].End.Equal(calAt(t, 11, 0, 14)) {
		t.Fatalf("move %+v", p.changes)
	}
	h, _ := tt.Find("Resize Event b")
	calDrag(tt, h.X+10, h.Y+3, h.X+10, h.Y+3+36)
	if len(p.changes) != 2 || p.changes[1].Kind != CalendarResize || !p.changes[1].End.Equal(calAt(t, 11, 0, 14)) {
		t.Fatalf("resize %+v", p.changes)
	}
	_ = tt.Click("Event a, 09:00 – 10:00")
	if len(p.opened) != 1 {
		t.Fatalf("click should open: %v", p.opened)
	}
	tt.Key(ui.Alt, ui.KeyRight)
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Key(ui.Alt|ui.Shift, ui.KeyUp)
	if len(p.changes) != 5 || !p.changes[2].Start.Equal(calAt(t, 9, 0, 15)) || !p.changes[3].Start.Equal(calAt(t, 9, 30, 14)) ||
		!p.changes[4].End.Equal(calAt(t, 9, 30, 14)) {
		t.Fatalf("keyboard changes %+v", p.changes[2:])
	}
}

func TestCalendarWeekViewAllDayWeekStartAndNav(t *testing.T) {
	ev := calEvent("h", 16, 0, 0, 24*60)
	ev.AllDay, ev.Title = true, "Holiday"
	p := &weekProbe{events: []CalendarEvent{ev}, opts: CalendarWeekViewOptions{WeekStart: WeekStartMonday}}
	tt := p.tester(t)
	if !tt.HasText("October 12 – October 18, 2026") || !tt.HasText("All day") || !tt.HasText("Holiday") {
		t.Fatalf("texts %v", tt.Texts()[:12])
	}
	_ = tt.Click("Holiday, All day")
	tt.Key(ui.Alt, ui.KeyRight)
	if len(p.changes) != 1 || !p.changes[0].Start.Equal(calAt(t, 0, 0, 17)) || !p.changes[0].AllDay {
		t.Fatalf("all-day move %+v", p.changes)
	}
	_ = tt.Click("Next week")
	if p.week.Peek() != oct(21) {
		t.Fatalf("week %v", p.week.Peek())
	}
}

func TestCalendarWeekViewDisabledAndInvalid(t *testing.T) {
	p := &weekProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60)}, disabled: true}
	tt := p.tester(t)
	a, _ := tt.Find("Event a, 09:00 – 10:00")
	calDrag(tt, a.X+10, a.Y+20, a.X+10, a.Y+92)
	_ = tt.Click("Event a, 09:00 – 10:00")
	tt.Key(ui.Alt, ui.KeyDown)
	_ = tt.Click("Next week")
	if len(p.changes) != 0 || len(p.opened) != 0 || p.week.Peek() != oct(14) {
		t.Fatal("disabled week view reacted")
	}
	for _, slot := range []int{7, -15} {
		calendarPanics(t, fmt.Sprintf("mujica: CalendarWeekView SlotMinutes %d must divide an hour", slot), (&weekProbe{opts: CalendarWeekViewOptions{SlotMinutes: slot}}).view)
	}
	calendarPanics(t, "mujica: CalendarWeekView needs a week", func() {
		CalendarWeekView(ui.NewSignal(core.Date{}), []CalendarEvent(nil), CalendarWeekViewOptions{Location: calTokyo})
	})
}

func TestCalendarWeekViewFollowsEventsWeekAndDays(t *testing.T) {
	p := &weekProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60)}}
	tt := p.tester(t)
	calendarClick(t, tt, "Event a, 09:00 – 10:00")
	r, ok := tt.Find("Event a, 09:00 – 10:00")
	p.live.Set([]CalendarEvent{calEvent("a", 14, 10, 0, 60)})
	tt.Frame()
	to, found := tt.Find("Event a, 10:00 – 11:00")
	if !ok || !found || to.Y-r.Y != 72 || !tt.Focused("Event a, 10:00 – 11:00") {
		t.Fatalf("the moved event went from %v to %v", r, to)
	}
	calendarClick(t, tt, datetimeTestLabel(oct(15)))
	if len(p.days) != 1 || p.days[0] != oct(15) {
		t.Fatalf("days %v", p.days)
	}
	p.week.Set(core.Date{Year: 2027, Month: time.March, Day: 3})
	if tt.Frame(); !tt.HasText("February 28 – March 6, 2027") || tt.HasText("Event a") || p.turns != 0 {
		t.Fatalf("a week set from outside: %v", tt.Texts()[:4])
	}
}

// TestCalendarWeekViewDragIsNoClick wants a drag back to where it began to change and open nothing, and Enter to open after it.
func TestCalendarWeekViewDragIsNoClick(t *testing.T) {
	p := &weekProbe{events: []CalendarEvent{calEvent("a", 14, 9, 0, 60)}}
	tt := p.tester(t)
	a, _ := tt.Find("Event a, 09:00 – 10:00")
	at := ui.Point{X: a.X + 10, Y: a.Y + 20}
	tt.Press(at, 0)
	tt.MoveTo(ui.Point{X: at.X, Y: at.Y + 60})
	if now, _ := tt.Find("Event a, 09:00 – 10:00"); now.Y != a.Y+72 {
		t.Fatalf("the preview went %v, want two slots", now.Y-a.Y)
	}
	tt.MoveTo(at)
	tt.Release(at)
	if len(p.opened) != 0 || len(p.changes) != 0 {
		t.Fatalf("opened %v changes %v", p.opened, p.changes)
	}
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 1 {
		t.Fatalf("Enter after a drag opened %v", p.opened)
	}
}

func TestCalendarWeekViewLargeData(t *testing.T) {
	p := &weekProbe{}
	base := time.Date(2000, 1, 1, 9, 0, 0, 0, calTokyo)
	for i := range 100000 {
		s := base.Add(time.Duration(i) * 3 * time.Hour)
		p.events = append(p.events, CalendarEvent{ID: fmt.Sprint(i), Title: "E", Start: s, End: s.Add(time.Hour)})
	}
	tt := p.tester(t)
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d labels for one week", n)
	}
}

func TestCalendarWeekViewSnapshot(t *testing.T) {
	w := ui.NewSignal(oct(14))
	evs := []CalendarEvent{calEvent("1", 12, 9, 0, 60), calEvent("2", 14, 9, 0, 120), calEvent("3", 14, 9, 30, 60),
		calEvent("4", 15, 13, 0, 90), calEvent("5", 16, 10, 0, 45)}
	evs[1].Color, evs[2].Color, evs[3].Color = EventInfo, EventSuccess, EventWarning
	h := calEvent("h", 13, 0, 0, 24*60)
	h.AllDay, h.Title = true, "Holiday"
	evs = append(evs, h)
	snapshot(t, "calendar_week_view", 1000, 860, calendarPage(func() {
		CalendarWeekView(w, evs, CalendarWeekViewOptions{Location: calTokyo, Today: calendarToday,
			Now: time.Date(2026, time.October, 14, 10, 30, 0, 0, calTokyo)})
	}))
}
