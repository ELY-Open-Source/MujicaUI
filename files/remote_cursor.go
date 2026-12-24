package files

import (
	"fmt"
	"hash/fnv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RemoteCaret describes a collaborator's caret and selection offsets.
type RemoteCaret struct {
	ID, Name string
	// Offset and Anchor bound the selection, equal for a caret.
	Offset, Anchor int
}

// RemoteCursorOptions configure RemoteCursor.
type RemoteCursorOptions struct {
	// Caret maps text offsets into overlay-relative rectangles; required.
	Caret func(offset int) ui.Rect
	// Selection maps offset ranges into overlay-relative rectangles; optional.
	Selection func(from, to int) []ui.Rect
}

// RemoteCursor overlays collaborator carets, selections and names, which follow; input passes through. Place it filling the editor's box, after the editor.
func RemoteCursor[V ui.ListValue[RemoteCaret]](carets V, opts RemoteCursorOptions) ui.Element {
	if opts.Caret == nil {
		panic("mujica: RemoteCursor needs Caret")
	}
	read := core.List[RemoteCaret](carets)
	if read == nil {
		panic("mujica: RemoteCursor requires non-nil carets")
	}
	k := core.Tokens()
	all := ui.NewMemoFunc(func() []RemoteCaret {
		list := read()
		for _, rc := range list {
			if rc.ID == "" || rc.Offset < 0 || rc.Anchor < 0 {
				panic("mujica: RemoteCaret needs an ID and offsets not negative")
			}
		}
		core.Unique(list, func(rc RemoteCaret) string { return rc.ID }, "mujica: RemoteCursor")
		return list
	}, nil)
	ui.Effect(func() { all.Get() })
	size := core.FontSize(theme.CaptionSize)
	e := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Overflow(s.Clip)).PassThrough(true)
	label := core.Msg("remote_cursor.label")
	ui.Effect(func() {
		list := all.Get()
		if len(list) == 0 {
			e.Role(ui.RoleNone).Label("")
			return
		}
		names := make([]string, len(list))
		for i, rc := range list {
			names[i] = rc.Name
		}
		e.Role(ui.RoleStatus).Label(fmt.Sprintf(label, strings.Join(names, ", ")))
		e.Repaint()
	})
	return e.Draw(func(p *ui.Painter, r ui.Rect) {
		for _, rc := range all.Peek() {
			col := remoteColor(k, rc.ID)
			if opts.Selection != nil && rc.Anchor != rc.Offset {
				for _, b := range opts.Selection(min(rc.Anchor, rc.Offset), max(rc.Anchor, rc.Offset)) {
					p.Fill(remoteRect(p, ui.Rect{X: r.X + b.X, Y: r.Y + b.Y, W: b.W, H: b.H}), col.Alpha(0.22), 2)
				}
			}
			cb := opts.Caret(rc.Offset)
			x, y := r.X+cb.X, r.Y+cb.Y
			p.Fill(ui.Rect{X: x - 1, Y: y, W: 2, H: cb.H}, col, 0)
			// Keep the name flag inside the overlay.
			name := p.ShapeText(rc.Name, s.FontSize(size), 0)
			// A flag is a fifth taller than its line, as in v0.8.3.
			th := name.Height * 1.2
			flag := ui.Rect{X: x - 1, Y: y - th - 2, W: min(name.Width+8, r.W), H: th + 2}
			if flag.Y < r.Y {
				flag.Y = y + cb.H
			}
			flag.X = max(r.X, min(flag.X, r.X+r.W-flag.W))
			flag.Y = max(r.Y, min(flag.Y, r.Y+r.H-flag.H))
			flag = remoteRect(p, flag)
			p.Fill(flag, col, 2)
			p.Clip(flag, 2, func() { p.Text(name, flag.X+4, flag.Y+1, k.Surface) })
		}
	})
}

func remoteRect(p *ui.Painter, r ui.Rect) ui.Rect {
	x, y := r.X, r.Y
	return ui.Rect{X: x, Y: y, W: r.X + r.W - x, H: r.Y + r.H - y}
}

// remoteColor assigns a palette color by collaborator ID.
func remoteColor(k theme.Tokens, id string) s.Color {
	h := fnv.New32a()
	h.Write([]byte(id))
	pal := code.FlamegraphPalette(k)
	return pal[h.Sum32()%uint32(len(pal))]
}
