package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func calRichEvent() CalendarEvent {
	ev := calEvent("r", 14, 19, 0, 120)
	ev.Title, ev.Location, ev.Color = "Masquerade rehearsal", "Rehearsal hall", EventInfo
	ev.Attendees = calAttendees[:2]
	ev.Reminders = []time.Duration{15 * time.Minute, time.Hour}
	ev.Repeat = Recurrence{Unit: RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Wednesday}}
	return ev
}

type popoverProbe struct {
	open, readOnly, disabled *ui.Signal[bool]
	edits, deletes           int
}

func newPopoverProbe(readOnly bool) *popoverProbe {
	return &popoverProbe{open: ui.NewSignal(false), readOnly: ui.NewSignal(readOnly), disabled: ui.NewSignal(false)}
}

// eventDetails is the button the popover of a test stands beside.
func eventDetails(open *ui.Signal[bool]) ui.Element {
	return input.Button("Details", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
}

func (p *popoverProbe) tester(t *testing.T) *ui.Tester {
	t.Helper()
	return calendarOpen(t, 600, 500, calendarPage(func() {
		EventPopover(eventDetails(p.open), p.open, calFixed(calRichEvent()), EventPopoverOptions{Location: calTokyo, ReadOnly: p.readOnly.Get,
			Disabled: p.disabled.Get, OnEdit: func() { p.edits++ }, OnDelete: func() { p.deletes++ }})
	}))
}

func TestEventPopoverSummaryAndActions(t *testing.T) {
	p := newPopoverProbe(false)
	tt := p.tester(t)
	_ = tt.Click("Details")
	for _, line := range []string{"Masquerade rehearsal", "Wednesday, October 14, 2026 · 19:00 – 21:00", "Rehearsal hall",
		"Weekly on Wednesday", "2 guests: Sakiko Togawa, Mutsumi Wakaba", "15 minutes before, 1 hour before"} {
		if !tt.HasText(line) {
			t.Fatalf("missing %q in %v", line, tt.Texts())
		}
	}
	_ = tt.Click("Edit")
	if p.edits != 1 || p.open.Peek() {
		t.Fatal("Edit should report and close")
	}
	_ = tt.Click("Details")
	tt.Key(0, ui.KeyTab)
	_ = tt.Click("Delete")
	if p.deletes != 1 || p.open.Peek() {
		t.Fatal("Delete should report and close")
	}
	_ = tt.Click("Details")
	tt.Key(0, ui.KeyEscape)
	if p.open.Peek() {
		t.Fatal("Escape should close")
	}
}

func TestEventPopoverReadOnlyAndDisabled(t *testing.T) {
	p := newPopoverProbe(true)
	tt := p.tester(t)
	_ = tt.Click("Details")
	if tt.HasText("Edit") || tt.HasText("Delete") || !tt.HasText("Rehearsal hall") {
		t.Fatal("read-only popover shows actions")
	}
	p.readOnly.Set(false)
	p.disabled.Set(true)
	tt.Frame()
	if p.open.Peek() || tt.HasText("Rehearsal hall") {
		t.Fatal("disabling should close the popover")
	}
	calendarPanics(t, "mujica: EventPopover needs a Location", func() {
		EventPopover(ui.Box(), ui.NewSignal(true), calFixed(calRichEvent()), EventPopoverOptions{})
	})
}

func TestEventPopoverFollowsEvent(t *testing.T) {
	ev, open := ui.NewSignalFunc(calRichEvent(), nil), ui.NewSignal(false)
	tt := calendarOpen(t, 600, 500, calendarPage(func() {
		EventPopover(eventDetails(open), open, ev.Get, EventPopoverOptions{Location: calTokyo})
	}))
	calendarClick(t, tt, "Details")
	next := calRichEvent()
	next.Title, next.Location, next.Attendees = "Fitting", "", nil
	ev.Set(next)
	if tt.Frame(); !tt.HasText("Fitting") || tt.HasText("Rehearsal hall") || tt.HasText("guests") || tt.HasText("Masquerade") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestEventPopoverSnapshot(t *testing.T) {
	snapshot(t, "event_popover", 460, 400, func() {
		open := ui.NewSignal(true)
		ui.Row().Style(s.Padding(16)).Children(func() {
			EventPopover(eventDetails(open), open, calFixed(calRichEvent()), EventPopoverOptions{Location: calTokyo})
		})
	})
}
