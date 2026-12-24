package display

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// EditableTextOptions configure the editable mode of Text.
type EditableTextOptions struct {
	// Saving follows the caller's save in progress and blocks editing.
	Saving func() bool
	// Error follows the caller's save failure, shown below the text.
	Error func() string
	// Label names the text for assistive technology.
	Label string
	// OnCancel runs as Escape discards an edit.
	OnCancel func()
}

// editableText is the state of one EditableText.
type editableText struct {
	value, draft *ui.Signal[string]
	editing      *ui.Signal[bool]
	saving       func() bool
	problem      func() string
	label        string
	// refocus says that the keys ended the edit, so the text takes the focus back.
	refocus bool
	root    ui.Element
}

// EditableText is Text's editable mode with confirm and cancel.
func EditableText(value *ui.Signal[string], opts EditableTextOptions) ui.Element {
	if value == nil {
		panic("mujica: EditableText requires non-nil value signal")
	}
	u, saveName := core.Density().Unit(), core.Msg("editable_text.saving")
	t := &editableText{value: value, draft: ui.NewSignal(""), editing: ui.NewSignal(false),
		saving: optional(opts.Saving), problem: optional(opts.Error), label: opts.Label}
	t.root = ui.Column().Style(s.Gap(u), s.Align(s.Start), s.MaxWidth(s.Percent(100))).Busy(t.saving)
	return t.root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.MaxWidth(s.Percent(100))).Children(func() {
			ui.Show(func() bool { return t.editing.Get() && !t.saving() }, func() { t.field(opts.OnCancel) }, t.text)
			ui.Show(t.saving, func() {
				core.Spinner(core.SpinnerOptions{Size: 12, Label: func() string { return saveName }})
			})
		})
		ui.Text(t.problem).Hidden(func() bool { return t.problem() == "" }).
			Style(s.TextColor(s.Palette.Danger), s.FontSize(core.FontSize(theme.CaptionSize)))
	})
}

// editableRoom is the room for text a field asks for; it shrinks in a narrow place.
const editableRoom = 200

var editableBox = s.Of(s.MinWidth(theme.MinHitSize*2), s.MinHeight(theme.MinHitSize), s.Radius(theme.ControlRadius))

// text shows the value; Enter or a double click edits it.
func (t *editableText) text() {
	pad := core.Density().Unit() / 2
	start := func() {
		if !t.saving() {
			t.draft.Set(t.value.Peek())
			t.editing.Set(true)
		}
	}
	box := ui.Row().Focusable().Label(t.label).Error(t.problem).Style(editableBox, s.Padding(pad+1, pad*2+1),
		s.BorderWidth(0, 0, 1, 0), s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Border),
		s.When(func() bool { return t.problem() != "" }, s.BorderColor(s.Palette.Danger)),
		s.When(func() bool { return !t.saving() }, s.Hover(s.Background(s.Palette.SurfaceHover))),
		// Dimmed as a disabled part, which would drop the focus.
		s.When(t.saving, s.Opacity(0.5)), core.ColorFade)
	box.OnShortcut(0, ui.KeyEnter, start).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			start()
		}
	}).Children(func() { ui.Text(t.value).Style(s.SingleLine(true)) })
	if t.refocus {
		t.refocus = false
		box.AutoFocus()
	}
}

// field edits the draft; Enter and leaving confirm, Escape cancels.
func (t *editableText) field(onCancel func()) {
	c, pad := ui.Current(), core.Density().Unit()/2
	// A save that starts drops the edit for good.
	ui.OnCleanup(func() { t.editing.Set(false) })
	// The branch goes with editing, and its going may move the focus once more.
	confirm := func() {
		if !t.editing.Peek() || t.saving() {
			return
		}
		t.editing.Set(false)
		if text := t.draft.Peek(); text != t.value.Peek() {
			t.value.Set(text)
			slog.Debug("mujica: editabletext changed", "len", len(text))
			t.root.SetChanged()
		}
	}
	row := ui.Row().Style(editableBox)
	off := core.Disabled(row)
	row.Children(func() {
		in := ui.TextInputBase(t.draft).OnSubmit(func() {
			t.refocus = true
			confirm()
		})
		in.Label(t.label).Error(t.problem).Style(s.Width(editableRoom+pad*4+theme.BorderWidth*2), s.Grow(1), s.MinWidth(theme.MinHitSize*3),
			s.Padding(pad, pad*2), s.Radius(theme.ControlRadius),
			s.Background(s.Palette.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text))
		in.OnShortcut(0, ui.KeyEscape, func() {
			t.refocus = true
			t.editing.Set(false)
			slog.Debug("mujica: editabletext canceled")
			if onCancel != nil {
				onCancel()
			}
		}).OnFocus(func(on bool) {
			if on {
				return
			}
			// Turning off takes the focus too, before it shows in a style: that confirms nothing.
			c.Post(func() {
				if in.Valid() && !off() {
					confirm()
				}
			})
		})
		// MyGo rings no element that takes text.
		in.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if in.FocusVisible() {
				p.FocusRing(r, theme.ControlRadius)
			}
		}).AutoFocus()
	})
}
