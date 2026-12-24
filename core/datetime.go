package core

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Date is a calendar day without clock or location; zero means none.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateOf returns the day t falls on in t's own location, without converting it.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

// IsZero reports whether d is the empty date.
func (d Date) IsZero() bool { return d == Date{} }

// Valid reports whether d names a real day.
func (d Date) Valid() bool { return !d.IsZero() && DateOf(d.Civil()) == d }

// String formats d as 2006-01-02, or "" when empty.
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// Format formats d with a Go time layout.
func (d Date) Format(layout string) string { return d.Civil().Format(layout) }

// Compare returns -1, 0 or 1 as d is before, equal to or after o.
func (d Date) Compare(o Date) int { return d.Civil().Compare(o.Civil()) }

// AddDays returns d moved by n days.
func (d Date) AddDays(n int) Date { return DateOf(d.Civil().AddDate(0, 0, n)) }

// AddMonths returns d moved by n months, keeping the day within the month.
func (d Date) AddMonths(n int) Date {
	first := time.Date(d.Year, d.Month+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return Date{first.Year(), first.Month(), min(d.Day, last)}
}

// Weekday returns the day of the week of d.
func (d Date) Weekday() time.Weekday { return d.Civil().Weekday() }

// Civil is d at midnight on a fixed clock, only for arithmetic.
func (d Date) Civil() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

// Within reports whether d lies inside the optional bounds lo and hi.
func (d Date) Within(lo, hi Date) bool {
	return (lo.IsZero() || d.Compare(lo) >= 0) && (hi.IsZero() || d.Compare(hi) <= 0)
}

// DatetimeCheckDate panics when a non-empty date is not a real day.
func DatetimeCheckDate(name string, d Date) {
	if !d.IsZero() && !d.Valid() {
		panic(fmt.Sprintf("mujica: %s %v is not a calendar date", name, d))
	}
}

// DatetimeCheckBounds panics on invalid or inverted Min and Max.
func DatetimeCheckBounds(name string, lo, hi Date) {
	DatetimeCheckDate(name+" Min", lo)
	DatetimeCheckDate(name+" Max", hi)
	if !lo.IsZero() && !hi.IsZero() && lo.Compare(hi) > 0 {
		panic(fmt.Sprintf("mujica: %s Min %v is after Max %v", name, lo, hi))
	}
}

// DatetimeToday returns today, which follows the window's clock past midnight, or the caller's fixed day when set.
func DatetimeToday(fixed Date) func() Date {
	if !fixed.IsZero() {
		if !fixed.Valid() {
			panic(fmt.Sprintf("mujica: DatetimeToday invalid date %v (real day or zero)", fixed))
		}
		return func() Date { return fixed }
	}
	c := ui.Current()
	today := ui.NewSignal(DateOf(c.Now()))
	look := func() { today.Set(DateOf(c.Now())) }
	var stop func()
	var wait func()
	wait = func() {
		stop = c.After(datetimeWait(c.Now()), func() {
			look()
			wait()
		})
	}
	wait()
	// The timer stands still while the computer sleeps.
	ui.AfterFrame(look)
	ui.OnCleanup(func() { stop() })
	return today.Get
}

// datetimeWait is how long today may stand from now on: to midnight at the present UTC offset, which a zone change moves, so an hour at most, and a second at least, as a timer due at once can spin.
func datetimeWait(now time.Time) time.Duration {
	y, m, d := now.Date()
	_, offset := now.Zone()
	midnight := time.Date(y, m, d+1, 0, 0, 0, 0, time.FixedZone("", offset))
	return min(max(midnight.Sub(now), time.Second), time.Hour)
}

// DatetimeMonthName returns the localized name of m.
func DatetimeMonthName(m time.Month) string {
	return Msg(fmt.Sprintf("calendar.month_%d", int(m)))
}

// DatetimeMonthTitle returns the localized title of a month, as "October 2026".
func DatetimeMonthTitle(y int, m time.Month) string {
	return fmt.Sprintf(Msg("calendar.title"), DatetimeMonthName(m), y)
}

// DatetimeDayLabel returns the localized spoken name of d.
func DatetimeDayLabel(d Date) string {
	if !d.Valid() {
		panic(fmt.Sprintf("mujica: DatetimeDayLabel invalid date %v (must be a real day)", d))
	}
	wd := Msg(fmt.Sprintf("calendar.weekday_long_%d", int(d.Weekday())))
	return fmt.Sprintf(Msg("calendar.day_label"), wd, DatetimeMonthName(d.Month), d.Day, d.Year)
}

// DatetimeField styles row as a single-line field: solid fill and fine border; invalid and readOnly are followed, nil is false.
func DatetimeField(row ui.Element, invalid, readOnly func() bool) ui.Element {
	if !row.Valid() {
		panic("mujica: DatetimeField requires live row element")
	}
	k, d := Tokens(), Density()
	return row.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()), s.Align(s.Center),
		s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth),
		s.Dynamic(func() s.Attr {
			switch {
			case holds(invalid):
				return s.Of(s.Background(k.Surface), s.BorderColor(k.Danger))
			case holds(readOnly):
				return s.Of(s.Background(k.Background), s.BorderColor(k.Border))
			case row.FocusWithin(): // s.Hover would go over s.FocusWithin
				return s.Of(s.Background(k.Surface), s.BorderColor(k.Focus))
			}
			return s.Of(s.Background(k.Surface), s.BorderColor(k.ControlBorder), s.Hover(s.BorderColor(k.Text)))
		}))
}

// DatetimeTrigger is the popup button inside a field; Cmd+C copies its text, and a click runs onClick.
func DatetimeTrigger[T ui.StringValue](text T, placeholder, icon string, onClick func()) ui.Element {
	if missing(text) {
		panic(fmt.Sprintf("mujica: DatetimeTrigger %s requires non-nil text", placeholder))
	}
	mark, ok := icons.Get(icon)
	if !ok {
		panic(fmt.Sprintf("mujica: DatetimeTrigger %s unknown icon %q", placeholder, icon))
	}
	if onClick == nil {
		panic("mujica: DatetimeTrigger " + placeholder + " requires non-nil onClick")
	}
	c, d, read := ui.Current(), Density(), Str(text)
	return ui.ButtonBase().Style(s.Grow(1), s.Shrink(1), s.Justify(s.Start), s.Gap(d.Unit()*2), s.MinHeight(theme.MinHitSize), s.Radius(theme.ControlRadius)).
		Role(ui.RolePopUpButton).OnClick(onClick).
		OnShortcut(ui.Cmd, ui.KeyC, func() {
			if v := read(); v != "" {
				c.WriteClipboard(v)
			}
		}).
		Children(func() {
			ui.Icon(mark).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return read() == "" },
				func() { ui.Text(placeholder).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)) },
				func() { ui.Text(read).Style(s.TextColor(s.Palette.Text), s.SingleLine(true), s.FontFeatures("tnum")) })
		})
}

// DatetimePopup shows fn below anchor while open is true; a disabled or read-only anchor closes it. fn runs at each opening.
func DatetimePopup(anchor ui.Element, open *ui.Signal[bool], readOnly func() bool, fn func()) {
	if !anchor.Valid() {
		panic("mujica: DatetimePopup requires live anchor element")
	}
	if open == nil {
		panic("mujica: DatetimePopup requires non-nil open signal")
	}
	if fn == nil {
		panic("mujica: DatetimePopup requires non-nil fn")
	}
	d := Density()
	CloseBlocked(anchor, open, readOnly, func() {
		ui.PopoverBase(anchor, open, func(panel ui.Element) {
			panel.Style(OverlayStyle(), s.MaxWidth(d.ControlHeight()*7+d.Unit()*6+2*theme.BorderWidth), s.Padding(d.Unit()*3), s.Gap(d.Unit()*3))
			fn()
		}, ui.Placement{Offset: d.Unit()})
	})
}

// DatetimeSelectedMark strokes the 1 DIP inset frame that marks a chosen cell.
func DatetimeSelectedMark(p *ui.Painter, r ui.Rect, c s.Color) {
	const inset = 2
	p.Border(ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}, c, theme.BorderWidth, theme.ControlRadius/2)
}

// DatetimeError shows a field error in Danger beneath a control, and nothing while text is empty; give it to the control's ErrorMessage.
func DatetimeError[T ui.StringValue](text T) ui.Element {
	if missing(text) {
		panic("mujica: DatetimeError requires non-nil text")
	}
	read := Str(text)
	return ui.Text(text).Style(s.FontSize(FontSize(theme.CaptionSize)), s.TextColor(s.Palette.Danger)).Role(ui.RoleStatus).
		Hidden(func() bool { return read() == "" })
}

// DatetimeFooter lays out popup actions at the end of a row.
func DatetimeFooter(fn func()) {
	if fn == nil {
		panic("mujica: DatetimeFooter requires non-nil fn")
	}
	ui.Row().Style(s.Gap(Density().Unit()*2), s.Justify(s.End), s.Align(s.Center), s.Width(s.Fill)).Children(fn)
}
