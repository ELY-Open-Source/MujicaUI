package code

import (
	"fmt"
	"log/slog"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MinimapView is the editor's first line and line count.
type MinimapView struct{ Top, Visible int }

// MinimapOptions configure a Minimap.
type MinimapOptions struct {
	// Language colors the strokes as CodeViewer does.
	Language string
	// Width is the map's width in DIPs; zero is 96.
	Width float32
}

// Line height and character width on the map.
const (
	minimapLine float32 = 2
	minimapChar float32 = 1
)

// Minimap draws code small and moves the visible frame.
func Minimap[V ui.ListValue[string]](lines V, view *ui.Signal[MinimapView], opts MinimapOptions) ui.Element {
	const negative = "mujica: Minimap width, Top and Visible must not be negative"
	read := core.List[string](lines)
	if read == nil {
		panic("mujica: Minimap requires non-nil lines")
	}
	if view == nil {
		panic("mujica: Minimap needs a view")
	}
	if opts.Width < 0 {
		panic(negative)
	}
	text := ui.NewMemoFunc(read, nil)
	at := ui.NewMemo(func() MinimapView {
		v := view.Get()
		if v.Visible < 0 || v.Top < 0 {
			panic(negative)
		}
		return v
	})
	k := core.Tokens()
	w := opts.Width
	if w == 0 {
		w = 96
	}
	msg := core.Msg("minimap.range")
	e := ui.Box().Style(s.Width(w), s.NoShrink(true), s.MinHeight(theme.MinHitSize*2), s.Overflow(s.Clip), s.Cursor(s.CursorPointer),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).
		Focusable().Label(core.Msg("minimap.label"))
	e.Description(func() string {
		n, v := len(text.Get()), at.Get()
		return fmt.Sprintf(msg, min(v.Top+1, n), min(v.Top+v.Visible, n), n)
	})
	move := func(top int) {
		v := view.Peek()
		top = max(0, min(top, len(text.Peek())-v.Visible))
		if top != v.Top {
			v.Top = top
			view.Set(v)
			e.SetChanged()
			slog.Debug("mujica: minimap move", "top", top)
		}
	}
	e.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		v := at.Peek()
		switch ev.Key {
		case ui.KeyDown:
			move(v.Top + 1)
		case ui.KeyUp:
			move(v.Top - 1)
		case ui.KeyPageDown:
			move(v.Top + max(v.Visible, 1))
		case ui.KeyPageUp:
			move(v.Top - max(v.Visible, 1))
		case ui.KeyHome:
			move(0)
		case ui.KeyEnd:
			move(len(text.Peek()))
		default:
			return false
		}
		return true
	})
	held := false
	e.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			held = true
		case ev.Kind == ui.PointerMove && held:
		default:
			if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
				held = false
			}
			return
		}
		v := at.Peek()
		offset := minimapOffset(len(text.Peek()), v, e.LayoutBounds().H)
		move(int((ev.Y+offset)/minimapLine) - v.Visible/2)
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		code, v := text.Peek(), at.Peek()
		n := len(code)
		p.Clip(r, theme.ControlRadius, func() {
			off := minimapOffset(n, v, r.H)
			first := int(off / minimapLine)
			for i := first; i < n && float32(i-first)*minimapLine < r.H+minimapLine; i++ {
				y := minimapSnap(p, r.Y+float32(i)*minimapLine-off)
				minimapStrokes(p, k, opts.Language, code[i], r.X+6, y, r.X+r.W-6)
			}
			fy := minimapSnap(p, r.Y+float32(v.Top)*minimapLine-off)
			frame := ui.Rect{X: r.X + 1, Y: fy, W: r.W - 2, H: max(minimapSnap(p, float32(v.Visible)*minimapLine), 4)}
			p.Fill(frame, k.Selection.Alpha(0.55), 0)
			p.Border(frame, k.AccentText, 1, 0)
		})
	})
	ui.Effect(func() {
		text.Get()
		at.Get()
		e.Repaint()
	})
	return e
}

// minimapSnap rounds v to the quarter-pixel grid of MyGo's path cache.
func minimapSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}

// minimapOffset scrolls a tall map with the view.
func minimapOffset(n int, v MinimapView, h float32) float32 {
	total := float32(n) * minimapLine
	if total <= h || n <= v.Visible {
		return 0
	}
	return float32(v.Top) / float32(n-v.Visible) * (total - h)
}

// minimapStrokes draws a line's tokens as short bars, skipping blanks.
func minimapStrokes(p *ui.Painter, k theme.Tokens, lang, line string, x0, y, x1 float32) {
	line = strings.ReplaceAll(line, "\t", "    ")
	toks, _ := internal.Highlight(lang, line, false)
	col := 0
	for _, t := range toks {
		runes := []rune(t.Text)
		start := -1
		for i, r := range append(runes, ' ') {
			if r != ' ' && start < 0 {
				start = i
			}
			if r == ' ' && start >= 0 {
				x := x0 + float32(col+start)*minimapChar
				if x < x1 {
					p.Fill(ui.Rect{X: x, Y: y, W: min(float32(i-start)*minimapChar, x1-x), H: minimapLine * 0.7}, CodeTokenColor(k, t.Kind).Alpha(0.75), 0)
				}
				start = -1
			}
		}
		col += len(runes)
	}
}
