package datetime

import (
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EventPopoverOptions configure an EventPopover.
type EventPopoverOptions struct {
	// Location is the zone times show in; required.
	Location *time.Location
	Hour12   bool
	// ReadOnly follows and hides the edit and delete actions; nil is false.
	ReadOnly func() bool
	// Disabled follows and keeps the popover closed; nil is false.
	Disabled func() bool
	// OnEdit runs on a click on Edit, which closes the popover.
	OnEdit func()
	// OnDelete runs on a click on Delete, which closes the popover.
	OnDelete func()
}

// EventPopover summarizes ev, which follows, beside anchor while open.
func EventPopover(anchor ui.Element, open *ui.Signal[bool], ev func() CalendarEvent, opts EventPopoverOptions) {
	loc := eventLocation("EventPopover", opts.Location)
	if ev == nil {
		panic("mujica: EventPopover requires non-nil ev")
	}
	d := core.Density()
	act := func(name string, then func()) func() {
		return func() {
			slog.Debug("mujica: event_popover "+name, "id", ev().ID)
			open.Set(false)
			if then != nil {
				then()
			}
		}
	}
	core.CloseBlocked(anchor, open, opts.Disabled, func() {
		ui.PopoverBase(anchor, open, func(panel ui.Element) {
			size := ui.Current().Size()
			panel.Role(ui.RoleDialog).Label(func() string { return ev().Title }).
				Style(core.OverlayStyle(), s.Padding(d.Unit()*4), s.Gap(d.Unit()*2), s.Dynamic(func() s.Attr {
					return s.Of(s.Width(min(d.ControlHeight()*9, size.Get().Width-16)), s.MaxHeight(size.Get().Height-16))
				}))
			eventPopoverBody(ev, loc, opts.Hour12, func() { open.Set(false) })
			ui.Show(func() bool { return opts.ReadOnly == nil || !opts.ReadOnly() }, func() {
				core.DatetimeFooter(func() {
					input.Button(core.Msg("event_popover.delete"), act("delete", opts.OnDelete), input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
					input.Button(core.Msg("event_popover.edit"), act("edit", opts.OnEdit), input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
			})
		}, ui.Placement{Offset: d.Unit()})
	})
}

// eventPopoverBody is the title row and the summary.
func eventPopoverBody(ev func() CalendarEvent, loc *time.Location, hour12 bool, onClose func()) {
	k, d := core.Tokens(), core.Density()
	tone := ui.NewMemo(func() EventColor {
		e := ev()
		EventTone(k, e.Color)
		return e.Color
	})
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		dot := ui.Box().Style(s.Size(10, 10), s.NoShrink(true))
		dot.Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), EventTone(k, tone.Peek()))
		})
		ui.Effect(func() {
			tone.Get()
			dot.Repaint()
		})
		ui.Text(func() string { return ev().Title }).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.Grow(1), s.Shrink(1))
		core.IconAction(icons.Must("x"), core.Msg("event_popover.close"), onClose)
	})
	ui.ScrollView().Style(s.Shrink(1)).Children(func() {
		ui.Column().Style(s.Gap(d.Unit() * 2)).Children(func() {
			ui.For(func() []eventLine { return eventPopoverLines(ev(), loc, hour12) }, func(l eventLine) string { return l.icon }, func(l eventLine) {
				ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Start)).Children(func() {
					ui.Icon(icons.Must(l.icon)).Style(s.Size(16, 16), s.TextColor(k.TextMuted), s.AlignSelf(s.Start))
					ui.Text(l.text).Style(s.TextColor(k.Text), s.Grow(1), s.Shrink(1))
				})
			})
		})
	})
}

// eventLine is one line of the summary; every icon stands once.
type eventLine struct{ icon, text string }

// eventPopoverLines lists icon and text pairs for the summary.
func eventPopoverLines(ev CalendarEvent, loc *time.Location, hour12 bool) []eventLine {
	lines := []eventLine{{"clock", core.DatetimeDayLabel(core.DateOf(ev.Start.In(loc))) + " · " + eventTimeText(ev, loc, hour12)}}
	if ev.Location != "" {
		lines = append(lines, eventLine{"house", ev.Location})
	}
	if ev.Repeat.Unit != RepeatNone {
		lines = append(lines, eventLine{"refresh-cw", RecurrenceSummary(ev.Repeat)})
	}
	if len(ev.Attendees) > 0 {
		var names []string
		for _, a := range ev.Attendees {
			names = append(names, a.Name)
		}
		lines = append(lines, eventLine{"user", core.CalendarCount("event_popover.guests", len(names)) + ": " + strings.Join(names, ", ")})
	}
	if len(ev.Reminders) > 0 {
		var rs []string
		for _, d := range ev.Reminders {
			rs = append(rs, ReminderText(d))
		}
		lines = append(lines, eventLine{"bell", strings.Join(rs, core.Msg("recurrence_editor.list_sep"))})
	}
	return lines
}
