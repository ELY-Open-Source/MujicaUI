package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChangeKind tags a release note.
type ChangeKind int

const (
	ChangeNew ChangeKind = iota
	ChangeImproved
	ChangeFixed
)

// ReleaseChange is one line of release notes.
type ReleaseChange struct {
	ID   string
	Kind ChangeKind
	Text string
}

// Release is a version's notes.
type Release struct {
	ID            string
	Version, Date string
	Changes       []ReleaseChange
}

// WhatsNewHide is the OnAction id of a user's change of the hide choice.
const WhatsNewHide = "hide"

// WhatsNewDialogOptions configure a WhatsNewDialog.
type WhatsNewDialogOptions struct {
	// Title replaces the built-in "What's new".
	Title string
	// OnAction runs with WhatsNewHide after the user changed the hide choice.
	OnAction func(id string)
	// OnClose runs as the user closes the dialog.
	OnClose func()
}

// WhatsNewDialog displays release notes and a persistent hide choice.
func WhatsNewDialog[V ui.ListValue[Release]](open, hide *ui.Signal[bool], releases V, opts WhatsNewDialogOptions) {
	if open == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "WhatsNewDialog", "open signal"))
	}
	if hide == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "WhatsNewDialog", "hide signal"))
	}
	if core.IsNil(releases) {
		panic("mujica: WhatsNewDialog needs releases")
	}
	read := core.List[Release](releases)
	if len(ui.Untrack(read)) == 0 {
		panic("mujica: WhatsNewDialog needs releases")
	}
	id := func(r Release) string { return r.ID }
	items := ui.NewMemoFunc(func() []Release {
		all := read()
		for _, rel := range all {
			if rel.Version == "" {
				panic("mujica: Release needs a Version")
			}
			for _, change := range rel.Changes {
				if change.Kind < ChangeNew || change.Kind > ChangeFixed || change.Text == "" {
					panic("mujica: ReleaseChange needs a valid Kind and Text")
				}
			}
			core.Unique(rel.Changes, func(c ReleaseChange) string { return c.ID }, "mujica: WhatsNewDialog")
		}
		core.Unique(all, id, "mujica: WhatsNewDialog")
		return all
	}, nil)
	ui.Effect(func() { items.Get() })
	// The dialog closes as anything around the call turns off.
	off := core.Disabled(ui.Box().Role(ui.RoleNone).Style(s.Position(s.Absolute)))
	ui.AfterFrame(func() {
		if open.Peek() && off() {
			open.Set(false)
		}
	})
	title := opts.Title
	if title == "" {
		title = core.Msg("whats_new_dialog.title")
	}
	closed := func() {
		slog.Debug("mujica: whats_new_dialog close", "hide", hide.Peek())
		if opts.OnClose != nil {
			opts.OnClose()
		}
	}
	overlay.Dialog(open, overlay.DialogOptions{Title: func() string { return title }, Width: 480, Decorated: true, OnClose: closed, Actions: func() {
		box := input.Checkbox(hide, core.Msg("whats_new_dialog.hide"), input.CheckboxOptions{})
		box.OnChange(func() {
			if opts.OnAction != nil {
				opts.OnAction(WhatsNewHide)
			}
		})
		ui.Box().Style(s.Grow(1))
		input.Button(core.Msg("whats_new_dialog.close"), func() {
			open.Set(false)
			closed()
		}, input.ButtonOptions{}).AutoFocus()
	}}, func() { ui.For(items.Get, id, func(r Release) { whatsNewRelease(r) }) })
}

func whatsNewRelease(rel Release) {
	k, d := core.Tokens(), core.Density()
	ui.Column().Style(s.Gap(d.Unit()*2), s.Align(s.Stretch)).Role(ui.RoleGroup).Label(rel.Version).Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.End)).Children(func() {
			ui.Text(rel.Version).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600))
			if rel.Date != "" {
				ui.Text(rel.Date).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
			}
		})
		for _, ch := range rel.Changes {
			ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Start)).Children(func() {
				tone := map[ChangeKind]display.BadgeTone{ChangeNew: display.BadgeAccent, ChangeImproved: display.BadgeInfo, ChangeFixed: display.BadgeSuccess}[ch.Kind]
				kind := core.Msg(fmt.Sprintf("whats_new_dialog.kind%d", ch.Kind))
				display.Badge(display.BadgeOptions{Text: func() string { return kind }, Tone: tone}, nil).Style(s.NoShrink(true))
				ui.Text(ch.Text).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0))
			})
		}
	})
}
