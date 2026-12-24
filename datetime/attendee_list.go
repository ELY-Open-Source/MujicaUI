package datetime

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AttendeeStatus is an attendee's reply.
type AttendeeStatus int

const (
	AttendeePending AttendeeStatus = iota
	AttendeeAccepted
	AttendeeTentative
	AttendeeDeclined
)

// Attendee is one person invited to an event.
type Attendee struct {
	// ID is the attendee's own among those of an event, and lasts.
	ID        string
	Name      string
	Email     string
	Status    AttendeeStatus
	Organizer bool
	Optional  bool
}

// AttendeeListOptions configure an AttendeeList.
type AttendeeListOptions struct {
	// Removable shows a remove button on everyone but the organizer.
	Removable bool
	// OnRemove gets the ID of the attendee whose remove button the user clicks; the caller removes it.
	OnRemove func(id string)
	Label    string
}

// AttendeeList shows invitees, their replies and a summary; attendees follows.
func AttendeeList[V ui.ListValue[Attendee]](attendees V, opts AttendeeListOptions) ui.Element {
	k, d := core.Tokens(), core.Density()
	read := core.List[Attendee](attendees)
	if read == nil {
		panic("mujica: AttendeeList requires non-nil attendees")
	}
	title := "mujica: AttendeeList"
	if opts.Label != "" {
		title = fmt.Sprintf("mujica: AttendeeList %q", opts.Label)
	}
	list := ui.NewMemoFunc(func() []Attendee {
		all := read()
		for _, a := range all {
			if a.Status < AttendeePending || a.Status > AttendeeDeclined {
				panic(fmt.Sprintf("mujica: AttendeeList status %d out of range", a.Status))
			}
		}
		core.Unique(all, func(a Attendee) string { return a.ID }, title)
		return all
	}, nil)
	label := opts.Label
	if label == "" {
		label = core.Msg("attendee_list.label")
	}
	summary, caption := core.Msg("attendee_list.summary"), s.FontSize(core.FontSize(theme.CaptionSize))
	return ui.Column().Style(s.Gap(d.Unit())).Role(ui.RoleList).Label(label).Children(func() {
		ui.Text(func() string {
			var counts [4]int
			for _, a := range list.Get() {
				counts[a.Status]++
			}
			return fmt.Sprintf(summary, counts[AttendeeAccepted], counts[AttendeeTentative], counts[AttendeeDeclined], counts[AttendeePending])
		}).Role(ui.RoleStatus).Style(caption, s.TextColor(k.TextMuted))
		ui.Show(func() bool { return len(list.Get()) == 0 }, func() {
			ui.Text(core.Msg("attendee_list.empty")).Style(s.TextColor(k.TextMuted))
		})
		ui.For(list, func(a Attendee) string { return a.ID }, func(a Attendee) { attendeeRow(a, opts) })
	})
}

// attendeeRow is one invitee.
func attendeeRow(a Attendee, opts AttendeeListOptions) {
	k, d, caption := core.Tokens(), core.Density(), s.FontSize(core.FontSize(theme.CaptionSize))
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*2), s.Align(s.Center)).Role(ui.RoleListItem).Children(func() {
		display.Avatar(a.Name, display.AvatarOptions{Size: 28})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
			name := a.Name
			if a.Organizer {
				name += " · " + core.Msg("attendee_list.organizer")
			}
			if a.Optional {
				name += " · " + core.Msg("attendee_list.optional")
			}
			ui.Text(name).Style(s.TextColor(k.Text), s.SingleLine(true), s.Ellipsis("…"))
			if a.Email != "" {
				ui.Text(a.Email).Style(caption, s.TextColor(k.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
			}
		})
		icon, fg := attendeeStatusLook(k, a.Status)
		ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.NoShrink(true), s.TextColor(fg)).Children(func() {
			ui.Icon(icons.Must(icon)).Style(s.Size(16, 16))
			ui.Text(core.Msg(attendeeStatusKeys[a.Status])).Style(caption)
		})
		if opts.Removable && !a.Organizer {
			core.IconAction(icons.Must("x"), fmt.Sprintf(core.Msg("attendee_list.remove"), a.Name), func() {
				slog.Debug("mujica: attendee_list remove", "id", a.ID)
				if opts.OnRemove != nil {
					opts.OnRemove(a.ID)
				}
			})
		}
	})
}

var attendeeStatusKeys = [...]string{"attendee_list.pending", "attendee_list.accepted", "attendee_list.tentative", "attendee_list.declined"}

func attendeeStatusLook(k theme.Tokens, status AttendeeStatus) (icon string, fg s.Color) {
	switch status {
	case AttendeeAccepted:
		return "circle-check", k.Success
	case AttendeeTentative:
		return "circle-alert", k.Warning
	case AttendeeDeclined:
		return "circle-x", k.Danger
	}
	return "clock", k.TextMuted
}
