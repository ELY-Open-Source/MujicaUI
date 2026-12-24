package account

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Session describes a device without carrying its authentication token.
type Session struct {
	ID, Device, Location string
	LastActive           time.Time
	// Current marks the session this window runs in.
	Current bool
}

// SessionList displays devices; onRevoke signs one out, onRevokeOthers all but the current one.
func SessionList[V ui.ListValue[Session]](sessions V, onRevoke func(id string), onRevokeOthers func()) ui.Element {
	if onRevoke == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "SessionList", "onRevoke"))
	}
	if onRevokeOthers == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "SessionList", "onRevokeOthers"))
	}
	var read func() []Session
	if !core.IsNil(sessions) {
		read = core.List[Session](sessions)
	}
	items := ui.NewMemoFunc(func() []Session {
		if read == nil {
			return nil
		}
		all, ids := read(), map[string]bool{}
		for _, it := range all {
			if it.ID == "" || it.Device == "" || ids[it.ID] {
				panic("mujica: Session needs a unique ID and a Device")
			}
			ids[it.ID] = true
		}
		return all
	}, nil)
	others := ui.NewMemo(func() int {
		n := 0
		for _, it := range items.Get() {
			if !it.Current {
				n++
			}
		}
		return n
	})
	k, d := core.Tokens(), core.Density()
	confirm := ui.NewSignal(false)
	root := ui.Column().Style(s.Gap(d.Unit()*3), s.MinWidth(420), s.Align(s.Stretch))
	return root.Children(func() {
		ui.Column().Role(ui.RoleList).Label(core.Msg("session_list.label")).Style(s.Align(s.Stretch)).Children(func() {
			accountRows(items.Get, func(it Session) string { return it.ID }, func(it Session) {
				ui.Row().Style(s.MinHeight(d.ControlHeight()+d.Unit()*4), s.Gap(d.Unit()*3), s.Align(s.Center),
					s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Role(ui.RoleListItem).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
							ui.Text(it.Device).Style(s.FontWeight(600), s.SingleLine(true))
							if it.Current {
								current := core.Msg("session_list.current")
								display.Badge(display.BadgeOptions{Text: func() string { return current }}, nil)
							}
						})
						ui.Text(sessionListDetail(it)).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
					})
					if !it.Current {
						input.Button(core.Msg("session_list.sign_out"), func() {
							slog.Debug("mujica: session_list sign out", "others", false)
							onRevoke(it.ID)
						}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary },
							Label: fmt.Sprintf(core.Msg("session_list.sign_out_of"), it.Device)})
					}
				})
			})
		})
		ui.Row().Children(func() {
			input.Button(core.Msg("session_list.sign_out_others"), func() { confirm.Set(true) },
				input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }}).
				Disabled(func() bool { return others.Get() == 0 })
		})
		title, text, label := core.Msg("session_list.confirm_title"), core.Msg("session_list.confirm_text"), core.Msg("session_list.sign_out_others")
		core.CloseBlocked(root, confirm, func() bool { return others.Get() == 0 }, func() {
			overlay.AlertDialog(confirm, overlay.AlertDialogOptions{
				Title:        func() string { return title },
				Description:  func() string { return fmt.Sprintf(text, others.Get()) },
				ConfirmLabel: func() string { return label },
				OnAction: func(string) {
					slog.Debug("mujica: session_list sign out", "others", true)
					onRevokeOthers()
				},
			})
		})
	})
}

// sessionListDetail formats the location and last active time, and follows the first minute.
func sessionListDetail(it Session) func() string {
	c := ui.Current()
	now, unknown := core.Msg("session_list.now"), core.Msg("session_list.unknown")
	aged := ui.NewSignal(false)
	if left := time.Minute - c.Now().Sub(it.LastActive); !it.LastActive.IsZero() && left > 0 {
		stop := c.After(left, func() { aged.Set(true) })
		ui.OnCleanup(stop)
	}
	return func() string {
		aged.Get()
		when := now
		if ago := c.Now().Sub(it.LastActive); it.LastActive.IsZero() {
			when = unknown
		} else if ago >= time.Minute {
			when = it.LastActive.Format("2006-01-02 15:04")
		}
		if it.Location == "" {
			return when
		}
		return it.Location + " · " + when
	}
}
