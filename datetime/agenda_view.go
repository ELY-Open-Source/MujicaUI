package datetime

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AgendaViewOptions configure an AgendaView.
type AgendaViewOptions struct {
	// Location is the zone days are cut in; required.
	Location *time.Location
	// Version follows and must change when events change in place.
	Version func() int
	// From follows and is the first day listed; nil or zero means today.
	From func() core.Date
	// Days follows and is how many days are listed; nil or zero means 30.
	Days func() int
	// Today is marked; zero uses the system clock.
	Today  core.Date
	Hour12 bool
	Label  string
	// OnOpen gets the ID of the event the user activates.
	OnOpen func(id string)
}

// agendaRow is an event on a day, or the day's heading without an ID.
type agendaRow struct {
	day core.Date
	id  string
}

// agendaSpan is the days listed.
type agendaSpan struct {
	from core.Date
	days int
}

// AgendaView lists events by day, building only visible rows; events follow.
func AgendaView[V ui.ListValue[CalendarEvent]](events V, opts AgendaViewOptions) ui.Element {
	loc := eventLocation("AgendaView", opts.Location)
	k, d, today := core.Tokens(), core.Density(), core.DatetimeToday(opts.Today)
	shown := ui.NewMemo(func() agendaSpan {
		var span agendaSpan
		if opts.Days != nil {
			span.days = opts.Days()
		}
		if span.days < 0 {
			panic("mujica: AgendaView Days is negative")
		}
		if span.days == 0 {
			span.days = 30
		}
		if opts.From != nil {
			span.from = opts.From()
		}
		if span.from.IsZero() {
			span.from = today()
		}
		core.DatetimeCheckDate("AgendaView From", span.from)
		return span
	})
	span := calendarSpanOf(calendarSourceOf("AgendaView", opts.Label, events, opts.Version), func() (from, to time.Time) {
		v := shown.Get()
		return eventDayStart(v.from, loc), eventDayStart(v.from.AddDays(v.days), loc)
	}, func(hits []CalendarEvent) []agendaRow {
		return agendaRows(hits, shown.Get().from, shown.Get().days, loc)
	})
	label := opts.Label
	if label == "" {
		label = core.Msg("agenda_view.label")
	}
	empty := core.Msg("agenda_view.empty")
	return ui.Column().Style(s.Grow(1), s.MinHeight(0)).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Show(func() bool { return len(span.Get().lay) == 0 }, func() {
			ui.Text(func() string { return fmt.Sprintf(empty, shown.Get().days) }).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*3))
		})
		ui.List(func() []agendaRow { return span.Get().lay }, func(r agendaRow) agendaRow { return r }, func(row agendaRow, _ ui.ListRow) {
			if row.id == "" {
				agendaHead(row.day, today)
				return
			}
			agendaItem(func() CalendarEvent { return span.Get().byID[row.id] }, loc, opts.Hour12, func() {
				if opts.OnOpen != nil {
					opts.OnOpen(row.id)
				}
			})
		}).Header(func(r agendaRow) bool { return r.id == "" }).RowLabel(func(r agendaRow) string {
			if r.id == "" {
				return core.DatetimeDayLabel(r.day)
			}
			return span.Get().byID[r.id].Title
		}).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*4)).FocusGroup(ui.Vertical)
	})
}

// agendaRows flattens the span into headed days.
func agendaRows(hits []CalendarEvent, from core.Date, days int, loc *time.Location) []agendaRow {
	buckets := make([][]string, days)
	for _, ev := range hits {
		first := max(0, monthDays(ev.Start.In(loc), from)*-1)
		last := min(days-1, -monthDays(ev.End.Add(-time.Nanosecond).In(loc), from))
		for i := first; i <= last; i++ {
			buckets[i] = append(buckets[i], ev.ID)
		}
	}
	var out []agendaRow
	for i, b := range buckets {
		if len(b) > 0 {
			out = append(out, agendaRow{day: from.AddDays(i)})
			for _, id := range b {
				out = append(out, agendaRow{from.AddDays(i), id})
			}
		}
	}
	return out
}

// agendaHead is the heading of a day.
func agendaHead(day core.Date, today func() core.Date) {
	k, d := core.Tokens(), core.Density()
	now := ui.NewMemo(func() bool { return day == today() })
	h := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Gap(d.Unit()*2), s.Padding(0, d.Unit()*3), s.Background(k.Background)).Role(ui.RoleColumnHeader)
	h.DrawOver(func(p *ui.Painter, r ui.Rect) { internal.Rule(p, r.X, r.X+r.W, r.Y+r.H-1, k.Ornament) })
	h.Children(func() {
		ui.Text(core.DatetimeDayLabel(day)).Style(s.Font(theme.SerifFont), s.TextColor(k.Text), s.When(now, s.FontWeight(s.Bold), s.TextColor(k.AccentText)))
		ui.Show(now, func() {
			ui.Text(core.Msg("agenda_view.today")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.AccentText))
		})
	})
}

// agendaItem is one event row; a click runs onClick.
func agendaItem(ev func() CalendarEvent, loc *time.Location, hour12 bool, onClick func()) {
	k, d, caption := core.Tokens(), core.Density(), s.FontSize(core.FontSize(theme.CaptionSize))
	when := func() string { return eventTimeText(ev(), loc, hour12) }
	tone := ui.NewMemo(func() EventColor {
		e := ev()
		EventTone(k, e.Color)
		return e.Color
	})
	ui.ButtonBase().Label(func() string { return ev().Title + ", " + when() }).OnClick(onClick).
		Style(s.MinHeight(d.ControlHeight()), s.Justify(s.Start), s.Gap(d.Unit()*3), s.Padding(0, d.Unit()*3), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).
		Children(func() {
			ui.Text(when).Style(s.Width(d.ControlHeight()*3.5), s.NoShrink(true), caption, s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
			dot := ui.Box().Style(s.Size(8, 8), s.NoShrink(true))
			dot.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), EventTone(k, tone.Peek()))
			})
			ui.Effect(func() {
				tone.Get()
				dot.Repaint()
			})
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
				ui.Text(func() string { return ev().Title }).Style(s.TextColor(k.Text), s.SingleLine(true), s.Ellipsis("…"))
				ui.Show(func() bool { return ev().Location != "" }, func() {
					ui.Text(func() string { return ev().Location }).Style(caption, s.TextColor(k.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
				})
			})
		})
}
