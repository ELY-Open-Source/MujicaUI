//go:build mujica_old

package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleAvailabilityPicker() {
	days := []core.Date{{Year: 2026, Month: time.October, Day: 12}, {Year: 2026, Month: time.October, Day: 13}}
	mine := [][]bool{make([]bool, 18), make([]bool, 18)}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.AvailabilityPicker(c, &mine, datetime.AvailabilityPickerOptions{Days: days}).Changed() {
			fmt.Println("availability changed")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTimezoneSelect() {
	zone := "Asia/Shanghai"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.TimezoneSelect(c, &zone, datetime.TimezoneSelectOptions{}).Changed() {
			fmt.Println("zone", zone)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDurationPicker() {
	length := 90 * time.Minute
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		opts := datetime.DurationPickerOptions{Min: 15 * time.Minute, Max: 8 * time.Hour}
		if datetime.DurationPicker(c, &length, opts).Changed() {
			fmt.Println("length", length)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRelativeTime() {
	posted := time.Date(2026, time.October, 5, 9, 0, 0, 0, time.Local)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		datetime.RelativeTime(c, posted, datetime.RelativeTimeOptions{Location: time.Local})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStopwatch() {
	var sw datetime.StopwatchState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if datetime.Stopwatch(c, &sw, datetime.StopwatchOptions{}).Changed() {
			fmt.Println("laps", len(sw.Laps))
		}
	}
	ui.Render(view, 400, 300, 1)
}
