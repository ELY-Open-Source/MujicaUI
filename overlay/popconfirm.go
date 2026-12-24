package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// PopconfirmOptions configure a Popconfirm. Title is required.
type PopconfirmOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// ConfirmLabel and CancelLabel follow; they are "Confirm" and "Cancel" when empty.
	ConfirmLabel func() string
	CancelLabel  func() string
	// Danger paints the confirm button as destructive.
	Danger bool
	// OnAction runs with ActionConfirm as the user confirms, which closes the panel.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button, Escape or a press outside; setting open again keeps the panel.
	OnClose func()
}

// Popconfirm asks for a light confirmation by anchor while open is true; use AlertDialog for high-risk actions.
func Popconfirm(anchor ui.Element, open *ui.Signal[bool], opts PopconfirmOptions) {
	if !anchor.Valid() {
		panic("mujica: Popconfirm needs an anchor")
	}
	if opts.Title == nil {
		panic("mujica: Popconfirm needs a Title")
	}
	need(open != nil, named("Popconfirm", ui.Untrack(opts.Title)), "open signal")
	confirm, cancel := textOr(opts.ConfirmLabel, "popconfirm.confirm"), textOr(opts.CancelLabel, "popconfirm.cancel")
	look := input.Primary
	if opts.Danger {
		look = input.Danger
	}
	u := core.Density().Unit()
	l := newLayer("popconfirm", open, nil, opts.OnClose)
	ui.PopoverBase(anchor, l.shown, func(panel ui.Element) {
		ignoreHeld(panel)
		panel.Role(ui.RoleAlertDialog).Label(opts.Title).Description(optional(opts.Description)).Style(core.OverlayStyle(), s.Padding(u*3), s.Gap(u*3),
			s.Align(s.Stretch), s.MaxWidth(PopoverWide(320)), s.MaxHeight(PopoverRoom(anchor)))
		// The text scrolls so the actions stay in the window.
		ui.ScrollView().Style(s.Shrink(1)).Focusable().FocusRingOffset(-2).Label(opts.Title).Children(func() { popconfirmText(opts) })
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End), s.NoShrink(true)).Children(func() {
			// Danger focuses Cancel, so a second Enter never runs the destructive action.
			no := input.Button(cancel, func() { l.close("button") }, input.ButtonOptions{Variant: variant(input.Secondary)})
			yes := input.Button(confirm, func() { confirmed("popconfirm", open, opts.OnAction) }, input.ButtonOptions{Variant: variant(look)})
			if opts.Danger {
				no.AutoFocus()
			} else {
				yes.AutoFocus()
			}
		})
	}, popoverPlace)
}

// popconfirmText is the icon, title and description of a Popconfirm.
func popconfirmText(opts PopconfirmOptions) {
	u, color := core.Density().Unit(), s.Palette.Warning
	if opts.Danger {
		color = s.Palette.Danger
	}
	ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
		ui.Icon(icons.Must("circle-alert")).Style(s.Size(18, 18), s.TextColor(color), s.NoShrink(true), s.Margin(1, 0, 0, 0), s.AlignSelf(s.Start))
		ui.Column().Style(s.Gap(u), s.Shrink(1), s.MinWidth(0)).Children(func() {
			ui.Text(opts.Title).Style(s.FontWeight(600))
			showText(optional(opts.Description), s.TextColor(s.Palette.TextMuted))
		})
	})
}
