package input

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// PasswordInputOptions configure a PasswordInput.
type PasswordInputOptions struct {
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter.
	OnSubmit func()
}

// PasswordInput is a masked field with a show and hide toggle; in is the text field inside root.
func PasswordInput(value *ui.Signal[string], opts PasswordInputOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: PasswordInput needs a value")
	}
	return textInputFrame(textInputLook{err: opts.Error}, func(root, _ ui.Element) ui.Element {
		shown := ui.NewSignal(false)
		ed := ui.TextInputBase(value).Placeholder(opts.Placeholder).Password(func() bool { return !shown.Get() }).OnSubmit(opts.OnSubmit).
			OnChange(func() { root.SetChanged() })
		ed.Label(opts.Label).Style(textInputRoom(10))
		passwordInputToggle(shown)
		return ed.Element
	})
}

// passwordInputToggle builds the show or hide button.
func passwordInputToggle(shown *ui.Signal[bool]) {
	show, hide, eye, off := core.Msg("password_input.show"), core.Msg("password_input.hide"), icons.Must("eye"), icons.Must("eye-off")
	name := func() string {
		if shown.Get() {
			return hide
		}
		return show
	}
	core.IconAction(func() *ui.SVG {
		if shown.Get() {
			return off
		}
		return eye
	}, name, func() {
		shown.Set(!shown.Peek())
		slog.Debug("mujica: password_input reveal", "shown", shown.Peek())
	}).Tooltip(name)
}
