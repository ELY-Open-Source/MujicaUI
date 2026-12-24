//go:build mujica_old

package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleCalendarMonthView() {
	loc := time.Local
	events := exampleEvents(loc)
	month := datetime.YearMonth{Year: 2026, Month: time.October}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := datetime.CalendarMonthView(c, &month, events, datetime.CalendarMonthViewOptions{Location: loc})
		if ch, ok := r.Changed(); ok {
			fmt.Println("move", ch.ID, "to", ch.Start)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCalendarWeekView() {
	loc := time.Local
	events := exampleEvents(loc)
	week := core.Date{Year: 2026, Month: time.October, Day: 14}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := datetime.CalendarWeekView(c, &week, events, datetime.CalendarWeekViewOptions{Location: loc, SlotMinutes: 15})
		if ch, ok := r.Changed(); ok && ch.Kind == datetime.CalendarCreate {
			fmt.Println("new event", ch.Start, ch.End)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEventChip() {
	loc := time.Local
	ev := exampleEvents(loc)[0]
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.EventChip(c, ev, datetime.EventChipOptions{Location: loc}).Clicked() {
			fmt.Println("open", ev.ID)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEventEditor() {
	loc := time.Local
	ev := exampleEvents(loc)[0]
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := datetime.EventEditor(c, &ev, datetime.EventEditorOptions{Location: loc})
		if r.Saved() {
			fmt.Println("saved", ev.Title, ev.Start)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCurrentTimeIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Box(c).Size(200, 240).Children(func() {
			datetime.CurrentTimeIndicator(c, datetime.CurrentTimeIndicatorOptions{Location: time.Local})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRecurrenceEditor() {
	rule := datetime.Recurrence{Unit: datetime.RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := datetime.RecurrenceEditor(c, &rule, datetime.RecurrenceEditorOptions{Start: core.Date{Year: 2026, Month: time.October, Day: 5}})
		if r.Changed() && r.Problem() == "" {
			fmt.Println(datetime.RecurrenceSummary(c, rule))
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleReminderPicker() {
	reminders := []time.Duration{15 * time.Minute}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.ReminderPicker(c, &reminders, datetime.ReminderPickerOptions{Max: 3}).Changed() {
			fmt.Println("reminders", reminders)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAttendeeList() {
	people := []datetime.Attendee{{Name: "Sakiko", Status: datetime.AttendeeAccepted, Organizer: true}, {Name: "Mutsumi"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if i, ok := datetime.AttendeeList(c, people, datetime.AttendeeListOptions{Removable: true}).Removed(); ok {
			people = append(people[:i], people[i+1:]...)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCalendar() {
	day := core.Date{Year: 2026, Month: time.October, Day: 5}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.Calendar(c, &day, datetime.CalendarOptions{WeekStart: datetime.WeekStartMonday}).Changed() {
			fmt.Println("chosen", day)
		}
	}
	ui.Render(view, 400, 300, 1)
}
