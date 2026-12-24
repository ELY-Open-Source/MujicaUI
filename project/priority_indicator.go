package project

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PriorityIndicatorOptions configure a PriorityIndicator.
type PriorityIndicatorOptions struct {
	// IconOnly hides the text; the name stays in the label.
	IconOnly bool
}

var priorityKeys = [...]string{"priority_indicator.none", "priority_indicator.low", "priority_indicator.medium",
	"priority_indicator.high", "priority_indicator.urgent"}

// PriorityName is a priority's localized name.
func PriorityName(p Priority) string {
	projectCheckPriority(p)
	return core.Msg(priorityKeys[p])
}

// PriorityIndicator displays urgency with shapes and localized text.
func PriorityIndicator(priority func() Priority, opts PriorityIndicatorOptions) ui.Element {
	projectRequire("PriorityIndicator", "", "priority", priority)
	name := func() string { return PriorityName(priority()) }
	k := core.Tokens()
	d := core.Density()
	color := func() s.Color {
		switch priority() {
		case PriorityUrgent:
			return k.Danger
		case PriorityHigh:
			return k.Warning
		}
		return k.TextMuted
	}
	row := ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.NoShrink(true)).Role(ui.RoleImage).Label(name)
	return row.Children(func() {
		box := ui.Box().Style(s.Size(14, 14), s.NoShrink(true))
		box.Draw(func(p *ui.Painter, r ui.Rect) { priorityGlyph(p, r, priority(), color(), k.Surface, k.Border) })
		shown := ui.NewMemo(priority)
		ui.Effect(func() {
			shown.Get()
			box.Repaint()
		})
		if !opts.IconOnly {
			ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.TextColor(k.TextMuted),
				s.When(func() bool { return priority() == PriorityUrgent }, s.TextColor(k.Danger)),
				s.When(func() bool { return priority() == PriorityHigh }, s.TextColor(k.Warning)))
		}
	})
}

// priorityGlyph draws level bars, urgency marks or empty dashes.
func priorityGlyph(p *ui.Painter, r ui.Rect, pr Priority, col, bg, faint s.Color) {
	switch pr {
	case PriorityUrgent:
		p.Fill(r, col, 2)
		p.Fill(ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y + 3, W: 2, H: r.H - 8}, bg, 0)
		p.Fill(ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y + r.H - 4, W: 2, H: 2}, bg, 0)
	case PriorityNone:
		for i := range 3 {
			p.Fill(ui.Rect{X: r.X + 1 + float32(i)*4.5, Y: r.Y + r.H/2 - 1, W: 3, H: 2}, col, 0)
		}
	default:
		for i := range 3 {
			h := r.H * float32(i+1) / 3
			c := faint
			if i < int(pr) {
				c = col
			}
			p.Fill(ui.Rect{X: r.X + 1 + float32(i)*4.5, Y: r.Y + r.H - h, W: 3, H: h}, c, 1)
		}
	}
}
