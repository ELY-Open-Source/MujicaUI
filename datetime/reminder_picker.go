package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// ReminderPickerOptions configure a ReminderPicker; all are read once.
type ReminderPickerOptions struct {
	// Choices are the lead times offered; empty uses defaults.
	Choices []time.Duration
	// Max limits how many are set; zero means any.
	Max   int
	Label string
}

var reminderDefaults = []time.Duration{0, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour, 24 * time.Hour, 7 * 24 * time.Hour}

// ReminderPicker toggles reminder lead times in value, kept in choice order; the caller makes value with ui.NewSignalFunc.
func ReminderPicker(value *ui.Signal[[]time.Duration], opts ReminderPickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("ReminderPicker", opts.Label)))
	}
	choices := slices.Clone(opts.Choices)
	if len(choices) == 0 {
		choices = reminderDefaults
	}
	for i, d := range choices {
		if d < 0 || d%time.Minute != 0 || slices.Contains(choices[:i], d) {
			panic(fmt.Sprintf("mujica: ReminderPicker choice %v is negative, sub-minute or repeated", d))
		}
	}
	ui.Effect(func() {
		now := value.Get()
		for _, d := range now {
			if !slices.Contains(choices, d) {
				panic(fmt.Sprintf("mujica: ReminderPicker value %v is not a choice", d))
			}
		}
		if opts.Max < 0 || opts.Max > 0 && len(now) > opts.Max {
			panic(fmt.Sprintf("mujica: ReminderPicker Max %d is negative or below the value", opts.Max))
		}
	})
	items := func() []input.ToggleItem[time.Duration] {
		now := value.Get()
		full := opts.Max > 0 && len(now) >= opts.Max
		out := make([]input.ToggleItem[time.Duration], len(choices))
		for i, d := range choices {
			out[i] = input.ToggleItem[time.Duration]{Value: d, Label: ReminderText(d), Disabled: full && !slices.Contains(now, d)}
		}
		return out
	}
	return input.ToggleGroup(value, items, input.ToggleGroupOptions{Multiple: true, AllowEmpty: true, Vertical: true,
		Label: cmp.Or(opts.Label, core.Msg("reminder_picker.label"))}).
		// Given first, so that the caller sees the order of the choices.
		OnChange(func() {
			now := slices.Clone(value.Peek())
			slices.SortFunc(now, func(a, b time.Duration) int { return slices.Index(choices, a) - slices.Index(choices, b) })
			value.Set(now)
			slog.Debug("mujica: reminder_picker change", "value", now)
		})
}

// ReminderText words a lead time, as "15 minutes before".
func ReminderText(d time.Duration) string {
	switch {
	case d == 0:
		return core.Msg("reminder_picker.at_start")
	case d%(7*24*time.Hour) == 0:
		return core.CalendarCount("reminder_picker.weeks", int(d/(7*24*time.Hour)))
	case d%(24*time.Hour) == 0:
		return core.CalendarCount("reminder_picker.days", int(d/(24*time.Hour)))
	case d%time.Hour == 0:
		return core.CalendarCount("reminder_picker.hours", int(d/time.Hour))
	}
	return core.CalendarCount("reminder_picker.minutes", int(d/time.Minute))
}
