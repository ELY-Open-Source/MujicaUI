//go:build mujica_old

package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleAgendaView() {
	loc := time.Local
	events := exampleEvents(loc)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.AgendaViewOptions{Location: loc, From: core.Date{Year: 2026, Month: time.October, Day: 12}, Days: 14}
		if id, ok := datetime.AgendaView(c, events, opts).Opened(); ok {
			fmt.Println("open", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWeekPicker() {
	var week core.Date
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.WeekPicker(c, &week, datetime.WeekPickerOptions{WeekStart: datetime.WeekStartMonday, Clearable: true}).Changed() {
			fmt.Println("week of", week)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCronEditor() {
	expr := "0 9 * * MON-FRI"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.CronEditor(c, &expr, datetime.CronEditorOptions{Location: time.Local}).Changed() {
			if _, err := datetime.ParseCron(expr); err == nil {
				fmt.Println("schedule", expr)
			}
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTimeRangePicker() {
	shift := datetime.TimeRange{Start: datetime.TimeOfDay{Hour: 22}, End: datetime.TimeOfDay{Hour: 6}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.TimeRangePickerOptions{Label: "Night shift", AllowOvernight: true}
		if datetime.TimeRangePicker(c, &shift, opts).Changed() {
			fmt.Println("shift", shift.Start, shift.End, shift.Overnight())
		}
	}
	ui.Render(view, 400, 300, 1)
}
