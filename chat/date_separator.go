package chat

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DateSeparatorOptions configure a DateSeparator.
type DateSeparatorOptions struct {
	// Today decides "Today" and "Yesterday"; zero uses the window clock.
	Today core.Date
}

// DateSeparator marks where a day's messages begin, localized.
func DateSeparator(day core.Date, opts DateSeparatorOptions) ui.Element {
	if !day.Valid() {
		panic("mujica: DateSeparator needs a valid date")
	}
	today := core.DatetimeToday(opts.Today)
	k := core.Tokens()
	u := core.Density().Unit()
	label := func() string { return dateSeparatorLabel(day, today()) }
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(u*3), s.Align(s.Center), s.Padding(u*2, 0)).Role(ui.RoleText).Label(label)
	line := func() {
		ui.Box().Style(s.Grow(1), s.Height(theme.BorderWidth), s.Background(k.Border))
	}
	return row.Children(func() {
		line()
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Box().Style(s.Size(6, 6)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+3, r.Y+3, 6), k.Ornament)
			})
			ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
		line()
	})
}

// dateSeparatorLabel names day relative to today, in the window's language.
func dateSeparatorLabel(day, today core.Date) string {
	switch day {
	case today:
		return core.Msg("date_separator.today")
	case today.AddDays(-1):
		return core.Msg("date_separator.yesterday")
	}
	return fmt.Sprintf(core.Msg("calendar.day_label"), core.Msg(fmt.Sprintf("calendar.weekday_long_%d", day.Weekday())),
		core.Msg(fmt.Sprintf("calendar.month_%d", day.Month)), day.Day, day.Year)
}

// DateSeparatorWhen is a short stamp: time, day or date.
func DateSeparatorWhen(t time.Time, today core.Date) string {
	day := core.DateOf(t)
	if day == today {
		return t.Format("15:04")
	}
	if day == today.AddDays(-1) {
		return core.Msg("date_separator.yesterday")
	}
	return fmt.Sprintf(core.Msg("date_separator.short"), core.Msg(fmt.Sprintf("calendar.month_%d", day.Month)), day.Day)
}
