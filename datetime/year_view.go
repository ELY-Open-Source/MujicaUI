package datetime

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// YearViewOptions configure a YearView.
type YearViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version   func() int
	WeekStart WeekStart
	// Today is marked; zero uses the system clock.
	Today core.Date
	Label string
	// OnDay gets the day the user activates.
	OnDay func(core.Date)
}

// YearView shows twelve months with busy-day dots; events follow.
func YearView[V ui.ListValue[CalendarEvent]](year *ui.Signal[int], events V, opts YearViewOptions) ui.Element {
	loc := eventLocation("YearView", opts.Location)
	if year == nil {
		panic("mujica: YearView requires non-nil value signal")
	}
	shown := ui.NewMemo(func() int {
		y := year.Get()
		if y < 1 {
			panic(fmt.Sprintf("mujica: YearView year %d is not valid", y))
		}
		return y
	})
	c, d, today := ui.Current(), core.Density(), core.DatetimeToday(opts.Today)
	counts := calendarSpanOf(calendarSourceOf("YearView", opts.Label, events, opts.Version), func() (from, to time.Time) {
		first := core.Date{Year: shown.Get(), Month: time.January, Day: 1}
		return eventDayStart(first, loc), eventDayStart(first.AddMonths(12), loc)
	}, func(hits []CalendarEvent) map[core.Date]int {
		m := map[core.Date]int{}
		for _, ev := range hits {
			for day := core.DateOf(ev.Start.In(loc)); eventDayStart(day, loc).Before(ev.End); day = day.AddDays(1) {
				m[day]++
			}
		}
		return m
	})
	title := func() string { return strconv.Itoa(shown.Get()) }
	root := ui.Column().Style(s.Gap(d.Unit() * 3)).Role(ui.RoleGroup).Label(calendarLabel(opts.Label, title))
	// cursor is the day the keys move from.
	var cursor core.Date
	cells := map[core.Date]ui.Element{}
	turn := func(to int) {
		year.Set(to)
		root.SetChanged()
	}
	return root.Children(func() {
		calendarViewHeader(title, core.Msg("calendar.prev_year"), core.Msg("calendar.next_year"), func(dir int) { turn(year.Peek() + dir) })
		grid := ui.Row().Style(s.Wrap(true), s.Align(s.Start), s.Gap(d.Unit()*4)).FocusGroup(ui.Horizontal | ui.Vertical)
		grid.OnKey(func(ev ui.KeyEvent) bool {
			if cursor.Year != year.Peek() {
				now := today()
				cursor = core.Date{Year: year.Peek(), Month: now.Month, Day: min(now.Day, 28)}
			}
			days := map[ui.Key]int{ui.KeyLeft: -1, ui.KeyRight: 1, ui.KeyUp: -7, ui.KeyDown: 7}[ev.Key]
			months := map[ui.Key]int{ui.KeyPageUp: -1, ui.KeyPageDown: 1}[ev.Key]
			if ev.Mods != 0 || days == 0 && months == 0 {
				return false
			}
			to := cursor.AddDays(days)
			if months != 0 {
				to = cursor.AddMonths(months)
			}
			if to.Year < 1 {
				return true
			}
			cursor = to
			if to.Year != year.Peek() {
				turn(to.Year)
			}
			// Another year's cells are there once this handler is done.
			c.Post(func() { cells[cursor].Focus(ui.FocusOptions{FocusVisible: true}) })
			return true
		})
		first := CalendarFirstWeekday(opts.WeekStart)
		grid.Children(func() {
			ui.DynamicOn(shown.Get, func(y int) {
				clear(cells)
				for m := time.January; m <= time.December; m++ {
					yearMonth(core.Date{Year: y, Month: m, Day: 1}, first, func(day core.Date) {
						cells[day] = yearDay(day, func() int { return counts.Get().lay[day] }, func() bool { return day == today() }, func() {
							cursor = day
							if opts.OnDay != nil {
								opts.OnDay(day)
							}
						})
					})
				}
			})
		})
	})
}

// yearMonth lays out the small month that begins on start; cell makes a day.
func yearMonth(start core.Date, first time.Weekday, cell func(day core.Date)) {
	k, lead := core.Tokens(), (int(start.Weekday())-int(first)+7)%7
	const size = float32(theme.MinHitSize)
	ui.Column().Style(s.Width(size*7), s.Gap(2)).Children(func() {
		ui.Text(core.DatetimeMonthName(start.Month)).Style(s.Font(theme.SerifFont), s.TextColor(k.Text), s.FontWeight(s.Bold))
		ui.Row().Children(func() {
			for i := range 7 {
				ui.Text(core.Msg("calendar.weekday_"+strconv.Itoa((int(first)+i)%7))).
					Style(s.Width(size), s.TextAlign(s.Center), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			}
		})
		last := start.AddMonths(1).AddDays(-1).Day
		for w := 0; w*7 < lead+last; w++ {
			ui.Row().Children(func() {
				for i := range 7 {
					if n := w*7 + i - lead + 1; n < 1 || n > last {
						ui.Box().Style(s.Size(s.Length(size), s.Length(size)))
					} else {
						cell(start.AddDays(n - 1))
					}
				}
			})
		}
	})
}

// yearDay is the button of one day with a dot for each few of its events.
func yearDay(day core.Date, busy func() int, today func() bool, onClick func()) ui.Element {
	k, name := core.Tokens(), core.DatetimeDayLabel(day)
	count, now := ui.NewMemo(busy), ui.NewMemo(today)
	b := ui.ButtonBase().OnClick(onClick).Label(func() string {
		if n := count.Get(); n > 0 {
			return name + ", " + core.CalendarCount("year_view.events", n)
		}
		return name
	})
	b.Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.Dynamic(func() s.Attr {
		if now.Get() {
			return s.Background(k.Selection)
		}
		return s.Hover(s.Background(k.SurfaceHover))
	}))
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		dots := yearDots(count.Peek())
		x0 := r.X + r.W/2 - float32(dots*5-2)/2
		for j := range dots {
			p.Fill(ui.Rect{X: x0 + float32(j)*5, Y: r.Y + r.H - 6, W: 3, H: 3}, k.AccentText, 1.5)
		}
	})
	ui.Effect(func() {
		count.Get()
		b.Repaint()
	})
	return b.Children(func() {
		ui.Text(strconv.Itoa(day.Day)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Text), s.FontFeatures("tnum"),
			s.When(now, s.FontWeight(s.Bold), s.TextColor(k.AccentText)))
	})
}

// yearDots maps an event count to one to three dots.
func yearDots(n int) int {
	switch {
	case n == 0:
		return 0
	case n <= 2:
		return 1
	case n <= 5:
		return 2
	}
	return 3
}
