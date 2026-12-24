package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DialogOptions configure a Dialog. Title is required.
type DialogOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// Width is 440 DIPs when zero; the window always bounds it.
	Width float32
	// Decorated draws the double border, corner ornaments and title rule.
	Decorated bool
	// Actions builds the footer, usually buttons, aligned to the end.
	Actions func()
	// KeepOnBackdrop follows and ignores clicks on the backdrop.
	KeepOnBackdrop func() bool
	// KeepOnEscape follows and ignores Escape.
	KeepOnEscape func() bool
	// HideClose follows and removes the close button from the header.
	HideClose func() bool
	// OnClose runs as the user closes the dialog; setting open again keeps it.
	OnClose func()
}

// Dialog shows a modal dialog while open is true, trapping and then restoring the focus; content may be nil and runs at each opening.
func Dialog(open *ui.Signal[bool], opts DialogOptions, content func()) {
	if opts.Title == nil {
		panic("mujica: Dialog needs a Title")
	}
	need(open != nil, named("Dialog", ui.Untrack(opts.Title)), "open signal")
	description, hideClose := optional(opts.Description), optional(opts.HideClose)
	l := newLayer("dialog", open, func(backdrop bool) bool {
		if backdrop {
			return ui.Untrack(optional(opts.KeepOnBackdrop))
		}
		return ui.Untrack(optional(opts.KeepOnEscape))
	}, opts.OnClose)
	l.dialog(func(back, panel ui.Element) {
		back.Style(s.Background(OverlayScrim), s.Padding(16))
		DialogPanel(panel, opts.Width, opts.Decorated)
		panel.Label(opts.Title).Description(description)
		dialogHeader(opts.Title, opts.Decorated, func() bool { return !hideClose() }, "dialog.close", l)
		// Description and content scroll together so the actions always keep their room.
		ui.ScrollView().Style(s.Shrink(1), s.Gap(core.Density().Unit()*3)).Children(func() {
			showText(description, s.TextColor(s.Palette.TextMuted))
			if content != nil {
				content()
			}
		})
		if opts.Actions != nil {
			dialogActions(opts.Actions)
		}
	})
}

// DialogPanel styles a centered dialog panel; zero width is 440 DIPs.
func DialogPanel(panel ui.Element, width float32, decorated bool) {
	need(panel.Valid(), "DialogPanel", "panel")
	u := core.Density().Unit()
	if width == 0 {
		width = 440
	}
	panel.Style(core.OverlayStyle(), enterFrom(s.Y(4)), s.Width(width), within(16), s.Padding(u*6), s.Gap(u*3), s.Align(s.Stretch))
	if decorated {
		ink := core.Tokens().Ornament
		panel.Style(s.BorderColor(ink), s.Padding(u*6+6)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			internal.Frame(p, r, 5, 7, ink)
		})
	}
}

// dialogHeader builds the title and, while closable, the button that closes l.
func dialogHeader(title func() string, decorated bool, closable func() bool, closeKey string, l *layer) {
	u := core.Density().Unit()
	ui.Column().Style(s.Gap(u), s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Start)).Children(func() {
			dialogTitle(title)
			ui.Show(closable, func() {
				core.IconAction(icons.Must("x"), core.Msg(closeKey), func() { l.close("button") }).Style(s.Margin(-4, -4, 0, 0), s.NoShrink(true))
			})
		})
		if decorated {
			ink := core.Tokens().Ornament
			ui.Box().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Height(9), s.Margin(2, 0, 2, 0)).Draw(func(p *ui.Painter, r ui.Rect) {
				internal.RuleDiamond(p, r, 10, 7, ink)
			})
		}
	})
}

func dialogTitle(title func() string) {
	ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.Grow(1), s.Shrink(1))
}

// dialogActions lays out a dialog footer.
func dialogActions(actions func()) {
	u := core.Density().Unit()
	ui.Row().Style(s.Gap(u*2), s.Justify(s.End), s.Wrap(true), s.NoShrink(true), s.Margin(u*2, 0, 0, 0)).Children(actions)
}
