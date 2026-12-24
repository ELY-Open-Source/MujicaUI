package datetime_test

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleCalendarMonthView() {
	loc := time.Local
	events := ui.NewSignalFunc(exampleEvents(loc), nil)
	month := ui.NewSignal(datetime.YearMonth{Year: 2026, Month: time.October})
	view := func() {
		datetime.CalendarMonthView(month, events, datetime.CalendarMonthViewOptions{Location: loc,
			OnEventChange: func(ch datetime.CalendarChange) { fmt.Println("move", ch.ID, "to", ch.Start) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCalendarWeekView() {
	loc := time.Local
	events := ui.NewSignalFunc(exampleEvents(loc), nil)
	week := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
	view := func() {
		datetime.CalendarWeekView(week, events, datetime.CalendarWeekViewOptions{Location: loc, SlotMinutes: 15, OnEventChange: func(ch datetime.CalendarChange) {
			if ch.Kind == datetime.CalendarCreate {
				fmt.Println("new event", ch.Start, ch.End)
			}
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleEventChip() {
	loc := time.Local
	ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
	view := func() {
		datetime.EventChip(ev.Get, func() { fmt.Println("open", ev.Peek().ID) }, datetime.EventChipOptions{Location: loc})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleEventEditor() {
	loc := time.Local
	ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
	view := func() {
		datetime.EventEditor(ev, datetime.EventEditorOptions{Location: loc, OnSave: func() {
			fmt.Println("saved", ev.Peek().Title, ev.Peek().Start)
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCurrentTimeIndicator() {
	view := func() {
		ui.Box().Style(s.Size(200, 240)).Children(func() {
			datetime.CurrentTimeIndicator(datetime.CurrentTimeIndicatorOptions{Location: time.Local})
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleAttendeeList() {
	people := ui.NewSignalFunc([]datetime.Attendee{
		{ID: "sakiko", Name: "Sakiko", Status: datetime.AttendeeAccepted, Organizer: true},
		{ID: "mutsumi", Name: "Mutsumi"},
	}, nil)
	view := func() {
		datetime.AttendeeList(people, datetime.AttendeeListOptions{Removable: true, OnRemove: func(id string) {
			people.Set(slices.DeleteFunc(slices.Clone(people.Peek()), func(a datetime.Attendee) bool { return a.ID == id }))
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCalendar() {
	day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
	view := func() {
		datetime.Calendar(day, datetime.CalendarOptions{WeekStart: datetime.WeekStartMonday}).
			OnChange(func() { fmt.Println("chosen", day.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
