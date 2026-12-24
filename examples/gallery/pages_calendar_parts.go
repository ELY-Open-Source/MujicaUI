package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var calColors = []string{"Accent", "Info", "Success", "Warning", "Danger", "Neutral"}

func calChipDemo(log func(string)) {
	color := ui.NewSignal("Accent")
	inline, selected, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	dtSection("EventChip", func() {
		dtControls(func() {
			input.Select(color, calOptions(calColors), input.SelectOptions{Label: "Color"})
			input.Checkbox(inline, "Inline", input.CheckboxOptions{})
			input.Checkbox(selected, "Selected", input.CheckboxOptions{})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		base := calSample(ui.Current().Now())[0]
		ev := func() datetime.CalendarEvent {
			e := base
			e.Color = datetime.EventColor(slices.Index(calColors, color.Get()))
			return e
		}
		ui.Box().Style(s.Width(240)).Children(func() {
			ui.DynamicOn(inline.Get, func(flat bool) {
				opts := datetime.EventChipOptions{Location: time.Local, Inline: flat, Selected: selected.Get}
				datetime.EventChip(ev, func() { log("clicked " + base.Title) }, opts).Disabled(disabled.Get)
			})
		})
	})
}

func calEditorDemo(log func(string)) {
	ev := ui.NewSignalFunc(calSample(ui.Current().Now())[0], nil)
	disabled := ui.NewSignal(false)
	dtSection("EventEditor", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		datetime.EventEditor(ev, datetime.EventEditorOptions{Location: time.Local,
			OnSave: func() {
				e := ev.Peek()
				log(fmt.Sprintf("saved %q %s, %d guests", e.Title, e.Start.Format("Jan 2 15:04"), len(e.Attendees)))
			},
			OnCancel: func() { log("canceled") }}).Disabled(disabled.Get)
	})
}

func calPopoverDemo(log func(string)) {
	open, readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	now := ui.Current().Now()
	dtSection("EventPopover", func() {
		dtControls(func() {
			input.Checkbox(readOnly, "Read-only", input.CheckboxOptions{})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		e := calSample(now)[0]
		e.Attendees = []datetime.Attendee{{ID: "sakiko", Name: "Sakiko", Status: datetime.AttendeeAccepted, Organizer: true}, {ID: "mutsumi", Name: "Mutsumi"}}
		e.Reminders = []time.Duration{15 * time.Minute}
		ev := func() datetime.CalendarEvent { return e }
		ui.Box().Style(s.Width(240)).Children(func() {
			chip := datetime.EventChip(ev, func() {
				open.Set(true)
				log("opened popover")
			}, datetime.EventChipOptions{Location: time.Local}).Disabled(disabled.Get)
			datetime.EventPopover(chip, open, ev, datetime.EventPopoverOptions{Location: time.Local, ReadOnly: readOnly.Get, Disabled: disabled.Get,
				OnEdit:   func() { log("edit " + e.ID) },
				OnDelete: func() { log("delete " + e.ID) }})
		})
	})
}

func calNowDemo(func(string)) {
	dtSection("CurrentTimeIndicator", func() {
		ui.Box().Style(s.Size(320, 240), s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Children(func() {
			datetime.CurrentTimeIndicator(datetime.CurrentTimeIndicatorOptions{Location: time.Local})
		})
	})
}

func calRecurrenceDemo(log func(string)) {
	rule := ui.NewSignalFunc(datetime.Recurrence{}, nil)
	disabled := ui.NewSignal(false)
	start := dtToday()
	dtSection("RecurrenceEditor", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		opts := datetime.RecurrenceEditorOptions{Start: func() core.Date { return start }}
		datetime.RecurrenceEditor(rule, opts).Disabled(disabled.Get).OnChange(func() {
			r := rule.Peek()
			log(datetime.RecurrenceSummary(r) + strings.TrimSpace(" "+datetime.RecurrenceProblem(r, start)))
		})
	})
}

func calAvailabilityDemo(log func(string)) {
	grid := func(seed int) [][]bool {
		g := make([][]bool, 5)
		for i := range g {
			g[i] = make([]bool, 18)
			for j := range g[i] {
				g[i][j] = (i*7+j*3+seed)%4 == 0
			}
		}
		return g
	}
	today := dtToday()
	days := []core.Date{today, today.AddDays(1), today.AddDays(2), today.AddDays(3), today.AddDays(4)}
	mine, theirs := ui.NewSignalFunc(grid(2), nil), grid(1)
	others, frozen := ui.NewSignal(true), ui.NewSignal(false)
	dtSection("AvailabilityPicker", func() {
		dtControls(func() {
			input.Checkbox(others, "Show Mutsumi", input.CheckboxOptions{})
			input.Checkbox(frozen, "Disabled", input.CheckboxOptions{})
		})
		opts := datetime.AvailabilityPickerOptions{Days: days, Others: func() []datetime.AvailabilityPerson {
			if !others.Get() {
				return nil
			}
			return []datetime.AvailabilityPerson{{Name: "Mutsumi", Free: theirs}}
		}}
		datetime.AvailabilityPicker(mine, opts).Disabled(frozen.Get).OnChange(func() {
			n := 0
			for _, d := range mine.Peek() {
				for _, v := range d {
					if v {
						n++
					}
				}
			}
			log(fmt.Sprintf("%d free slots", n))
		})
	})
}

func calTimezoneDemo(log func(string)) {
	zone, disabled := ui.NewSignal("Asia/Shanghai"), ui.NewSignal(false)
	dtSection("TimezoneSelect", func() {
		dtControls(func() { input.Checkbox(disabled, "Disabled", input.CheckboxOptions{}) })
		datetime.TimezoneSelect(zone, datetime.TimezoneSelectOptions{}).Disabled(disabled.Get).
			OnChange(func() { log("zone " + zone.Peek()) })
	})
}

func calReminderDemo(log func(string)) {
	v := ui.NewSignalFunc([]time.Duration{15 * time.Minute}, slices.Equal[[]time.Duration])
	limit, disabled := ui.NewSignal("0"), ui.NewSignal(false)
	dtSection("ReminderPicker", func() {
		dtControls(func() {
			input.Select(limit, calOptions([]string{"0", "2", "3"}), input.SelectOptions{Label: "Max (0 = any)"}).OnChange(func() {
				if n := calAtoi(limit.Peek()); n > 0 && len(v.Peek()) > n {
					v.Set(v.Peek()[:n:n])
				}
			})
			input.Checkbox(disabled, "Disabled", input.CheckboxOptions{})
		})
		ui.DynamicOn(limit.Get, func(n string) {
			datetime.ReminderPicker(v, datetime.ReminderPickerOptions{Max: calAtoi(n)}).Disabled(disabled.Get).
				OnChange(func() { log(fmt.Sprint("reminders ", v.Peek())) })
		})
	})
}

func calAttendeeDemo(log func(string)) {
	people := func() []datetime.Attendee {
		return []datetime.Attendee{{ID: "sakiko", Name: "Sakiko Togawa", Status: datetime.AttendeeAccepted, Organizer: true},
			{ID: "mutsumi", Name: "Mutsumi Wakaba", Status: datetime.AttendeeTentative}, {ID: "uika", Name: "Uika Misumi", Status: datetime.AttendeeDeclined},
			{ID: "nyamu", Name: "Nyamu Yuutenji", Email: "nyamu@example.com"}}
	}
	list := ui.NewSignalFunc(people(), nil)
	removable := ui.NewSignal(true)
	dtSection("AttendeeList", func() {
		dtControls(func() {
			input.Checkbox(removable, "Removable", input.CheckboxOptions{})
			input.Button("Reset", func() {
				list.Set(people())
				log("reset")
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		})
		ui.DynamicOn(removable.Get, func(can bool) {
			datetime.AttendeeList(list.Get, datetime.AttendeeListOptions{Removable: can, OnRemove: func(id string) {
				all := list.Peek()
				i := slices.IndexFunc(all, func(a datetime.Attendee) bool { return a.ID == id })
				log("removed " + all[i].Name)
				list.Set(slices.Delete(slices.Clone(all), i, i+1))
			}})
		})
	})
}
