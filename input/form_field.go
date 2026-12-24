package input

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FormFieldOptions configure a FormField.
type FormFieldOptions struct {
	// Required marks the label; the check itself belongs to the caller or Form.
	Required bool
	// Description follows and shows below the control.
	Description func() string
	// Error follows, shows below the control and marks it invalid for assistive technology.
	Error func() string
	// Horizontal puts the label beside the control instead of above it.
	Horizontal bool
}

// FormField labels the element control returns and shows help and error text for it.
func FormField(label string, opts FormFieldOptions, control func() ui.Element) ui.Element {
	if !opts.Horizontal {
		field, _ := formFieldBuild(label, opts, false, control)
		return field
	}
	return formFieldGrid(func() { formFieldBuild(label, opts, true, control) })
}

// formFieldGrid holds fields whose labels sit in a column beside their controls.
func formFieldGrid(fields func()) ui.Element {
	u := core.Density().Unit()
	return ui.Box().Style(s.Columns(s.Tracks(s.FitContent(), s.Fr(1))), s.GapX(u*3), s.GapY(u*4), s.Align(s.Start)).Children(fields)
}

// formFieldBuild builds the label and the control column, two grid cells with beside; it returns the field, or its control column, and the control.
func formFieldBuild(label string, opts FormFieldOptions, beside bool, control func() ui.Element) (field, ctrl ui.Element) {
	if label == "" {
		panic("mujica: FormField needs a label")
	}
	if control == nil {
		panic(fmt.Sprintf("mujica: FormField %q requires non-nil control", label))
	}
	k, d := core.Tokens(), core.Density()
	muted := ui.NewSignal(false)
	note := func(text func() string, color s.Color) {
		ui.Show(func() bool { return text() != "" }, func() {
			ui.Text(text).Role(ui.RoleNone).Style(s.TextColor(color), s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	}
	body := func() {
		head := ui.Row().Style(s.Gap(d.Unit()))
		if beside {
			head.Style(s.MinHeight(d.ControlHeight()), s.Justify(s.End))
		}
		head.Children(func() {
			ui.Text(label).Style(s.FontWeight(500), s.SingleLine(true), s.When(muted, s.TextColor(k.TextMuted)))
			if opts.Required {
				ui.Text("*").Role(ui.RoleNone).Style(s.TextColor(k.Danger))
			}
		})
		help, problem := optional(opts.Description), optional(opts.Error)
		content := ui.Column().Style(s.Gap(d.Unit()*1.5), s.MinWidth(0)).Children(func() {
			ctrl = control()
			if !ctrl.Valid() {
				panic("mujica: FormField " + label + ": control returned nil")
			}
			note(help, k.TextMuted)
			note(problem, k.Danger)
		})
		ctrl.Label(label).Description(help).Error(problem)
		if opts.Required {
			ctrl.Description(core.Msg("form.required"))
		}
		off := core.Disabled(ctrl)
		// No signal tells that the control turned off.
		ui.AfterFrame(func() { muted.Set(off()) })
		head.OnClick(func() { ctrl.Focus() })
		field = content
	}
	if beside {
		body()
		return field, ctrl
	}
	root := ui.Column().Style(s.Gap(d.Unit() * 1.5)).Children(body)
	return root, ctrl
}
