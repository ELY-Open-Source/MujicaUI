//go:build mujica_old

package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleCalendarDayView() {
	loc := time.Local
	events := exampleEvents(loc)
	day := core.Date{Year: 2026, Month: time.October, Day: 14}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := datetime.CalendarDayView(c, &day, events, datetime.CalendarDayViewOptions{Location: loc}).Opened(); ok {
			fmt.Println("open", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleYearView() {
	loc := time.Local
	events := exampleEvents(loc)
	year := 2026
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if day, ok := datetime.YearView(c, &year, events, datetime.YearViewOptions{Location: loc}).DayChosen(); ok {
			fmt.Println("go to", day)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEventPopover() {
	loc := time.Local
	ev := exampleEvents(loc)[0]
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		chip := datetime.EventChip(c, ev, datetime.EventChipOptions{Location: loc})
		if chip.Clicked() {
			open = true
		}
		r := datetime.EventPopover(c, chip, &open, ev, datetime.EventPopoverOptions{Location: loc})
		if r.Delete() {
			fmt.Println("delete", ev.ID)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCountdown() {
	deadline := time.Date(2026, time.December, 31, 23, 59, 59, 0, time.Local)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.Countdown(c, deadline, datetime.CountdownOptions{}).Finished() {
			fmt.Println("happy new year")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDateRangePicker() {
	var stay datetime.DateRange
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := datetime.DateRangePicker(c, &stay, datetime.DateRangePickerOptions{Label: "Stay"})
		if r.Changed() {
			fmt.Println("stay", stay.Start, stay.End, stay.Days())
		}
	}
	ui.Render(view, 400, 300, 1)
}
