package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// DurationPickerOptions configure a DurationPicker; all are read once.
type DurationPickerOptions struct {
	// Seconds adds a seconds field.
	Seconds bool
	// Min and Max bound the duration; zero Max means 99:59:59.
	Min, Max time.Duration
	Label    string
}

// DurationPicker edits value in hours, minutes and seconds within a range.
func DurationPicker(value *ui.Signal[time.Duration], opts DurationPickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("DurationPicker", opts.Label)))
	}
	hi := opts.Max
	if hi == 0 {
		hi = 99*time.Hour + 59*time.Minute + 59*time.Second
	}
	unit := time.Minute
	if opts.Seconds {
		unit = time.Second
	}
	if opts.Min < 0 || hi < opts.Min {
		panic(fmt.Sprintf("mujica: DurationPicker range %v..%v is not valid", opts.Min, hi))
	}
	var draft [3]*ui.Signal[float64]
	for i, v := range durationParts(value.Peek()) {
		draft[i] = ui.NewSignal(v)
	}
	reset := func(to time.Duration) {
		for i, v := range durationParts(to) {
			draft[i].Set(v)
		}
	}
	ui.Watch(func() time.Duration {
		v := value.Get()
		if v < 0 || v%unit != 0 {
			panic(fmt.Sprintf("mujica: DurationPicker value %v is negative or finer than the fields", v))
		}
		return v
	}, func(v, _ time.Duration) { reset(v) })
	total := func() time.Duration {
		return time.Duration(draft[0].Get())*time.Hour + time.Duration(draft[1].Get())*time.Minute + time.Duration(draft[2].Get())*time.Second
	}
	problem := func() string {
		if v := total(); v < opts.Min || v > hi {
			return fmt.Sprintf(core.Msg("duration_picker.range"), DurationText(opts.Min), DurationText(hi))
		}
		return ""
	}
	d := core.Density()
	root := ui.Column().Style(s.Gap(d.Unit())).Role(ui.RoleGroup).Label(cmp.Or(opts.Label, core.Msg("duration_picker.label")))
	commit := func() {
		from, to := value.Peek(), total()
		if to == from || problem() != "" {
			return
		}
		slog.Debug("mujica: duration_picker change", "from", from, "to", to)
		value.Set(to)
		root.SetChanged()
		if v := value.Peek(); v != to {
			// The caller answered with another value.
			reset(v)
		}
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			fields := []struct {
				key string
				max float64
			}{{"duration_picker.hours", math.Floor(hi.Hours())}, {"duration_picker.minutes", 59}, {"duration_picker.seconds", 59}}
			if !opts.Seconds {
				fields = fields[:2]
			}
			for i, f := range fields {
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(d.ControlHeight() * 3.2)).Children(func() {
						field, _ := input.NumberInput(draft[i], input.NumberInputOptions{Min: 0, Max: f.max, Label: core.Msg(f.key)})
						field.OnChange(commit)
					})
					ui.Text(core.Msg(f.key + "_unit")).Style(s.TextColor(s.Palette.TextMuted))
				})
			}
		})
		core.DatetimeError(problem)
	})
}

func durationParts(v time.Duration) [3]float64 {
	return [3]float64{float64(v / time.Hour), float64(v % time.Hour / time.Minute), float64(v % time.Minute / time.Second)}
}

// DurationText words a duration, as "1 h 30 min".
func DurationText(v time.Duration) string {
	p := durationParts(v)
	s := ""
	for i, key := range []string{"duration_picker.hours_unit", "duration_picker.minutes_unit", "duration_picker.seconds_unit"} {
		if p[i] > 0 || i == 1 && s == "" && p[2] == 0 {
			if s != "" {
				s += " "
			}
			s += fmt.Sprintf("%d %s", int(p[i]), core.Msg(key))
		}
	}
	return s
}
