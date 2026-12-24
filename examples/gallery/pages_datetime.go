package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

const dtCategory = "Date & Time"

var datetimePages = []page{
	{ID: "051", Name: "Calendar", ZhName: "日历", Category: dtCategory, Demo: dtCalendarDemo,
		Code: dtCalendarCode, Keys: "Tab enters the days; arrows move by day and week; PageUp/PageDown by month, with Shift by year; Home/End go to the first and last day; Enter or Space chooses."},
	{ID: "052", Name: "DatePicker", ZhName: "日期选择器", Category: dtCategory, Demo: dtDatePickerDemo,
		Code: dtDatePickerCode, Keys: "Type a date and press Enter, or leave the field, to commit; Down opens the calendar; in it arrows, PageUp/PageDown, Enter choose and Escape closes."},
	{ID: "053", Name: "DateRangePicker", ZhName: "日期范围选择器", Category: dtCategory, Demo: dtDateRangeDemo,
		Code: dtDateRangeCode, Keys: "Enter, Space or Down opens; Enter picks the start, then the end; Tab reaches Clear, Cancel and Confirm; Escape discards the draft."},
	{ID: "054", Name: "TimePicker", ZhName: "时间选择器", Category: dtCategory, Demo: dtTimePickerDemo,
		Code: dtTimePickerCode, Keys: "Tab enters the segments; Left/Right move between them; Up/Down step; digits type; A/P set the period; Alt+Down or the clock button opens the lists."},
	{ID: "055", Name: "TimeRangePicker", ZhName: "时间范围选择器", Category: dtCategory, Demo: dtTimeRangeDemo,
		Code: dtTimeRangeCode, Keys: "Each end works as a TimePicker; Tab moves from the start to the end."},
	{ID: "056", Name: "DateTimePicker", ZhName: "日期时间选择器", Category: dtCategory, Demo: dtDateTimeDemo,
		Code: dtDateTimeCode, Keys: "Enter, Space or Down opens; the calendar and time segments work as in DatePicker and TimePicker; Tab reaches Cancel and Confirm; Escape cancels."},
	{ID: "057", Name: "MonthPicker", ZhName: "月份选择器", Category: dtCategory, Demo: dtMonthDemo,
		Code: dtMonthCode, Keys: "Enter, Space or Down opens; arrows move by month and row; PageUp/PageDown by year; Enter chooses; Escape closes."},
	{ID: "058", Name: "YearPicker", ZhName: "年份选择器", Category: dtCategory, Demo: dtYearDemo,
		Code: dtYearCode, Keys: "Enter, Space or Down opens; arrows move by year and row; PageUp/PageDown by decade; Enter chooses; Escape closes."},
}

// dtSection lays out a captioned block of a demo.
func dtSection(title string, fn func()) {
	k := core.Tokens()
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
		fn()
	})
}

// dtStates lays labeled variants side by side.
func dtStates(fn func(state func(name string, body func()))) {
	k := core.Tokens()
	ui.Row().Style(s.Gap(24), s.Wrap(true), s.Align(s.Start)).Children(func() {
		fn(func(name string, body func()) {
			ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
				ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
				body()
			})
		})
	})
}

func dtControls(fn func()) {
	ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Center)).Children(fn)
}

var dtWeekStarts = []string{"Locale", "Sunday", "Monday", "Saturday"}

func dtWeekStart(v string) datetime.WeekStart {
	for i, n := range dtWeekStarts {
		if n == v {
			return datetime.WeekStart(i)
		}
	}
	panic("gallery: unknown week start " + v)
}

func dtToday() core.Date { return core.DateOf(ui.Current().Now()) }

type dtCalendarKey struct {
	weekStart       string
	weekends, bound bool
}

func dtCalendarDemo(log func(string)) {
	day, weekStart := ui.NewSignal(dtToday()), ui.NewSignal("Locale")
	weekends, bound, frozen := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	dtSection("Calendar", func() {
		dtControls(func() {
			ui.Select(weekStart, dtWeekStarts)
			ui.Checkbox(weekends, "Disable weekends")
			ui.Checkbox(bound, "Only this month")
			ui.Checkbox(frozen, "Disabled")
		})
		ui.DynamicOn(func() dtCalendarKey { return dtCalendarKey{weekStart.Get(), weekends.Get(), bound.Get()} }, func(k dtCalendarKey) {
			opts := datetime.CalendarOptions{WeekStart: dtWeekStart(k.weekStart), Label: "Calendar demo"}
			if k.weekends {
				opts.DisableDate = func(d core.Date) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }
			}
			if k.bound {
				now := dtToday()
				first := core.Date{Year: now.Year, Month: now.Month, Day: 1}
				last := first.AddMonths(1).AddDays(-1)
				opts.Min, opts.Max = func() core.Date { return first }, func() core.Date { return last }
			}
			datetime.Calendar(day, opts).Disabled(frozen.Get).OnChange(func() { log("Calendar changed: " + day.Peek().String()) })
		})
	})
}

func dtDatePickerDemo(log func(string)) {
	today := dtToday()
	a, b, d := ui.NewSignal(today), ui.NewSignal(core.Date{}), ui.NewSignal(today)
	clearable, slash := ui.NewSignal(true), ui.NewSignal(false)
	layout := func() string {
		if slash.Get() {
			return "02/01/2006"
		}
		return ""
	}
	dtSection("DatePicker", func() {
		dtControls(func() {
			ui.Checkbox(clearable, "Clearable")
			ui.Checkbox(slash, "Layout 02/01/2006")
		})
		ui.DynamicOn(clearable.Get, func(can bool) {
			dtStates(func(state func(string, func())) {
				state("Default", func() {
					root, _ := datetime.DatePicker(a, datetime.DatePickerOptions{Label: "Due date", Layout: layout, Clearable: can})
					root.OnChange(func() { log("DatePicker changed: " + a.Peek().String()) })
				})
				state("Next 30 days only", func() {
					last := today.AddDays(30)
					opts := datetime.DatePickerOptions{Label: "Delivery", Layout: layout, Clearable: can,
						Min: func() core.Date { return today }, Max: func() core.Date { return last }}
					root, _ := datetime.DatePicker(b, opts)
					root.OnChange(func() { log("DatePicker (bounded) changed: " + b.Peek().String()) })
				})
				state("Read-only", func() {
					datetime.DatePicker(d, datetime.DatePickerOptions{Label: "Signed on", Layout: layout, ReadOnly: func() bool { return true }})
				})
				state("Disabled", func() {
					root, _ := datetime.DatePicker(d, datetime.DatePickerOptions{Label: "Locked", Layout: layout})
					root.Disabled(true)
				})
			})
		})
	})
}

func dtDateRangeDemo(log func(string)) {
	a := ui.NewSignal(datetime.DateRange{})
	noTuesdays, frozen, fromThisWeek := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	dtSection("DateRangePicker", func() {
		dtControls(func() {
			ui.Checkbox(noTuesdays, "Tuesdays unavailable")
			ui.Checkbox(fromThisWeek, "Start from today")
			ui.Checkbox(frozen, "Disabled")
		})
		ui.DynamicOn(noTuesdays.Get, func(closed bool) {
			opts := datetime.DateRangePickerOptions{Label: "Stay", OnCancel: func() { log("DateRangePicker canceled") },
				Min: func() core.Date {
					if fromThisWeek.Get() {
						return dtToday()
					}
					return core.Date{}
				}}
			if closed {
				opts.DisableDate = func(d core.Date) bool { return d.Weekday() == time.Tuesday }
			}
			datetime.DateRangePicker(a, opts).Disabled(frozen.Get).OnChange(func() {
				v := a.Peek()
				log(fmt.Sprintf("DateRangePicker changed: %v – %v (%d days)", v.Start, v.End, v.Days()))
			})
		})
	})
}

type dtTimeKey struct {
	seconds, hour12 bool
	step            string
}

func dtTimePickerDemo(log func(string)) {
	a := ui.NewSignal(datetime.TimeOfDay{Hour: 9, Minute: 30})
	b := ui.NewSignal(datetime.TimeOfDay{Hour: 10})
	seconds, hour12, step := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("1")
	dtSection("TimePicker", func() {
		dtControls(func() {
			ui.Checkbox(seconds, "Seconds")
			ui.Checkbox(hour12, "12-hour")
			ui.Text("Minute step")
			ui.Select(step, []string{"1", "5", "15", "30"})
		})
		ui.DynamicOn(func() dtTimeKey { return dtTimeKey{seconds.Get(), hour12.Get(), step.Get()} }, func(k dtTimeKey) {
			minutes := 0
			if _, err := fmt.Sscan(k.step, &minutes); err != nil {
				panic(err)
			}
			base := datetime.TimePickerOptions{Seconds: k.seconds, Hour12: k.hour12, MinuteStep: minutes}
			dtStates(func(state func(string, func())) {
				state("Any time", func() {
					o := base
					o.Label = "Alarm"
					datetime.TimePicker(a, o).OnChange(func() { log("TimePicker changed: " + a.Peek().String()) })
				})
				state("Office hours 09:00–18:00", func() {
					o := base
					o.Label, o.Min, o.Max = "Meeting", datetime.TimeOfDay{Hour: 9}, datetime.TimeOfDay{Hour: 18}
					datetime.TimePicker(b, o).OnChange(func() { log("TimePicker (bounded) changed: " + b.Peek().String()) })
				})
				state("Read-only", func() {
					o := base
					o.Label, o.ReadOnly = "Logged at", func() bool { return true }
					datetime.TimePicker(a, o)
				})
				state("Disabled", func() {
					o := base
					o.Label = "Locked"
					datetime.TimePicker(a, o).Disabled(true)
				})
			})
		})
	})
}

func dtTimeRangeDemo(log func(string)) {
	v := ui.NewSignal(datetime.TimeRange{Start: datetime.TimeOfDay{Hour: 9}, End: datetime.TimeOfDay{Hour: 17}})
	overnight := ui.NewSignal(false)
	dtSection("TimeRangePicker", func() {
		dtControls(func() {
			ui.Checkbox(overnight, "Allow overnight").OnChange(func() {
				if r := v.Peek(); !overnight.Peek() && r.Overnight() {
					v.Set(datetime.TimeRange{Start: r.End, End: r.Start})
					log("TimeRangePicker swapped ends: overnight turned off")
				}
			})
		})
		ui.DynamicOn(overnight.Get, func(allow bool) {
			opts := datetime.TimeRangePickerOptions{Label: "Opening hours", AllowOvernight: allow, MinuteStep: 15}
			datetime.TimeRangePicker(v, opts).OnChange(func() {
				r := v.Peek()
				log(fmt.Sprintf("TimeRangePicker changed: %v – %v overnight=%v", r.Start, r.End, r.Overnight()))
			})
		})
	})
}

var dtZones = []string{"Local", "UTC", "Asia/Shanghai", "America/New_York", "Europe/London"}

type dtZoneKey struct {
	zone   string
	hour12 bool
}

func dtDateTimeDemo(log func(string)) {
	v := ui.NewSignal(time.Time{})
	zone, hour12 := ui.NewSignal("Local"), ui.NewSignal(false)
	dtSection("DateTimePicker", func() {
		dtControls(func() {
			ui.Text("Time zone")
			ui.Select(zone, dtZones)
			ui.Checkbox(hour12, "12-hour")
		})
		ui.DynamicOn(func() dtZoneKey { return dtZoneKey{zone.Get(), hour12.Get()} }, func(k dtZoneKey) {
			loc, err := time.LoadLocation(k.zone)
			if err != nil {
				panic(err)
			}
			opts := datetime.DateTimePickerOptions{Label: "Meeting", Location: loc, Hour12: k.hour12,
				OnCancel: func() { log("DateTimePicker canceled") }}
			datetime.DateTimePicker(v, opts).OnChange(func() { log("DateTimePicker changed: " + v.Peek().Format(time.RFC3339)) })
		})
		ui.Text("Try 2026-03-08 02:30 in America/New_York: the picker reports the DST gap.").
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(core.Tokens().TextMuted))
	})
}

func dtMonthDemo(log func(string)) {
	v := ui.NewSignal(datetime.YearMonth{})
	clearable, past := ui.NewSignal(true), ui.NewSignal(false)
	dtSection("MonthPicker", func() {
		dtControls(func() {
			ui.Checkbox(clearable, "Clearable")
			ui.Checkbox(past, "Past months only")
		})
		ui.DynamicOn(func() [2]bool { return [2]bool{clearable.Get(), past.Get()} }, func(k [2]bool) {
			opts := datetime.MonthPickerOptions{Label: "Billing month", Clearable: k[0],
				DisableMonth: func(m datetime.YearMonth) bool { return m.Month == time.February }}
			if k[1] {
				now := dtToday()
				opts.Max = datetime.YearMonth{Year: now.Year, Month: now.Month}
			}
			dtStates(func(state func(string, func())) {
				state("February unavailable", func() {
					datetime.MonthPicker(v, opts).OnChange(func() { log("MonthPicker changed: " + v.Peek().String()) })
				})
				state("Read-only", func() {
					datetime.MonthPicker(v, datetime.MonthPickerOptions{Label: "Closed month", ReadOnly: func() bool { return true }})
				})
				state("Disabled", func() {
					datetime.MonthPicker(v, datetime.MonthPickerOptions{Label: "Locked"}).Disabled(true)
				})
			})
		})
	})
}

func dtYearDemo(log func(string)) {
	// A clock before the first vintage would leave the range empty.
	year := max(dtToday().Year, 1990)
	v, clearable := ui.NewSignal(year), ui.NewSignal(true)
	dtSection("YearPicker", func() {
		dtControls(func() { ui.Checkbox(clearable, "Clearable") })
		ui.DynamicOn(clearable.Get, func(can bool) {
			opts := datetime.YearPickerOptions{Label: "Vintage", Min: 1990, Max: year, Clearable: can,
				DisableYear: func(y int) bool { return y == 2020 }}
			dtStates(func(state func(string, func())) {
				state("1990 to now, 2020 unavailable", func() {
					datetime.YearPicker(v, opts).OnChange(func() { log(fmt.Sprintf("YearPicker changed: %d", v.Peek())) })
				})
				state("Read-only", func() {
					datetime.YearPicker(v, datetime.YearPickerOptions{Label: "Founded", ReadOnly: func() bool { return true }})
				})
				state("Disabled", func() {
					datetime.YearPicker(v, datetime.YearPickerOptions{Label: "Locked"}).Disabled(true)
				})
			})
		})
	})
}
