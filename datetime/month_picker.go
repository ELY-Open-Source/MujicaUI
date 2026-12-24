package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// YearMonth is a month of a year. The zero value means no month.
type YearMonth struct {
	Year  int
	Month time.Month
}

// IsZero reports whether m is the empty month.
func (m YearMonth) IsZero() bool { return m == YearMonth{} }

// String formats m as 2006-01, or "" when empty.
func (m YearMonth) String() string {
	if m.IsZero() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d", m.Year, m.Month)
}

func (m YearMonth) ordinal() int { return m.Year*12 + int(m.Month) - 1 }

func yearMonthOf(o int) YearMonth {
	y := o / 12
	if o < 0 && o%12 != 0 {
		y--
	}
	return YearMonth{y, time.Month(o-y*12) + 1}
}

// MonthPickerOptions configure a MonthPicker.
type MonthPickerOptions struct {
	// Min and Max bound the months chosen; zero leaves a side open.
	Min, Max YearMonth
	// DisableMonth marks months that cannot be chosen; it may read signals.
	DisableMonth func(YearMonth) bool
	Clearable    bool
	// Today marks the current month; zero uses the window's clock.
	Today core.Date
	// ReadOnly follows and keeps the field focusable and copyable but blocks the popup and clearing.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}

// MonthPicker chooses a month into value from a year page.
func MonthPicker(value *ui.Signal[YearMonth], opts MonthPickerOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("MonthPicker", opts.Label)))
	}
	check := func(m YearMonth) {
		if !m.IsZero() && (m.Month < time.January || m.Month > time.December) {
			panic(fmt.Sprintf("mujica: MonthPicker month %v is not valid", m))
		}
	}
	check(opts.Min)
	check(opts.Max)
	if !opts.Min.IsZero() && !opts.Max.IsZero() && opts.Min.ordinal() > opts.Max.ordinal() {
		panic(fmt.Sprintf("mujica: MonthPicker Min %v is after Max %v", opts.Min, opts.Max))
	}
	today := core.DatetimeToday(opts.Today)
	now := func() int { return YearMonth{today().Year, today().Month}.ordinal() }
	title := func(m YearMonth) string { return core.DatetimeMonthTitle(m.Year, m.Month) }
	var root ui.Element
	choose := func(to YearMonth) {
		if from := value.Peek(); to != from {
			slog.Debug("mujica: month_picker change", "from", from, "to", to)
			value.Set(to)
			root.SetChanged()
		}
	}
	placeholder := core.Msg("month_picker.placeholder")
	root = datetimeGridPicker(datetimeGridField{
		text: func() string {
			m := value.Get()
			check(m)
			if m.IsZero() {
				return ""
			}
			return title(m)
		},
		placeholder: placeholder, label: cmp.Or(opts.Label, placeholder), clearable: opts.Clearable, readOnly: opts.ReadOnly,
		home: func() int {
			if m := value.Get(); !m.IsZero() {
				return m.ordinal()
			}
			return now()
		},
	}, datetimeGridConfig{
		pageOf:  func(o int) (int, int) { return yearMonthOf(o).Year * 12, 12 },
		cols:    3,
		page:    12,
		title:   func(start int) string { return fmt.Sprintf(core.Msg("month_picker.year"), yearMonthOf(start).Year) },
		prev:    core.Msg("calendar.prev_year"),
		next:    core.Msg("calendar.next_year"),
		text:    func(o int) string { return core.DatetimeMonthName(yearMonthOf(o).Month) },
		label:   func(o int) string { return title(yearMonthOf(o)) },
		chosen:  func(o int) bool { return !value.Get().IsZero() && o == value.Get().ordinal() },
		current: func(o int) bool { return o == now() },
		enabled: func(o int) bool {
			return (opts.Min.IsZero() || o >= opts.Min.ordinal()) && (opts.Max.IsZero() || o <= opts.Max.ordinal()) &&
				(opts.DisableMonth == nil || !opts.DisableMonth(yearMonthOf(o)))
		},
		muted: func(int, int) bool { return false },
	}, func(o int) { choose(yearMonthOf(o)) }, func() { choose(YearMonth{}) })
	return root
}
