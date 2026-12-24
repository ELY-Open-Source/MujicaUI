package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EventChipOptions configure an EventChip.
type EventChipOptions struct {
	// Location is the zone the time shows in; required.
	Location *time.Location
	Hour12   bool
	// Inline puts the start time and title on one line.
	Inline bool
	// Selected follows; nil is false.
	Selected func() bool
}

// EventChip is a truncating event block; ev follows, and a click runs onClick.
func EventChip(ev func() CalendarEvent, onClick func(), opts EventChipOptions) ui.Element {
	loc := eventLocation("EventChip", opts.Location)
	if ev == nil {
		panic("mujica: EventChip requires non-nil ev")
	}
	if onClick == nil {
		panic("mujica: EventChip requires non-nil onClick")
	}
	return eventChip(ev, onClick, loc, func() bool { return opts.Inline }, opts)
}

// eventChip is EventChip whose inline form follows, as an event in a time grid gets shorter.
func eventChip(ev func() CalendarEvent, onClick func(), loc *time.Location, inline func() bool, opts EventChipOptions) ui.Element {
	k, d := core.Tokens(), core.Density()
	selected := func() bool { return opts.Selected != nil && opts.Selected() }
	tone := ui.NewMemo(func() EventColor {
		e := ev()
		EventTone(k, e.Color)
		return e.Color
	})
	when := func() string { return eventTimeText(ev(), loc, opts.Hour12) }
	untitled := core.Msg("event_chip.untitled")
	title := func() string {
		if text := ev().Title; text != "" {
			return text
		}
		return untitled
	}
	b := ui.ButtonBase().Label(func() string { return title() + ", " + when() }).OnClick(onClick)
	b.Style(s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize), s.Justify(s.Start), s.Align(s.Start), s.Radius(theme.ControlRadius),
		s.Padding(d.Unit(), d.Unit()*2), s.Gap(d.Unit()), s.Overflow(s.Clip), core.ColorFade,
		s.Dynamic(func() s.Attr {
			if inline() {
				return s.Direction(s.Horizontal)
			}
			return s.Direction(s.Vertical)
		}),
		s.Dynamic(func() s.Attr {
			if selected() {
				return s.Background(k.Selection)
			}
			now := core.Resolved()
			fill := func(a float32) s.Attr { return s.Background(EventTone(now, tone.Get()).Alpha(a).Over(now.Surface)) }
			return s.Of(fill(0.14), s.Hover(fill(0.2)), s.Pressed(fill(0.24)))
		}))
	mark := ui.NewMemo(selected)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, EventTone(k, tone.Peek()), 0)
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if mark.Peek() {
			core.DatetimeSelectedMark(p, r, EventTone(k, tone.Peek()))
		}
	})
	ui.Effect(func() {
		tone.Get()
		mark.Get()
		b.Repaint()
	})
	return b.Children(func() {
		small := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		ui.Show(inline, func() {
			ui.Text(func() string { return eventStartText(ev(), loc, opts.Hour12) }).Style(small, s.TextColor(k.TextMuted), s.NoShrink(true), s.FontFeatures("tnum"))
		})
		ui.Text(title).Style(small, s.FontWeight(s.Bold), s.TextColor(k.Text), s.Ellipsis("…"), s.Shrink(1))
		ui.Show(func() bool { return !inline() }, func() {
			ui.Text(when).Style(small, s.TextColor(k.TextMuted), s.Ellipsis("…"), s.FontFeatures("tnum"))
		})
	})
}

// eventStartText is the start time alone, or "All day".
func eventStartText(ev CalendarEvent, loc *time.Location, hour12 bool) string {
	if ev.AllDay {
		return core.Msg("event_chip.all_day")
	}
	from := ev.Start.In(loc)
	return timeText(TimeOfDay{from.Hour(), from.Minute(), 0}, timeConfig{hour12: hour12})
}
