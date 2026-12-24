package datetime_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func ExampleDatePicker() {
	due := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 5})
	view := func() {
		first := core.Date{Year: 2026, Month: time.January, Day: 1}
		root, _ := datetime.DatePicker(due, datetime.DatePickerOptions{Label: "Due date", Clearable: true,
			Min: func() core.Date { return first }})
		root.OnChange(func() { fmt.Println("due", due.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDateRangePicker() {
	stay := ui.NewSignal(datetime.DateRange{})
	view := func() {
		datetime.DateRangePicker(stay, datetime.DateRangePickerOptions{Label: "Stay"}).OnChange(func() {
			v := stay.Peek()
			fmt.Println("stay", v.Start, v.End, v.Days())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTimePicker() {
	alarm := ui.NewSignal(datetime.TimeOfDay{Hour: 7, Minute: 30})
	view := func() {
		opts := datetime.TimePickerOptions{Label: "Alarm", Hour12: true, MinuteStep: 5}
		datetime.TimePicker(alarm, opts).OnChange(func() { fmt.Println("alarm", alarm.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTimeRangePicker() {
	shift := ui.NewSignal(datetime.TimeRange{Start: datetime.TimeOfDay{Hour: 22}, End: datetime.TimeOfDay{Hour: 6}})
	view := func() {
		opts := datetime.TimeRangePickerOptions{Label: "Night shift", AllowOvernight: true}
		datetime.TimeRangePicker(shift, opts).OnChange(func() {
			v := shift.Peek()
			fmt.Println("shift", v.Start, v.End, v.Overnight())
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDateTimePicker() {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	meeting := ui.NewSignal(time.Time{})
	view := func() {
		opts := datetime.DateTimePickerOptions{Label: "Meeting", Location: tokyo, MinuteStep: 15}
		datetime.DateTimePicker(meeting, opts).OnChange(func() { fmt.Println("meeting", meeting.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleMonthPicker() {
	month := ui.NewSignal(datetime.YearMonth{})
	view := func() {
		opts := datetime.MonthPickerOptions{Label: "Billing month", Clearable: true}
		datetime.MonthPicker(month, opts).OnChange(func() { fmt.Println("month", month.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleYearPicker() {
	year := ui.NewSignal(2026)
	view := func() {
		opts := datetime.YearPickerOptions{Label: "Vintage", Min: 1990, Max: 2030}
		datetime.YearPicker(year, opts).OnChange(func() { fmt.Println("year", year.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleRecurrenceEditor() {
	rule := ui.NewSignalFunc(datetime.Recurrence{Unit: datetime.RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}}, nil)
	start := core.Date{Year: 2026, Month: time.October, Day: 5}
	view := func() {
		opts := datetime.RecurrenceEditorOptions{Start: func() core.Date { return start }}
		datetime.RecurrenceEditor(rule, opts).OnChange(func() {
			if datetime.RecurrenceProblem(rule.Peek(), start) == "" {
				fmt.Println(datetime.RecurrenceSummary(rule.Peek()))
			}
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleTimezoneSelect() {
	zone := ui.NewSignal("Asia/Shanghai")
	view := func() {
		datetime.TimezoneSelect(zone, datetime.TimezoneSelectOptions{}).OnChange(func() { fmt.Println("zone", zone.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleReminderPicker() {
	reminders := ui.NewSignalFunc([]time.Duration{15 * time.Minute}, nil)
	view := func() {
		datetime.ReminderPicker(reminders, datetime.ReminderPickerOptions{Max: 3}).
			OnChange(func() { fmt.Println("reminders", reminders.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleWeekPicker() {
	week := ui.NewSignal(core.Date{})
	view := func() {
		monday := func() datetime.WeekStart { return datetime.WeekStartMonday }
		datetime.WeekPicker(week, datetime.WeekPickerOptions{WeekStart: monday, Clearable: true}).
			OnChange(func() { fmt.Println("week of", week.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleDurationPicker() {
	length := ui.NewSignal(90 * time.Minute)
	view := func() {
		opts := datetime.DurationPickerOptions{Min: 15 * time.Minute, Max: 8 * time.Hour}
		datetime.DurationPicker(length, opts).OnChange(func() { fmt.Println("length", length.Peek()) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCronEditor() {
	expr := ui.NewSignal("0 9 * * MON-FRI")
	view := func() {
		datetime.CronEditor(expr, datetime.CronEditorOptions{Location: time.Local}).OnChange(func() {
			if _, err := datetime.ParseCron(expr.Peek()); err == nil {
				fmt.Println("schedule", expr.Peek())
			}
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleRelativeTime() {
	posted := ui.NewSignal(time.Date(2026, time.October, 5, 9, 0, 0, 0, time.Local))
	view := func() {
		datetime.RelativeTime(posted.Get, datetime.RelativeTimeOptions{Location: time.Local})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleCountdown() {
	deadline := ui.NewSignal(time.Date(2026, time.December, 31, 23, 59, 59, 0, time.Local))
	view := func() {
		datetime.Countdown(deadline.Get, datetime.CountdownOptions{OnFinish: func() { fmt.Println("happy new year") }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleStopwatch() {
	sw := ui.NewSignalFunc(datetime.StopwatchState{}, nil)
	view := func() {
		datetime.Stopwatch(sw, datetime.StopwatchOptions{}).OnChange(func() { fmt.Println("laps", len(sw.Peek().Laps)) })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
