package datetime

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

var calAttendees = []Attendee{
	{ID: "sakiko", Name: "Sakiko Togawa", Email: "sakiko@court.example", Status: AttendeeAccepted, Organizer: true},
	{ID: "mutsumi", Name: "Mutsumi Wakaba", Status: AttendeeTentative},
	{ID: "uika", Name: "Uika Misumi", Email: "uika@court.example", Status: AttendeeDeclined, Optional: true},
	{ID: "nyamu", Name: "Nyamu Yuutenji", Status: AttendeePending},
}

func attendeeTester(t *testing.T, list *ui.Signal[[]Attendee], opts AttendeeListOptions, disabled bool) *ui.Tester {
	t.Helper()
	opts.OnRemove = func(id string) {
		list.Set(slices.DeleteFunc(slices.Clone(list.Peek()), func(a Attendee) bool { return a.ID == id }))
	}
	return calendarOpen(t, 480, 400, func() { AttendeeList(list, opts).Disabled(disabled) })
}

func TestAttendeeListStatusesAndSummary(t *testing.T) {
	list := ui.NewSignalFunc(calAttendees, nil)
	tt := attendeeTester(t, list, AttendeeListOptions{}, false)
	for _, s := range []string{"1 accepted · 1 maybe · 1 declined · 1 awaiting", "Sakiko Togawa · Organizer",
		"Uika Misumi · Optional", "Accepted", "Maybe", "Declined", "Awaiting reply", "uika@court.example"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %v", s, tt.Texts())
		}
	}
	if tt.HasText("Remove Mutsumi Wakaba") {
		t.Fatal("remove buttons without Removable")
	}
}

func TestAttendeeListRemoveKeyboardAndOrganizer(t *testing.T) {
	list := ui.NewSignalFunc(calAttendees, nil)
	tt := attendeeTester(t, list, AttendeeListOptions{Removable: true}, false)
	if tt.HasText("Remove Sakiko Togawa") {
		t.Fatal("the organizer cannot be removed")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(list.Peek()) != 3 || list.Peek()[0].Name != "Sakiko Togawa" || list.Peek()[1].Name != "Uika Misumi" {
		t.Fatalf("keyboard remove left %v", list.Peek())
	}
	_ = tt.Click("Remove Uika Misumi")
	if len(list.Peek()) != 2 || !tt.HasText("1 accepted · 0 maybe · 0 declined · 1 awaiting") {
		t.Fatalf("click remove left %v", list.Peek())
	}
}

func TestAttendeeListDisabledEmptyInvalid(t *testing.T) {
	list := ui.NewSignalFunc(calAttendees, nil)
	tt := attendeeTester(t, list, AttendeeListOptions{Removable: true}, true)
	_ = tt.Click("Remove Mutsumi Wakaba")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(list.Peek()) != 4 {
		t.Fatal("disabled list removed someone")
	}
	empty := ui.NewSignalFunc([]Attendee{}, nil)
	if tt := attendeeTester(t, empty, AttendeeListOptions{}, false); !tt.HasText("No attendees yet.") {
		t.Fatal("no empty state")
	}
	calendarPanics(t, "mujica: AttendeeList status 7 out of range", func() { AttendeeList([]Attendee{{ID: "x", Name: "X", Status: 7}}, AttendeeListOptions{}) })
}

func TestAttendeeListSnapshot(t *testing.T) {
	snapshot(t, "attendee_list", 420, 260, calendarPage(func() { AttendeeList(calAttendees, AttendeeListOptions{Removable: true}) }))
}
