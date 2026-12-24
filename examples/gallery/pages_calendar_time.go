package main

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func calWeekPickerDemo(log func(string)) {
	week := ui.NewSignal(core.Date{})
	weekStart, disabled := ui.NewSignal("Locale"), ui.NewSignal(false)
	dtSection("WeekPicker", func() {
		dtControls(func() {
			input.Select(weekStart, calOptions(calWeekStarts), input.SelectOptions{Label: "Week start"}).OnChange(func() {
				week.Set(core.Date{})
				log("week start " + weekStart.Peek() + ", value cleared")
			})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		opts := datetime.WeekPickerOptions{WeekStart: func() datetime.WeekStart { return calWeekStart(weekStart.Get()) }, Clearable: true}
		datetime.WeekPicker(week, opts).Disabled(disabled.Get).OnChange(func() { log("week of " + week.Peek().String()) })
	})
}

func calDurationDemo(log func(string)) {
	v := ui.NewSignal(90 * time.Minute)
	seconds, disabled := ui.NewSignal(false), ui.NewSignal(false)
	dtSection("DurationPicker", func() {
		dtControls(func() {
			input.Checkbox(seconds, "Seconds", input.CheckboxOptions{})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		ui.DynamicOn(seconds.Get, func(fine bool) {
			opts := datetime.DurationPickerOptions{Seconds: fine, Min: 15 * time.Minute, Max: 8 * time.Hour}
			datetime.DurationPicker(v, opts).Disabled(disabled.Get).OnChange(func() { log("duration " + v.Peek().String()) })
		})
	})
}

func calCronDemo(log func(string)) {
	expr, disabled := ui.NewSignal("*/15 9-17 * * MON-FRI"), ui.NewSignal(false)
	dtSection("CronEditor", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		datetime.CronEditor(expr, datetime.CronEditorOptions{Location: time.Local}).Disabled(disabled.Get).OnChange(func() {
			if _, err := datetime.ParseCron(expr.Peek()); err != nil {
				log("invalid: " + expr.Peek())
			} else {
				log("schedule " + expr.Peek())
			}
		})
	})
}

func calRelativeDemo(log func(string)) {
	c := ui.Current()
	at := ui.NewSignal(c.Now())
	dtSection("RelativeTime", func() {
		dtControls(func() {
			for _, b := range []struct {
				label string
				d     time.Duration
			}{{"Now", 0}, {"5 minutes ago", -5 * time.Minute}, {"In 3 hours", 3 * time.Hour}, {"40 days ago", -40 * 24 * time.Hour}} {
				input.Button(b.label, func() {
					at.Set(c.Now().Add(b.d))
					log("time set: " + b.label)
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			}
		})
		datetime.RelativeTime(at.Get, datetime.RelativeTimeOptions{Location: time.Local})
	})
}

func calCountdownDemo(log func(string)) {
	c := ui.Current()
	deadline := ui.NewSignal(c.Now().Add(10 * time.Second))
	words := ui.NewSignal(false)
	dtSection("Countdown", func() {
		dtControls(func() {
			input.Button("Restart 10 s", func() {
				deadline.Set(c.Now().Add(10 * time.Second))
				log("restarted")
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			input.Checkbox(words, "Words", input.CheckboxOptions{})
		})
		datetime.Countdown(deadline.Get, datetime.CountdownOptions{OnFinish: func() { log("finished") },
			Format: func() datetime.CountdownFormat {
				if words.Get() {
					return datetime.CountdownWords
				}
				return datetime.CountdownClock
			}})
	})
}

func calStopwatchDemo(log func(string)) {
	c := ui.Current()
	sw := ui.NewSignalFunc(datetime.StopwatchState{}, nil)
	disabled := ui.NewSignal(false)
	dtSection("Stopwatch", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		datetime.Stopwatch(sw, datetime.StopwatchOptions{}).Disabled(disabled.Get).OnChange(func() {
			v := sw.Peek()
			state := "paused"
			if v.Running() {
				state = "running"
			}
			log(state + ", " + datetime.StopwatchText(v.Elapsed(c.Now())))
		})
	})
}
