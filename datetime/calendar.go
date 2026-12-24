package datetime

import (
	"fmt"
	"log/slog"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// WeekStart is a month's first column; zero follows the locale.
type WeekStart int

const (
	WeekStartLocale WeekStart = iota
	WeekStartSunday
	WeekStartMonday
	WeekStartSaturday
)

// CalendarOptions configure a Calendar.
type CalendarOptions struct {
	// Min and Max follow and bound choosable days; nil or zero is open.
	Min, Max func() core.Date
	// DisableDate follows and marks single days that cannot be chosen.
	DisableDate func(core.Date) bool
	WeekStart   WeekStart
	// Today is marked; zero uses the system clock.
	Today core.Date
	// Label names the calendar for assistive technology.
	Label string
}

// Calendar shows one month and chooses a day into value.
func Calendar(value *ui.Signal[core.Date], opts CalendarOptions) ui.Element {
	if value == nil {
		panic("mujica: Calendar requires non-nil value signal")
	}
	today := core.DatetimeToday(opts.Today)
	chosen := ui.NewMemo(func() core.Date {
		v := value.Get()
		core.DatetimeCheckDate("Calendar value", v)
		return v
	})
	bounds := ui.NewMemo(func() (b [2]core.Date) {
		for i, read := range []func() core.Date{opts.Min, opts.Max} {
			if read != nil {
				b[i] = read()
			}
		}
		core.DatetimeCheckBounds("Calendar", b[0], b[1])
		return b
	})
	home := func(v core.Date) core.Date {
		if v.IsZero() {
			return ui.Untrack(today)
		}
		return v
	}
	cursor := ui.NewSignal(home(chosen.Peek()))
	ui.Watch(chosen.Get, func(v, _ core.Date) { cursor.Set(home(v)) })
	box := ui.Column()
	return box.Children(func() {
		calendarMonth(cursor, calendarConfig{
			chosen:    func(d core.Date) bool { return d == chosen.Get() },
			enabled:   func(d core.Date) bool { return calendarEnabled(bounds.Get()[0], bounds.Get()[1], opts.DisableDate)(d) },
			today:     today,
			weekStart: opts.WeekStart,
			label:     opts.Label,
			onPick: func(d core.Date) {
				if from := value.Peek(); d != from {
					slog.Debug("mujica: calendar change", "from", from, "to", d)
					value.Set(d)
					box.SetChanged()
				}
			},
		})
	})
}

// calendarConfig is how calendarMonth marks and limits its days; bindings run its funcs, which follow what they read.
type calendarConfig struct {
	chosen func(core.Date) bool
	// inRange marks the days of a band; nil is none.
	inRange   func(core.Date) bool
	enabled   func(core.Date) bool
	today     func() core.Date
	weekStart WeekStart
	// autoFocus gives the cursor's day the focus as the month is made.
	autoFocus bool
	label     string
	// onPick runs on a click on an enabled day, before the cursor goes there.
	onPick func(core.Date)
	// onHover gets the day under the pointer, or zero as it leaves; nil hears nothing.
	onHover func(core.Date)
}

// calendarEnabled combines bounds and a day filter.
func calendarEnabled(lo, hi core.Date, disable func(core.Date) bool) func(core.Date) bool {
	return func(d core.Date) bool { return d.Within(lo, hi) && (disable == nil || !disable(d)) }
}

// CalendarFirstWeekday resolves the first column for the window's locale.
func CalendarFirstWeekday(w WeekStart) time.Weekday {
	switch w {
	case WeekStartSunday:
		return time.Sunday
	case WeekStartMonday:
		return time.Monday
	case WeekStartSaturday:
		return time.Saturday
	case WeekStartLocale:
		if core.CurrentLocale() == core.ZhCN {
			return time.Monday
		}
		return time.Sunday
	}
	panic(fmt.Sprintf("mujica: unknown WeekStart %d", w))
}

// calendarSeek returns the first enabled day from d stepping by dir, or d.
func calendarSeek(d core.Date, dir int, enabled func(core.Date) bool) core.Date {
	for i, x := 0, d; i < 31; i, x = i+1, x.AddDays(dir) {
		if enabled(x) {
			return x
		}
	}
	return d
}

// calendarStart is the first day shown for d's month in weeks that begin on first.
func calendarStart(d core.Date, first time.Weekday) core.Date {
	start := core.Date{Year: d.Year, Month: d.Month, Day: 1}
	return start.AddDays(-((int(start.Weekday()) - int(first) + 7) % 7))
}

// calendarMonth draws cursor's month; its 42 cells stay as the month changes.
func calendarMonth(cursor *ui.Signal[core.Date], cfg calendarConfig) ui.Element {
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	title := ui.NewMemo(func() string {
		cur := cursor.Get()
		return core.DatetimeMonthTitle(cur.Year, cur.Month)
	})
	label := cfg.label
	if label == "" {
		label = core.Msg("calendar.label")
	}
	cell := d.ControlHeight()
	first := CalendarFirstWeekday(cfg.weekStart)
	start := ui.NewMemo(func() core.Date { return calendarStart(cursor.Get(), first) })
	move := func(to core.Date, dir int) { cursor.Set(calendarSeek(to, dir, cfg.enabled)) }
	step := func(months, dir int) func() {
		return func() { move(cursor.Peek().AddMonths(months), dir) }
	}
	return ui.Column().Style(s.Gap(d.Unit()*2), s.NoShrink(true), s.Width(cell*7)).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(d.Unit())).Children(func() {
			core.IconAction(icons.Must("chevrons-left"), core.Msg("calendar.prev_year"), step(-12, -1))
			core.IconAction(icons.Must("chevron-left"), core.Msg("calendar.prev_month"), step(-1, -1))
			calendarTitle(title.Get)
			core.IconAction(icons.Must("chevron-right"), core.Msg("calendar.next_month"), step(1, 1))
			core.IconAction(icons.Must("chevrons-right"), core.Msg("calendar.next_year"), step(12, 1))
		})
		ui.Row().Style(s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border), s.Padding(d.Unit(), 0)).Children(func() {
			for i := range 7 {
				wd := strconv.Itoa((int(first) + i) % 7)
				ui.Text(core.Msg("calendar.weekday_"+wd)).Role(ui.RoleColumnHeader).Label(core.Msg("calendar.weekday_long_"+wd)).
					Style(s.Width(cell), s.TextAlign(s.Center), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
		over := ui.NewSignal(-1)
		if cfg.onHover != nil {
			ui.Watch(func() core.Date {
				if i := over.Get(); i >= 0 {
					return start.Get().AddDays(i)
				}
				return core.Date{}
			}, func(d, _ core.Date) { cfg.onHover(d) })
		}
		var cells [42]ui.Element
		at := func() ui.Element {
			cur := cursor.Peek()
			return cells[int(cur.Civil().Sub(start.Peek().Civil()).Hours()/24)]
		}
		days := ui.Column().Role(ui.RoleTable).Label(title).FocusGroup(ui.Horizontal | ui.Vertical)
		days.OnKey(func(ev ui.KeyEvent) bool {
			to, dir, ok := calendarKey(cursor.Peek(), ev)
			if ok {
				move(to, dir)
				// The cells show the new month once this handler is done.
				c.Post(func() { at().Focus(ui.FocusOptions{FocusVisible: true}) })
			}
			return ok
		})
		days.Children(func() {
			for w := range 6 {
				ui.Row().Role(ui.RoleRow).Children(func() {
					for i := w * 7; i < w*7+7; i++ {
						look := ui.NewMemo(func() calendarLook {
							day := start.Get().AddDays(i)
							return calendarLook{day: day, chosen: cfg.chosen(day), enabled: cfg.enabled(day), today: day == cfg.today(),
								band: cfg.inRange != nil && cfg.inRange(day), muted: day.Month != cursor.Get().Month}
						})
						cells[i] = calendarDay(look, cell, func() {
							day := look.Peek().day
							cfg.onPick(day)
							move(day, 1)
						})
						if cfg.onHover != nil {
							cells[i].OnHover(func(in bool) {
								if in {
									over.Set(i)
								} else if over.Peek() == i {
									over.Set(-1)
								}
							})
						}
					}
				})
			}
		})
		if cfg.autoFocus && ui.Untrack(func() bool { return cfg.enabled(cursor.Get()) }) {
			at().AutoFocus()
		}
	})
}

// calendarTitle is the serif title between the buttons of a month or year page.
func calendarTitle(text func() string) {
	ui.Text(text).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.BodySize+2)), s.FontWeight(s.Bold),
		s.TextColor(core.Tokens().Text), s.Grow(1), s.TextAlign(s.Center), s.SingleLine(true))
}

// calendarKey is where a key moves the cursor from cur, and the way to look for an enabled day there.
func calendarKey(cur core.Date, ev ui.KeyEvent) (to core.Date, dir int, ok bool) {
	first := core.Date{Year: cur.Year, Month: cur.Month, Day: 1}
	switch {
	case ev.Mods == ui.Shift && ev.Key == ui.KeyPageUp:
		return cur.AddMonths(-12), -1, true
	case ev.Mods == ui.Shift && ev.Key == ui.KeyPageDown:
		return cur.AddMonths(12), 1, true
	case ev.Mods != 0:
		return cur, 0, false
	}
	switch ev.Key {
	case ui.KeyLeft:
		return cur.AddDays(-1), -1, true
	case ui.KeyRight:
		return cur.AddDays(1), 1, true
	case ui.KeyUp:
		return cur.AddDays(-7), -1, true
	case ui.KeyDown:
		return cur.AddDays(7), 1, true
	case ui.KeyPageUp:
		return cur.AddMonths(-1), -1, true
	case ui.KeyPageDown:
		return cur.AddMonths(1), 1, true
	case ui.KeyHome:
		return first, 1, true
	case ui.KeyEnd:
		return first.AddMonths(1).AddDays(-1), -1, true
	}
	return cur, 0, false
}

// calendarLook is what a day cell shows.
type calendarLook struct {
	day                                 core.Date
	chosen, band, enabled, today, muted bool
}

// calendarDay is one day cell; a click runs onPick.
func calendarDay(look *ui.Memo[calendarLook], size float32, onPick func()) ui.Element {
	return calendarCell(calendarCellConfig{
		w: size, h: size - 4, mark: 5,
		label: func() string { return core.DatetimeDayLabel(look.Get().day) },
		text:  func() string { return strconv.Itoa(look.Get().day.Day) },
		look: func() calendarCellLook {
			l := look.Get()
			return calendarCellLook{chosen: l.chosen, band: l.band, enabled: l.enabled, current: l.today, muted: l.muted}
		},
		onPick: onPick,
	})
}

// calendarCellConfig describes a day, month or year cell.
type calendarCellConfig struct {
	w, h float32
	// mark is how far above the bottom edge the diamond of the current cell sits.
	mark        float32
	label, text func() string
	look        func() calendarCellLook
	onPick      func()
}

// calendarCellLook is the state of a cell.
type calendarCellLook struct{ chosen, band, enabled, current, muted bool }

// calendarCell is a radio button of a page of days, months or years.
func calendarCell(cfg calendarCellConfig) ui.Element {
	k, look := core.Tokens(), ui.NewMemo(cfg.look)
	ink := func(l calendarCellLook) s.Color {
		switch {
		case l.chosen:
			return k.OnAccent
		case l.muted:
			return k.TextMuted
		}
		return k.Text
	}
	cell := ui.ButtonBase().Role(ui.RoleRadio).Checked(func() bool { return look.Get().chosen }).Label(cfg.label).
		Disabled(func() bool { return !look.Get().enabled }).FocusRing(false).OnClick(cfg.onPick)
	cell.Style(s.Size(s.Length(cfg.w), s.Length(cfg.h)), s.Dynamic(func() s.Attr {
		switch l := look.Get(); {
		case l.chosen:
			return s.Of(s.Radius(theme.ControlRadius), s.Background(k.Accent), s.Hover(s.Background(k.AccentHover)))
		case l.band:
			return s.Of(s.Radius(0), s.Background(k.Selection))
		}
		return s.Of(s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)))
	}))
	cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		l := look.Peek()
		if l.chosen {
			core.DatetimeSelectedMark(p, r, k.OnAccent)
		}
		if l.current {
			p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H-cfg.mark, 5), ink(l))
		}
		if cell.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		look.Get()
		cell.Repaint()
	})
	return cell.Children(func() {
		ui.Text(cfg.text).Style(s.FontFeatures("tnum"), s.SingleLine(true), s.Dynamic(func() s.Attr {
			l := look.Get()
			attrs := []s.Attr{s.TextColor(ink(l)), s.Strikethrough(!l.enabled)}
			if l.current {
				attrs = append(attrs, s.FontWeight(s.Bold))
			}
			return s.Of(attrs...)
		}))
	})
}
