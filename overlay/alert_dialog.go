package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ActionConfirm is what OnAction gets from the confirm button of an AlertDialog or a Popconfirm.
const ActionConfirm = "confirm"

// AlertDialogOptions configure an AlertDialog. Title is required.
type AlertDialogOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// ConfirmLabel follows and is "Delete" when empty; CancelLabel is "Cancel".
	ConfirmLabel func() string
	CancelLabel  func() string
	// ConfirmText follows; when set, it must be typed before Confirm unlocks.
	ConfirmText func() string
	// OnAction runs with ActionConfirm as the user confirms, which closes the alert.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button or Escape; setting open again keeps the alert.
	OnClose func()
}

// AlertDialog confirms a destructive action while open is true; Cancel has the focus.
func AlertDialog(open *ui.Signal[bool], opts AlertDialogOptions) {
	if opts.Title == nil {
		panic("mujica: AlertDialog needs a Title")
	}
	need(open != nil, named("AlertDialog", ui.Untrack(opts.Title)), "open signal")
	description, want := optional(opts.Description), optional(opts.ConfirmText)
	confirm, cancel := textOr(opts.ConfirmLabel, "alert_dialog.confirm"), textOr(opts.CancelLabel, "alert_dialog.cancel")
	u := core.Density().Unit()
	l := newLayer("alert_dialog", open, func(backdrop bool) bool { return backdrop }, opts.OnClose)
	l.dialog(func(back, panel ui.Element) {
		typed := ui.NewSignal("")
		back.Style(s.Background(OverlayScrim), s.Padding(16))
		DialogPanel(panel, 420, false)
		panel.Role(ui.RoleAlertDialog).Label(opts.Title).Description(description)
		ui.Row().Style(s.Gap(u*3), s.Align(s.Start), s.NoShrink(true)).Children(func() {
			ui.Icon(icons.Must("triangle-alert")).Style(s.Size(22, 22), s.TextColor(s.Palette.Danger), s.NoShrink(true), s.Margin(1, 0, 0, 0), s.AlignSelf(s.Start))
			dialogTitle(opts.Title)
		})
		ui.Show(func() bool { return description() != "" }, func() {
			// A long description scrolls so the field and the actions stay in the window.
			ui.ScrollView().Style(s.Shrink(1), s.Padding(0, 0, 0, 22+u*3)).Focusable().FocusRingOffset(-2).Label(opts.Title).Children(func() {
				ui.Text(description).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Show(func() bool { return want() != "" }, func() { alertDialogTyped(typed, want) })
		dialogActions(func() {
			input.Button(cancel, func() { l.close("button") }, input.ButtonOptions{Variant: variant(input.Secondary)}).AutoFocus()
			input.Button(confirm, func() { confirmed("alert_dialog", open, opts.OnAction) }, input.ButtonOptions{Variant: variant(input.Danger)}).
				Disabled(func() bool { return want() != "" && typed.Get() != want() })
		})
	})
}

// confirmed closes a layer by its confirm button.
func confirmed(name string, open *ui.Signal[bool], onAction func(id string)) {
	slog.Debug("mujica: "+name+" close", "by", ActionConfirm)
	open.Set(false)
	if onAction != nil {
		onAction(ActionConfirm)
	}
}

func variant(v input.ButtonVariant) func() input.ButtonVariant {
	return func() input.ButtonVariant { return v }
}

// alertDialogTyped builds the confirmation field; Enter in it never confirms, even mid-composition.
func alertDialogTyped(typed *ui.Signal[string], want func() string) {
	d, format := core.Density(), core.Msg("alert_dialog.type_to_unlock")
	prompt := func() string { return fmt.Sprintf(format, want()) }
	ui.Column().Style(s.Gap(d.Unit()), s.NoShrink(true), s.Align(s.Stretch)).Children(func() {
		ui.Text(prompt).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Palette.TextMuted))
		ui.TextInputBase(typed).Label(prompt).Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Radius(theme.ControlRadius),
			s.Background(s.Palette.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border))
	})
}
