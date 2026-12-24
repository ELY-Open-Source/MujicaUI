package core

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNilInputsPanic(t *testing.T) {
	open, none := ui.NewSignal(false), func() {}
	for want, view := range map[string]func(){
		"mujica: Use requires non-nil view":                           func() { Use(nil, nil) },
		"mujica: UseTrend requires non-nil trend":                     func() { UseTrend(nil, none) },
		"mujica: UseTrend requires non-nil view":                      func() { UseTrend(func() Trend { return GreenUp }, nil) },
		"mujica: OverlaySite requires non-nil open signal":            func() { OverlaySite(nil) },
		"mujica: Disabled requires live el element":                   func() { Disabled(ui.Element{}) },
		"mujica: CloseBlocked requires non-empty anchor element":      func() { CloseBlocked(ui.Element{}, open, nil, none) },
		"mujica: CloseBlocked requires non-nil open signal":           func() { CloseBlocked(ui.Box(), nil, nil, none) },
		"mujica: CloseBlocked requires non-nil layer":                 func() { CloseBlocked(ui.Box(), open, nil, nil) },
		"mujica: DatetimePopup requires non-nil open signal":          func() { DatetimePopup(ui.Box(), nil, nil, none) },
		"mujica: DatetimePopup requires non-nil fn":                   func() { DatetimePopup(ui.Box(), open, nil, nil) },
		"mujica: DatetimeTrigger Pick a day requires non-nil onClick": func() { DatetimeTrigger("", "Pick a day", "calendar", nil) },
	} {
		panics(t, want, func() { ui.NewTester(view, 100, 100) })
	}
}

// TestInvalidValuesPanic holds the messages of values outside their domain.
func TestInvalidValuesPanic(t *testing.T) {
	bad, may := Date{2026, time.February, 30}, func(d int) Date { return Date{2026, time.May, d} }
	for _, c := range []struct {
		want string
		view func()
	}{
		{"mujica: DatePicker Due 2026-02-30 is not a calendar date", func() { DatetimeCheckDate("DatePicker Due", bad) }},
		{"mujica: DatePicker Due Min 2026-02-30 is not a calendar date", func() { DatetimeCheckBounds("DatePicker Due", bad, may(1)) }},
		{"mujica: DatePicker Due Max 2026-02-30 is not a calendar date", func() { DatetimeCheckBounds("DatePicker Due", Date{}, bad) }},
		{"mujica: DatePicker Due Min 2026-05-02 is after Max 2026-05-01", func() { DatetimeCheckBounds("DatePicker Due", may(2), may(1)) }},
		{"mujica: unknown message calendar.month_13", func() { DatetimeMonthName(13) }},
		{"mujica: unknown message calendar.month_0", func() { DatetimeMonthTitle(2026, 0) }},
		{"mujica: unknown message seal", func() { Msg("seal") }},
		{"mujica: unknown message seal_one", func() { CalendarCount("seal", 1) }},
		{"mujica: unknown message seal", func() { MessagingDate(may(1).Civil(), "seal") }},
		{"mujica: unknown Severity 9", func() { _ = Severity(9).String() }},
		{"mujica: unknown Severity -1", func() { SeverityLook(Tokens(), -1) }},
		{"mujica: PriceText Gold with negative Decimals", func() { PriceDecimals("PriceText Gold", -1) }},
	} {
		panics(t, c.want, func() { ui.NewTester(func() { Use(nil, c.view) }, 100, 100) })
	}
	DatetimeCheckBounds("DatePicker Due", may(1), may(1))
	DatetimeCheckBounds("DatePicker Due", Date{}, Date{})
	if a, b := PriceDecimals("PriceText Gold", 0), PriceDecimals("PriceText Gold", 3); a != 2 || b != 3 {
		t.Errorf("decimals %d and %d, want 2 and 3", a, b)
	}
}
