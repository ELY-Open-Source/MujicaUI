package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type editorProbe struct {
	ev                      *ui.Signal[CalendarEvent]
	saves, cancels, changes int
	disabled                bool
}

func newEditorProbe(ev CalendarEvent) *editorProbe {
	return &editorProbe{ev: ui.NewSignalFunc(ev, nil)}
}

func (p *editorProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	return calendarOpen(t, 900, 1400, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			EventEditor(p.ev, EventEditorOptions{Location: calTokyo, OnSave: func() { p.saves++ }, OnCancel: func() { p.cancels++ }}).
				Disabled(p.disabled).OnChange(func() { p.changes++ })
		})
	})
}

func TestEventEditorValidatesAndSaves(t *testing.T) {
	p := newEditorProbe(CalendarEvent{ID: "n", Start: calAt(t, 9, 0, 14), End: calAt(t, 9, 0, 13)})
	tt := p.tester(t)
	_ = tt.Click("Save")
	if p.saves != 0 || !tt.HasText("Enter a title.") || !tt.HasText("The end must be after the start.") {
		t.Fatalf("invalid draft saved: %v", tt.Texts())
	}
	_ = tt.Click("Title")
	tt.Type("Masquerade")
	_ = tt.Click("Location")
	tt.Type("Hall")
	_ = tt.Click("Guests")
	tt.Type("Mutsumi")
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("15 minutes before")
	_ = tt.Click("2026-10-13 09:00 JST")
	_ = tt.Click(datetimeTestLabel(oct(14)))
	_ = tt.Click("Time: Hours")
	tt.Key(0, ui.KeyUp)
	_ = tt.Click("Confirm")
	if p.ev.Peek().Title != "" {
		t.Fatal("the caller's event changed before Save")
	}
	_ = tt.Click("Save")
	ev := p.ev.Peek()
	if p.saves != 1 || p.changes != 1 || ev.Title != "Masquerade" || ev.Location != "Hall" || len(ev.Attendees) != 1 || ev.Attendees[0].Name != "Mutsumi" ||
		len(ev.Reminders) != 1 || !ev.End.Equal(calAt(t, 10, 0, 14)) {
		t.Fatalf("saved %+v", ev)
	}
}

func TestEventEditorAllDayRepeatCancel(t *testing.T) {
	p := newEditorProbe(calEvent("e", 14, 9, 0, 60))
	tt := p.tester(t)
	_ = tt.Click("All day")
	_ = tt.Click("Does not repeat")
	_ = tt.Click("Weekly")
	_ = tt.Click("Save")
	if p.saves != 1 || !p.ev.Peek().AllDay || p.ev.Peek().Repeat.Unit != RepeatWeekly || p.ev.Peek().Repeat.Weekdays[0] != time.Wednesday ||
		!p.ev.Peek().Start.Equal(calAt(t, 0, 0, 14)) || !p.ev.Peek().End.Equal(calAt(t, 0, 0, 15)) {
		t.Fatalf("saved %+v", p.ev.Peek())
	}
	_ = tt.Click("Title")
	tt.Type(" draft")
	_ = tt.Click("Cancel")
	if p.cancels != 1 || p.ev.Peek().Title != "Event e" {
		t.Fatalf("cancel kept %q", p.ev.Peek().Title)
	}
	tt.Frame()
	_ = tt.Click("Save")
	if p.ev.Peek().Title != "Event e" {
		t.Fatal("canceled draft came back")
	}
}

func TestEventEditorDisabled(t *testing.T) {
	p := newEditorProbe(calEvent("e", 14, 9, 0, 60))
	p.disabled = true
	tt := p.tester(t)
	_ = tt.Click("Title")
	tt.Type("x")
	_ = tt.Click("Save")
	_ = tt.Click("Cancel")
	if p.saves != 0 || p.cancels != 0 || p.ev.Peek().Title != "Event e" {
		t.Fatal("disabled editor acted")
	}
	calendarPanics(t, "mujica: EventEditor needs a Location", func() { EventEditor(p.ev, EventEditorOptions{}) })
}

func TestEventEditorFollowsAnotherEvent(t *testing.T) {
	p := newEditorProbe(calEvent("e", 14, 9, 0, 60))
	tt := p.tester(t)
	calendarClick(t, tt, "Title")
	tt.Type(" draft")
	p.ev.Set(calEvent("f", 15, 9, 0, 60))
	tt.Frame()
	if p.changes != 0 {
		t.Fatalf("a set from outside gave %d changes", p.changes)
	}
	calendarClick(t, tt, "Save")
	if ev := p.ev.Peek(); ev.ID != "f" || ev.Title != "Event f" || p.saves != 1 || p.changes != 0 {
		t.Fatalf("saved %+v, %d saves, %d changes", ev, p.saves, p.changes)
	}
}

func TestEventEditorSnapshot(t *testing.T) {
	ev := calRichEvent()
	snapshot(t, "event_editor", 760, 1100, calendarPage(func() { EventEditor(ui.NewSignalFunc(ev, nil), EventEditorOptions{Location: calTokyo}) }))
}
