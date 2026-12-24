package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// YearPickerOptions configure a YearPicker.
type YearPickerOptions struct {
	// Min and Max bound the years chosen; zero leaves a side open.
	Min, Max int
	// DisableYear marks years that cannot be chosen; it may read signals.
	DisableYear func(int) bool
	Clearable   bool
	// Today marks the current year; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup and clearing.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}

// YearPicker chooses a year into value from a decade page; zero is none.
func YearPicker(value *ui.Signal[int], opts YearPickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("YearPicker", opts.Label)))
	}
	today := core.DatetimeToday(opts.Today)
	decade := func(o int) int { return o / 10 * 10 }
	var root ui.Element
	choose := func(to int) {
		if from := value.Peek(); to != from {
			slog.Debug("mujica: year_picker change", "from", from, "to", to)
			value.Set(to)
			root.SetChanged()
		}
	}
	placeholder := core.Msg("year_picker.placeholder")
	root = datetimeGridPicker(datetimeGridField{
		text: func() string {
			v := value.Get()
			if v < 0 || opts.Min < 0 || opts.Max < 0 || opts.Min != 0 && opts.Max != 0 && opts.Min > opts.Max {
				panic(fmt.Sprintf("mujica: YearPicker value %d or range %d..%d is not valid", v, opts.Min, opts.Max))
			}
			if v == 0 {
				return ""
			}
			return strconv.Itoa(v)
		},
		placeholder: placeholder, label: cmp.Or(opts.Label, placeholder), clearable: opts.Clearable, readOnly: opts.ReadOnly,
		home: func() int { return cmp.Or(value.Get(), today().Year) },
	}, datetimeGridConfig{
		pageOf:  func(o int) (int, int) { return decade(o) - 1, 12 },
		cols:    3,
		page:    10,
		title:   func(start int) string { return fmt.Sprintf("%d – %d", start+1, start+10) },
		prev:    core.Msg("year_picker.prev"),
		next:    core.Msg("year_picker.next"),
		text:    strconv.Itoa,
		label:   strconv.Itoa,
		chosen:  func(o int) bool { return o == value.Get() },
		current: func(o int) bool { return o == today().Year },
		enabled: func(o int) bool {
			return o > 0 && (opts.Min == 0 || o >= opts.Min) && (opts.Max == 0 || o <= opts.Max) &&
				(opts.DisableYear == nil || !opts.DisableYear(o))
		},
		muted: func(o, start int) bool { return o == start || o == start+11 },
	}, choose, func() { choose(0) })
	return root
}
