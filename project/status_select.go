package project

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StatusSelectOptions configure a StatusSelect.
type StatusSelectOptions struct {
	Label string
}

var statusGroupKeys = [...]string{"status_select.backlog", "status_select.unstarted", "status_select.started",
	"status_select.completed", "status_select.canceled"}

// StatusSelect chooses a status grouped by workflow stage.
func StatusSelect(value *ui.Signal[string], statuses []WorkflowStatus, opts StatusSelectOptions) ui.Element {
	projectRequire("StatusSelect", opts.Label, "value", value)
	if len(statuses) == 0 {
		panic("mujica: StatusSelect needs statuses")
	}
	for i, st := range statuses {
		if st.Group < StatusBacklog || st.Group > StatusCanceled || st.ID == "" {
			panic(fmt.Sprintf("mujica: StatusSelect status %+v is not valid", st))
		}
		for _, o := range statuses[:i] {
			if o.ID == st.ID {
				panic(fmt.Sprintf("mujica: StatusSelect status %q repeats", st.ID))
			}
		}
	}
	current := ui.NewMemo(func() WorkflowStatus { return projectStatus(statuses, value.Get()) })
	ui.Effect(func() { current.Get() })
	c := ui.Current()
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("status_select.label")
	}
	open := ui.NewSignal(false)
	parts := ui.SelectBaseOpen(value, open)
	tr := parts.Trigger
	tr.Label(label).Description(func() string { return current.Get().Name })
	tr.Style(s.Width(s.MaxContent), s.NoShrink(true))
	last := value.Peek()
	tr.OnChange(func() {
		slog.Debug("mujica: status_select change", "from", last, "to", value.Peek())
		last = value.Peek()
	})
	input.SelectField(tr, open.Get, func() {
		ui.DynamicOn(func() StatusGroup { return current.Get().Group }, statusGlyphBox)
		ui.Text(func() string { return current.Get().Name }).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.TextColor(k.Text))
	})
	core.CloseBlocked(tr, open, nil, func() {
		parts.Popup(func(panel ui.Element) {
			input.SelectPanel(panel, label).Style(s.MinWidth(tr.LayoutBounds().W))
			wh := c.Size().Peek().Height
			ui.Column().Style(s.MaxHeight(min(320, wh/2)), s.Overflow(s.Scroll)).Children(func() {
				for g := StatusBacklog; g <= StatusCanceled; g++ {
					first := true
					for _, st := range statuses {
						if st.Group != g {
							continue
						}
						if first {
							projectCaption(core.Msg(statusGroupKeys[g]), k.TextMuted).Style(s.Padding(d.Unit(), d.Unit()*2)).Role(ui.RoleColumnHeader)
							first = false
						}
						row := parts.Item(st.ID)
						input.SelectRow(row, row.Focused, func() bool { return value.Get() == st.ID }, st.Name)
						row.Children(func() {
							statusGlyphBox(st.Group)
							ui.Text(st.Name).Style(s.SingleLine(true))
						})
					}
				}
			})
		})
	})
	return tr
}

// statusGlyphBox reserves 14 DIPs for a status glyph.
func statusGlyphBox(g StatusGroup) {
	k := core.Tokens()
	ui.Box().Style(s.Size(14, 14), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { statusGlyph(p, r, g, k) })
}

// statusGlyph draws a distinct shape for each workflow stage.
func statusGlyph(p *ui.Painter, r ui.Rect, g StatusGroup, k theme.Tokens) {
	cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-1
	ring := func(col s.Color) {
		var path ui.Path
		internal.Arc(&path, cx, cy, rad, 0, 2*math.Pi, true)
		p.StrokePath(&path, 1.5, col)
	}
	switch g {
	case StatusBacklog:
		for i := 0; i < 8; i += 2 {
			var path ui.Path
			internal.Arc(&path, cx, cy, rad, float64(i)*math.Pi/4, float64(i+1)*math.Pi/4, true)
			p.StrokePath(&path, 1.5, k.TextMuted)
		}
	case StatusUnstarted:
		ring(k.TextMuted)
	case StatusStarted:
		ring(k.Warning)
		p.FillPath(internal.Sector(cx, cy, 0, rad-2, 0, math.Pi), k.Warning)
	case StatusCompleted:
		p.FillPath(internal.Sector(cx, cy, 0, rad+1, 0, 2*math.Pi), k.Success)
		internal.Mark(p, ui.Rect{X: r.X + 3, Y: r.Y + 3, W: r.W - 6, H: r.H - 6}, "check", k.Surface)
	case StatusCanceled:
		p.FillPath(internal.Sector(cx, cy, 0, rad+1, 0, 2*math.Pi), k.TextMuted)
		internal.Mark(p, ui.Rect{X: r.X + 3, Y: r.Y + 3, W: r.W - 6, H: r.H - 6}, "x", k.Surface)
	}
}
