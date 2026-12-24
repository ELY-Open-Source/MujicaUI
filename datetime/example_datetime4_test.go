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
	events := ui.NewSignalFunc(exampleEvents(loc), nil)
	day := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
	view := func() {
		datetime.CalendarDayView(day, events, datetime.CalendarDayViewOptions{Location: loc, OnOpen: func(id string) { fmt.Println("open", id) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleYearView() {
	loc := time.Local
	events := ui.NewSignalFunc(exampleEvents(loc), nil)
	year := ui.NewSignal(2026)
	view := func() {
		datetime.YearView(year, events, datetime.YearViewOptions{Location: loc, OnDay: func(day core.Date) { fmt.Println("go to", day) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleEventPopover() {
	loc := time.Local
	ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
	open := ui.NewSignal(false)
	view := func() {
		chip := datetime.EventChip(ev.Get, func() { open.Set(true) }, datetime.EventChipOptions{Location: loc})
		datetime.EventPopover(chip, open, ev.Get, datetime.EventPopoverOptions{Location: loc, OnDelete: func() { fmt.Println("delete", ev.Peek().ID) }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
