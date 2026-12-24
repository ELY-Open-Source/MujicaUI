package input

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScrubInputOptions configure a ScrubInput; the range and step rules are NumberInput's.
type ScrubInputOptions struct {
	Min, Max  float64
	Step      float64
	Precision int
}

// scrubInputPixels is how far a drag moves for one step.
const scrubInputPixels float32 = 4

// ScrubInput edits value by dragging its label sideways, one Step per 4 DIPs, or by typing in its field; in is the part of root that takes the keys.
func ScrubInput(label string, value *ui.Signal[float64], opts ScrubInputOptions) (root, in ui.Element) {
	if label == "" || value == nil {
		panic("mujica: ScrubInput needs a label and a value")
	}
	number := NumberInputOptions{Min: opts.Min, Max: opts.Max, Step: opts.Step, Precision: opts.Precision, Label: label}
	spec, u := NumberInputResolve(number), core.Density().Unit()
	root = ui.Row().Style(s.Gap(u * 2))
	root.Children(func() {
		scrubInputLabel(label, func(steps int) {
			// One grid step at a time, so a long drag stops at the bound.
			v := value.Peek()
			for range max(steps, -steps) {
				v = spec.StepBy(v, max(-1, min(1, steps)))
			}
			if v == value.Peek() {
				return
			}
			value.Set(v)
			slog.Debug("mujica: scrub_input scrubbed", "label", label, "value", v)
			root.SetChanged()
		})
		var field ui.Element
		field, in = NumberInput(value, number)
		field.OnChange(func() { root.SetChanged() }).Style(s.Width(u * 36))
	})
	return root, in
}

// scrubInputLabel is the label; move gets the steps of a drag as it goes on.
func scrubInputLabel(label string, move func(steps int)) {
	k, held := core.Tokens(), ui.NewSignal(false)
	box := ui.Box().Role(ui.RoleNone).Style(s.NoShrink(true), s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorResizeEW), s.TextColor(k.TextMuted),
		s.Hover(s.TextColor(k.AccentText)), s.When(held, s.TextColor(k.AccentText)))
	// last is where the pointer was, carry what it moved short of a step.
	var last, carry float32
	box.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				held.Set(true)
				last, carry = ev.Window.X, 0
			}
		case ui.PointerMove:
			if !held.Peek() {
				return
			}
			carry, last = carry+ev.Window.X-last, ev.Window.X
			if steps := int(carry / scrubInputPixels); steps != 0 {
				carry -= float32(steps) * scrubInputPixels
				move(steps)
			}
		case ui.PointerRelease, ui.PointerCancel:
			held.Set(false)
		}
	}).Children(func() {
		ui.Text(label).Style(s.Underline(true), s.DecorationColor(k.Border), s.SingleLine(true))
	})
}
