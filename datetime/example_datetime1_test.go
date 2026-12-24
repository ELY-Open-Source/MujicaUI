//go:build mujica_old

package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleDatePicker() {
	due := core.Date{Year: 2026, Month: time.October, Day: 5}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.DatePickerOptions{Label: "Due date", Clearable: true,
			Min: core.Date{Year: 2026, Month: time.January, Day: 1}}
		if datetime.DatePicker(c, &due, opts).Changed() {
			fmt.Println("due", due)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTimePicker() {
	alarm := datetime.TimeOfDay{Hour: 7, Minute: 30}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.TimePickerOptions{Label: "Alarm", Hour12: true, MinuteStep: 5}
		if datetime.TimePicker(c, &alarm, opts).Changed() {
			fmt.Println("alarm", alarm)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDateTimePicker() {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	var meeting time.Time
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.DateTimePickerOptions{Label: "Meeting", Location: tokyo, MinuteStep: 15}
		if datetime.DateTimePicker(c, &meeting, opts).Changed() {
			fmt.Println("meeting", meeting)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMonthPicker() {
	var month datetime.YearMonth
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.MonthPickerOptions{Label: "Billing month", Clearable: true}
		if datetime.MonthPicker(c, &month, opts).Changed() {
			fmt.Println("month", month)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleYearPicker() {
	year := 2026
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.YearPickerOptions{Label: "Vintage", Min: 1990, Max: 2030}
		if datetime.YearPicker(c, &year, opts).Changed() {
			fmt.Println("year", year)
		}
	}
	ui.Render(view, 400, 300, 1)
}
