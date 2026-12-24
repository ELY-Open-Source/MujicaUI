package input

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TextInputOptions configure a TextInput.
type TextInputOptions struct {
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// Leading and Trailing build content inside the field's edges.
	Leading  func()
	Trailing func()
	// Clearable shows a clear button while there is text; Escape clears too.
	Clearable bool
	// ReadOnly follows and keeps the text selectable and copyable but not editable.
	ReadOnly func() bool
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter.
	OnSubmit func()
}

// TextInput is a single-line field editing value; in is the text field inside root, for focus and keys.
func TextInput(value *ui.Signal[string], opts TextInputOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: TextInput needs a value")
	}
	readOnly := optional(opts.ReadOnly)
	return textInputFrame(textInputLook{readOnly: readOnly, err: opts.Error}, func(root, frame ui.Element) ui.Element {
		if opts.Leading != nil {
			opts.Leading()
		}
		ed := ui.TextInputBase(value).Placeholder(opts.Placeholder).ReadOnly(readOnly).OnSubmit(opts.OnSubmit).
			OnChange(func() { root.SetChanged() })
		ed.Label(opts.Label).Style(textInputRoom(10))
		if opts.Clearable {
			textInputClear(frame, ed.Element, func() bool { return value.Get() != "" && !readOnly() }, func() {
				value.Set("")
				slog.Debug("mujica: text_input clear")
				root.SetChanged()
			})
		}
		if opts.Trailing != nil {
			opts.Trailing()
		}
		return ed.Element
	})
}

// textInputRoom asks for MyGo's 200 DIPs, takes what is left and shrinks to units density units.
func textInputRoom(units float32) s.Attr {
	return s.Of(s.Width(200), s.Grow(1), s.MinWidth(core.Density().Unit()*units))
}

// textInputLook is what a field frame shows; a nil func is the zero, and callers chain Disabled on the root.
type textInputLook struct {
	area     bool
	readOnly func() bool
	err      func() string
	// footer builds content below the field's end while footed is true.
	footer func()
	footed func() bool
}

// textInputFrame builds the bordered field around what build returns as the input; build forwards the edits to root.
func textInputFrame(look textInputLook, build func(root, frame ui.Element) ui.Element) (root, in ui.Element) {
	k, d := core.Tokens(), core.Density()
	readOnly, problem, footed := optional(look.readOnly), optional(look.err), optional(look.footed)
	wrong := func() bool { return problem() != "" }
	root = ui.Column().Style(s.Gap(d.Unit()), s.NoShrink(true))
	root.Children(func() {
		frame := ui.Row().Style(s.Radius(theme.ControlRadius), s.Gap(d.Unit()*2), s.Cursor(s.CursorText), s.BorderWidth(theme.BorderWidth), core.ColorFade)
		if look.area {
			frame.Style(s.Align(s.Stretch))
		} else {
			frame.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3))
		}
		frame.Children(func() { in = build(root, frame) })
		in.FocusRing(false).Error(problem)
		frame.OnClick(func() { in.Focus() })
		frame.Style(s.Dynamic(func() s.Attr {
			bg, border := k.Surface, k.ControlBorder
			if readOnly() {
				bg, border = k.Background, k.Border
			}
			switch {
			case wrong():
				border = k.Danger
			case in.Focused() && !readOnly():
				border = k.Focus
			case !readOnly():
				now := core.Resolved()
				return s.Of(s.Background(bg), s.BorderColor(border), s.Hover(s.BorderColor(now.ControlBorder.Mix(now.Text, 0.35))))
			}
			return s.Of(s.Background(bg), s.BorderColor(border))
		}))
		textInputRing(frame, in.FocusVisible)
		ui.Show(func() bool { return wrong() || footed() }, func() {
			ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Start)).Children(func() {
				ui.Show(wrong, func() {
					ui.Text(problem).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)), s.Grow(1), s.MinWidth(0))
				}, func() { ui.Spacer() })
				ui.Show(footed, look.footer)
			})
		})
	})
	return root, in
}

// textInputRing draws the focus ring of the input inside box around box.
func textInputRing(box ui.Element, on func() bool) {
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if on() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		on()
		box.Repaint()
	})
}

// textInputClear shows a clear button in frame while can is true and the field is on; a click on it, or Escape in in, runs clear and keeps in focused.
func textInputClear(frame, in ui.Element, can func() bool, clear func()) {
	k, disabled, off := core.Tokens(), core.Disabled(frame), ui.NewSignal(false)
	// No signal tells that an element around the field turned off.
	ui.AfterFrame(func() { off.Set(disabled()) })
	run := func() {
		clear()
		in.Focus()
	}
	in.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 || !can() {
			return false
		}
		run()
		return true
	})
	name := core.Msg("text_input.clear")
	ui.Show(func() bool { return can() && !off.Get() }, func() {
		ui.Box().Role(ui.RoleButton).Label(name).OnClick(run).Style(fieldButton(k)).Children(func() {
			ui.Icon(icons.Must("x")).Style(s.Size(14, 14))
		})
	})
}

// fieldButton is the look of a small pointer-only button inside a field.
func fieldButton(k theme.Tokens) s.Attr {
	return s.Of(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)))
}
