package chart

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DrawingToolbarOptions configure a DrawingToolbar.
type DrawingToolbarOptions struct {
	// Horizontal uses a row; the default uses a column.
	Horizontal bool
}

// DrawingToolbar selects tools and manages lock, clear, and undo.
func DrawingToolbar(d *DrawingTools, opts DrawingToolbarOptions) ui.Element {
	if d == nil {
		panic("mujica: DrawingToolbar needs drawings")
	}
	k, u := core.Tokens(), core.Density().Unit()
	rev := d.changes()
	dir, group := s.Vertical, ui.Vertical
	if opts.Horizontal {
		dir, group = s.Horizontal, ui.Horizontal
	}
	bar := ui.Column().Style(s.Direction(dir), s.Align(s.Center), s.Gap(u), s.Padding(u), s.Radius(theme.CardRadius), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleToolbar).Label(core.Msg("drawing_toolbar.label")).FocusGroup(group)
	ui.Effect(func() {
		rev.Get()
		d.check()
	})
	locked := func() bool { rev.Get(); return d.Locked }
	pick := func(t DrawingTool) {
		if !d.Locked && d.Tool != t {
			d.Tool = t
			d.pending, d.moving = nil, false
			slog.Debug("mujica: drawing_toolbar tool", "tool", t)
			d.changed()
			bar.SetChanged()
		}
	}
	off := core.Disabled(bar)
	digits := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6}
	for t := ToolSelect; t <= ToolText; t++ {
		ui.Shortcut(ui.Alt, digits[t], func() {
			if !off() {
				pick(t)
			}
		})
	}
	return bar.Children(func() {
		for t := ToolSelect; t <= ToolText; t++ {
			name := fmt.Sprintf("%s (Alt+%d)", core.Msg(fmt.Sprintf("drawing_toolbar.tool%d", t)), t+1)
			on := func() bool { rev.Get(); return d.Tool == t }
			b := ui.ButtonBase().Label(name).Tooltip(name).Disabled(locked).OnClick(func() { pick(t) })
			b.Style(s.Size(s.Px(theme.MinHitSize+4), s.Px(theme.MinHitSize+4)), s.Radius(theme.ControlRadius), s.Dynamic(func() s.Attr {
				if on() {
					return s.Of(s.Background(k.Selection), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText))
				}
				return s.Hover(s.Background(k.SurfaceHover))
			}))
			fg := k.Text
			b.Draw(func(p *ui.Painter, r ui.Rect) { drawingToolGlyph(p, r, t, fg) })
			ui.Effect(func() {
				fg = k.Text
				if on() {
					fg = k.AccentText
				}
				b.Repaint()
			})
		}
		w, h := theme.BorderWidth, u*6
		if !opts.Horizontal {
			w, h = h, w
		}
		ui.Box().Style(s.Background(k.Border), s.Size(s.Px(w), s.Px(h))).Role(ui.RoleNone)
		lockWord, unlockWord := core.Msg("drawing_toolbar.lock"), core.Msg("drawing_toolbar.unlock")
		lockName := func() string {
			if locked() {
				return unlockWord
			}
			return lockWord
		}
		lock := core.IconAction(icons.Must("lock"), lockName, func() {
			d.Locked = !d.Locked
			d.Tool = ToolSelect
			slog.Debug("mujica: drawing_toolbar lock", "locked", d.Locked)
			d.changed()
			bar.SetChanged()
		}).Tooltip(lockName)
		lock.Style(s.Dynamic(func() s.Attr {
			if locked() {
				return s.Of(s.Background(k.Selection), s.TextColor(k.AccentText))
			}
			return s.Of()
		}))
		undo := core.Msg("drawing_toolbar.undo")
		core.IconAction(icons.Must("rotate-ccw"), undo, func() {
			if d.Undo() {
				bar.SetChanged()
			}
		}).Tooltip(undo).Disabled(func() bool { rev.Get(); return d.Locked || !d.CanUndo() })
		clear := core.Msg("drawing_toolbar.clear")
		core.IconAction(icons.Must("trash-2"), clear, func() {
			if d.Clear() {
				bar.SetChanged()
			}
		}).Tooltip(clear).Disabled(func() bool { rev.Get(); return d.Locked || len(d.Items) == 0 })
	})
}

// drawingToolGlyph draws a small picture of tool t in r.
func drawingToolGlyph(p *ui.Painter, r ui.Rect, t DrawingTool, col s.Color) {
	cx, cy := chartSnap(p, r.X+r.W/2), chartSnap(p, r.Y+r.H/2)
	h := float32(8)
	switch t {
	case ToolSelect:
		var path ui.Path
		path.MoveTo(cx-5, cy-7).LineTo(cx+5, cy+1).LineTo(cx, cy+1).LineTo(cx+3, cy+7).LineTo(cx+1, cy+8).LineTo(cx-2, cy+2).LineTo(cx-5, cy+5).Close()
		p.FillPath(&path, col)
	case ToolTrendLine:
		drawingStroke(p, cx-h, cy+h, cx+h, cy-h, 1.5, col)
		p.FillPath(internal.Diamond(cx-h, cy+h, 5), col)
		p.FillPath(internal.Diamond(cx+h, cy-h, 5), col)
	case ToolHorizontal:
		p.Line(cx-h, cy, cx+h, cy, 1.5, col)
		p.FillPath(internal.Diamond(cx, cy, 5), col)
	case ToolFibonacci:
		for i, f := range []float32{-1, -0.4, 0.2, 1} {
			w := []float32{1.5, 1, 1, 1.5}[i]
			p.Line(cx-h, cy+f*h, cx+h, cy+f*h, w, col)
		}
	case ToolRectangle:
		p.Border(ui.Rect{X: cx - h, Y: cy - h*0.7, W: 2 * h, H: 1.4 * h}, col, 1.5, 1)
	case ToolText:
		p.Line(cx-h*0.8, cy-h, cx+h*0.8, cy-h, 2, col)
		p.Line(cx, cy-h, cx, cy+h, 2, col)
	}
}
