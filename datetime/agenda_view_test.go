package datetime

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func agendaTester[V ui.ListValue[CalendarEvent]](t *testing.T, events V, opts AgendaViewOptions, disabled bool, opened *[]string) *ui.Tester {
	t.Helper()
	opts.Location, opts.Today = calTokyo, calendarToday
	opts.OnOpen = func(id string) { *opened = append(*opened, id) }
	return calendarOpen(t, 600, 520, func() {
		ui.Column().Style(s.Height(500)).Children(func() { AgendaView(events, opts).Disabled(disabled) })
	})
}

func agendaDays(n int) func() int { return func() int { return n } }

func TestAgendaViewGroupsByDay(t *testing.T) {
	evs := []CalendarEvent{calEvent("b", 7, 14, 0, 60), calEvent("a", 7, 9, 0, 30), calEvent("c", 9, 10, 0, 60), calEvent("old", 1, 9, 0, 60)}
	evs[0].Location = "Rehearsal hall"
	var opened []string
	tt := agendaTester(t, evs, AgendaViewOptions{}, false, &opened)
	// The engine keeps the pinned heading last in the tree, so the order is the one on the screen.
	bottom := float32(-1)
	for _, label := range []string{"Wednesday, October 7, 2026", "Event a, 09:00 – 09:30", "Event b, 14:00 – 15:00", "Friday, October 9, 2026", "Event c, 10:00 – 11:00"} {
		r, ok := tt.Find(label)
		if !ok || r.Y < bottom {
			t.Fatalf("%q at %v, want it below %v: %v", label, r, bottom, tt.Texts())
		}
		bottom = r.Y + r.H
	}
	if tt.HasText("Event old") || !tt.HasText("Rehearsal hall") {
		t.Fatalf("texts %v", tt.Texts())
	}
	_ = tt.Click("Event b, 14:00 – 15:00")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(opened) != 2 || opened[0] != "b" || opened[1] != "c" {
		t.Fatalf("opened %v", opened)
	}
}

func TestAgendaViewMultiDayEmptyAndDisabled(t *testing.T) {
	trip := calEvent("t", 6, 20, 0, 26*60)
	var opened []string
	tt := agendaTester(t, []CalendarEvent{trip}, AgendaViewOptions{Days: agendaDays(3)}, false, &opened)
	if !tt.HasText("Tuesday, October 6, 2026") || !tt.HasText("Wednesday, October 7, 2026") {
		t.Fatalf("a multi-day event lists on each day: %v", tt.Texts())
	}
	tt = agendaTester(t, []CalendarEvent(nil), AgendaViewOptions{Days: agendaDays(7)}, false, &opened)
	if !tt.HasText("No events in the next 7 days.") {
		t.Fatal("no empty state")
	}
	tt = agendaTester(t, []CalendarEvent{calEvent("a", 6, 9, 0, 30)}, AgendaViewOptions{}, true, &opened)
	_ = tt.Click("Event a, 09:00 – 09:30")
	if len(opened) != 0 {
		t.Fatal("disabled agenda opened")
	}
	calendarPanics(t, "mujica: AgendaView Days is negative", func() {
		AgendaView([]CalendarEvent(nil), AgendaViewOptions{Location: calTokyo, Days: agendaDays(-1)})
	})
}

func TestAgendaViewFollowsEventsFromAndDays(t *testing.T) {
	events := ui.NewSignalFunc([]CalendarEvent{calEvent("a", 7, 9, 0, 30)}, nil)
	from, days := ui.NewSignal(core.Date{}), ui.NewSignal(3)
	var opened []string
	tt := agendaTester(t, events, AgendaViewOptions{From: from.Get, Days: days.Get}, false, &opened)
	calendarClick(t, tt, "Event a, 09:00 – 09:30")
	events.Set([]CalendarEvent{calEvent("b", 7, 8, 0, 30), calEvent("a", 7, 10, 0, 30), calEvent("c", 12, 9, 0, 30)})
	if tt.Frame(); !tt.HasText("Event b, 08:00 – 08:30") || !tt.Focused("Event a, 10:00 – 10:30") || tt.HasText("Event c") {
		t.Fatalf("a new list should show and leave the focus: %v", tt.Texts())
	}
	days.Set(10)
	if tt.Frame(); !tt.HasText("Event c") {
		t.Fatalf("more days: %v", tt.Texts())
	}
	from.Set(oct(8))
	if tt.Frame(); tt.HasText("Event a") || !tt.HasText("Event c") {
		t.Fatalf("a later first day: %v", tt.Texts())
	}
}

func TestAgendaViewLargeData(t *testing.T) {
	var evs []CalendarEvent
	base := time.Date(2026, time.October, 5, 0, 0, 0, 0, calTokyo)
	for i := range 100000 {
		start := base.Add(time.Duration(i%(365*24)) * time.Hour)
		evs = append(evs, CalendarEvent{ID: fmt.Sprint(i), Title: "E", Start: start, End: start.Add(30 * time.Minute)})
	}
	var opened []string
	tt := agendaTester(t, evs, AgendaViewOptions{Days: agendaDays(365)}, false, &opened)
	if n := len(tt.Texts()); n > 200 {
		t.Fatalf("built %d labels", n)
	}
}

func TestAgendaViewSnapshot(t *testing.T) {
	evs := []CalendarEvent{calEvent("a", 5, 9, 0, 30), calEvent("b", 5, 14, 0, 60), calEvent("c", 7, 10, 0, 60), calEvent("d", 8, 18, 0, 120)}
	evs[1].Location, evs[1].Color, evs[3].Color = "Rehearsal hall", EventInfo, EventSuccess
	snapshot(t, "agenda_view", 520, 420, func() {
		ui.Column().Style(s.Padding(16), s.Height(420)).Children(func() {
			AgendaView(evs, AgendaViewOptions{Location: calTokyo, Today: calendarToday})
		})
	})
}
