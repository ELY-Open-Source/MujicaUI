package code

import (
	"log/slog"
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TerminalOptions configure a Terminal.
type TerminalOptions struct {
	// Input receives what the user types, encoded for the PTY.
	Input func(data string)
	// Resized reports a new grid size for the PTY.
	Resized func(cols, rows int)
	// Scrollback caps lines kept above; zero keeps 1000.
	Scrollback int
	Label      string
}

// terminalPad is the space around the grid in DIPs.
const terminalPad float32 = 6

// terminalCtrl maps letter keys to their Ctrl codes.
var terminalCtrl = map[ui.Key]byte{ui.KeyA: 1, ui.KeyB: 2, ui.KeyC: 3, ui.KeyD: 4, ui.KeyE: 5, ui.KeyF: 6, ui.KeyG: 7,
	ui.KeyH: 8, ui.KeyI: 9, ui.KeyJ: 10, ui.KeyK: 11, ui.KeyL: 12, ui.KeyM: 13, ui.KeyN: 14, ui.KeyO: 15, ui.KeyP: 16,
	ui.KeyQ: 17, ui.KeyR: 18, ui.KeyS: 19, ui.KeyT: 20, ui.KeyU: 21, ui.KeyV: 22, ui.KeyW: 23, ui.KeyX: 24, ui.KeyY: 25, ui.KeyZ: 26}

// terminalKeys are the sequences of keys that type no text.
var terminalKeys = map[ui.Key]string{ui.KeyEnter: "\r", ui.KeyBackspace: "\x7f", ui.KeyTab: "\t", ui.KeyEscape: "\x1b",
	ui.KeyUp: "\x1b[A", ui.KeyDown: "\x1b[B", ui.KeyRight: "\x1b[C", ui.KeyLeft: "\x1b[D", ui.KeyHome: "\x1b[H", ui.KeyEnd: "\x1b[F",
	ui.KeyDelete: "\x1b[3~", ui.KeyPageUp: "\x1b[5~", ui.KeyPageDown: "\x1b[6~"}

// terminalCell size and baseline for the code font.
func terminalMetrics(f ui.Font) (cw, ch, base float32) {
	m := f.Metrics()
	g := ui.Shape("M", f)
	cw = f.Size * 0.6
	if len(g) > 0 {
		cw = g[0].Advance
	}
	ch = float32(math.Ceil(float64((m.Ascent + m.Descent + m.LineGap) * 1.15)))
	return cw, ch, (ch-m.Ascent-m.Descent)/2 + m.Ascent
}

// terminalClient takes what the system types and composes for the terminal.
type terminalClient struct {
	s      *TerminalState
	send   func(string)
	cursor func() ui.Rect
}

func (t *terminalClient) TextForRange(ui.TextInputRange) (string, ui.TextInputRange) {
	return t.s.preedit, ui.TextInputRange{End: ui.UTF16Len(t.s.preedit)}
}

func (t *terminalClient) Selection() ui.TextInputSelection {
	n := ui.UTF16Len(t.s.preedit)
	return ui.TextInputSelection{Range: ui.TextInputRange{Start: n, End: n}}
}

func (t *terminalClient) MarkedRange() (ui.TextInputRange, bool) {
	return ui.TextInputRange{End: ui.UTF16Len(t.s.preedit)}, t.s.preedit != ""
}

func (t *terminalClient) ReplaceText(_ *ui.TextInputRange, text string) {
	t.compose("")
	if text != "" {
		t.send(text)
	}
}

func (t *terminalClient) SetMarkedText(_ *ui.TextInputRange, text string, _ ui.TextInputRange) {
	t.compose(text)
}

func (t *terminalClient) UnmarkText() { t.compose("") }

func (t *terminalClient) compose(text string) {
	if t.s.preedit != text {
		t.s.preedit = text
		t.s.changed()
	}
}

func (t *terminalClient) BoundsForRange(r ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	return t.cursor(), r, true
}

func (t *terminalClient) IndexForPoint(ui.Point) (int, bool) { return 0, false }

// Terminal draws a TerminalState and sends input to the PTY.
func Terminal(state *TerminalState, opts TerminalOptions) ui.Element {
	if state == nil {
		panic("mujica: Terminal needs a TerminalState")
	}
	if opts.Scrollback < 0 {
		panic("mujica: Terminal Scrollback is negative")
	}
	state.init()
	if opts.Scrollback > 0 {
		state.limit = opts.Scrollback
	}
	clipboard := ui.Current().Clipboard()
	k := core.Tokens()
	font := ui.Font{Family: theme.MonoFont, Size: core.FontSize(CodeSize)}
	cw, ch, base := terminalMetrics(font)
	label := opts.Label
	if label == "" {
		label = core.Msg("terminal.label")
	}
	send := func(data string) {
		state.offset, state.selOn, state.preedit = 0, false, ""
		state.changed()
		if opts.Input != nil {
			opts.Input(data)
		}
	}
	cursor := func() ui.Rect {
		return ui.Rect{X: terminalPad + float32(state.cx)*cw, Y: terminalPad + float32(state.cy+state.offset)*ch, W: cw, H: ch}
	}
	cell := func(x, y float32) TerminalPos {
		col := max(0, min(int((x-terminalPad)/cw), state.cols-1))
		row := max(0, min(int((y-terminalPad)/ch), state.rows-1))
		return TerminalPos{Line: len(state.back) - state.offset + row, Col: col}
	}
	e := ui.Box().Style(s.Cursor(s.CursorText), s.Overflow(s.Clip), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Radius(theme.ControlRadius), s.MinHeight(ch*4)).Label(label)
	e.TextInputClient(&terminalClient{state, send, cursor})
	e.OnKey(func(ev ui.KeyEvent) bool { return terminalKey(clipboard, state, ev, send) })
	var anchor TerminalPos
	down := false
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			down = true
			e.Focus()
			anchor = cell(ev.X, ev.Y)
			state.selOn = false
			state.changed()
		case ui.PointerMove:
			if down {
				state.Select(anchor, cell(ev.X, ev.Y))
			}
		case ui.PointerRelease, ui.PointerCancel:
			down = false
		}
	})
	e.OnScroll(func(ev ui.ScrollEvent) bool {
		state.scrolled -= ev.DY / ch
		n := int(state.scrolled)
		state.scrolled -= float32(n)
		state.ScrollBack(n)
		return true
	})
	// The grid follows the size the element was laid out at.
	size := e.Size()
	ui.Watch(func() [4]int {
		state.version.Get()
		b := size.Get()
		if b.Width <= 0 {
			return [4]int{}
		}
		cols, rows := max(int((b.Width-2*terminalPad)/cw), 1), max(int((b.Height-2*terminalPad)/ch), 1)
		return [4]int{cols, rows, state.cols, state.rows}
	}, func(v, _ [4]int) {
		if v == ([4]int{}) || v[0] == state.cols && v[1] == state.rows {
			return
		}
		state.Resize(v[0], v[1])
		slog.Debug("mujica: terminal resize", "cols", v[0], "rows", v[1])
		if opts.Resized != nil {
			opts.Resized(v[0], v[1])
		}
	})
	ui.Effect(func() {
		state.version.Get()
		state.marks.Get()
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		terminalPaint(p, r, state, k, font, cw, ch, base, e.Focused())
	})
	return e
}

// terminalKey encodes a key, handling copy, paste and scrollback.
func terminalKey(clip ui.Clipboard, s *TerminalState, ev ui.KeyEvent, send func(string)) bool {
	mod := ui.Super
	if runtime.GOOS != "darwin" {
		mod = ui.Ctrl | ui.Shift
	}
	switch {
	case ev.Mods == mod && ev.Key == ui.KeyC:
		if t := s.Selection(); t != "" {
			clip.SetText(t)
			slog.Debug("mujica: terminal copy", "runes", len([]rune(t)))
		}
		return true
	case ev.Mods == mod && ev.Key == ui.KeyV:
		if t := clip.Text(); t != "" {
			send(t)
		}
		return true
	case ev.Mods == ui.Shift && (ev.Key == ui.KeyPageUp || ev.Key == ui.KeyPageDown):
		n := s.rows - 1
		if ev.Key == ui.KeyPageDown {
			n = -n
		}
		s.ScrollBack(n)
		return true
	case ev.Mods == ui.Ctrl && terminalCtrl[ev.Key] != 0:
		send(string([]byte{terminalCtrl[ev.Key]}))
		return true
	}
	if seq, ok := terminalKeys[ev.Key]; ok && ev.Mods&^ui.Shift == 0 {
		if ev.Key == ui.KeyTab && ev.Mods == ui.Shift {
			seq = "\x1b[Z"
		}
		send(seq)
		return true
	}
	return false
}

// terminalPaint draws the visible rows, marks and cursor.
func terminalPaint(p *ui.Painter, r ui.Rect, st *TerminalState, k theme.Tokens, font ui.Font, cw, ch, base float32, focused bool) {
	ox, oy := r.X+terminalPad, r.Y+terminalPad
	top := len(st.back) - st.offset
	for row := range st.rows {
		li := top + row
		cells := st.line(li)
		y := oy + float32(row)*ch
		for col := 0; col < len(cells); {
			look := cells[col].st
			end := col + 1
			for end < len(cells) && cells[end].st == look {
				end++
			}
			fg, bg := codeAnsiColor(k, look.FG), codeAnsiColor(k, look.BG)
			// Theme colors have no channels of their own, so the kind tells a default.
			none := internal.AnsiColor{}.Kind
			hasBG := look.BG.Kind != none
			if look.FG.Kind == none {
				fg = k.Text
			}
			if look.Inverse {
				if !hasBG {
					bg = k.Surface
				}
				fg, bg, hasBG = bg, fg, true
			}
			if look.Dim {
				fg = fg.Alpha(0.6)
			}
			x0 := ox + float32(col)*cw
			if hasBG {
				p.Fill(ui.Rect{X: x0, Y: y, W: float32(end-col) * cw, H: ch}, bg, 0)
			}
			for i := col; i < end; i++ {
				if st.selected(TerminalPos{li, i}) {
					p.Fill(ui.Rect{X: ox + float32(i)*cw, Y: y, W: cw, H: ch}, k.Selection, 0)
				}
			}
			terminalRun(p, st, cells[col:end], look, font, x0, y+base, cw, fg)
			if look.Underline || look.Strike {
				ly := y + base + 2
				if look.Strike {
					ly = y + ch/2
				}
				internal.Rule(p, x0, x0+float32(end-col)*cw, ly, fg)
			}
			col = end
		}
		for mi, m := range st.matches {
			if m.pos.Line != li {
				continue
			}
			mr := ui.Rect{X: ox + float32(m.pos.Col)*cw, Y: y, W: float32(m.n) * cw, H: ch}
			internal.Rule(p, mr.X, mr.X+mr.W, y+ch-1, k.AccentText)
			if mi == st.current {
				p.Border(mr, k.AccentText, 1.5, 1)
			}
		}
	}
	if st.offset > 0 || st.cy >= st.rows {
		return
	}
	cr := ui.Rect{X: ox + float32(st.cx)*cw, Y: oy + float32(st.cy)*ch, W: cw, H: ch}
	if st.cx >= st.cols {
		cr.X = ox + float32(st.cols-1)*cw
	}
	if st.preedit != "" {
		g := terminalShape(st, st.preedit, font)
		p.Glyphs(g, cr.X, cr.Y+base, k.AccentText)
		internal.Rule(p, cr.X, cr.X+float32(len([]rune(st.preedit)))*cw, cr.Y+ch-1, k.AccentText)
		return
	}
	if !focused {
		p.Border(cr, k.AccentText, 1, 0)
		return
	}
	p.Fill(cr, k.AccentText, 0)
	if c := min(st.cx, st.cols-1); st.screen[st.cy][c].r > ' ' {
		p.Glyphs(terminalShape(st, string(st.screen[st.cy][c].r), font), cr.X, cr.Y+base, k.Surface)
	}
}

// terminalRun draws same-style cells, one glyph per cell.
func terminalRun(p *ui.Painter, state *TerminalState, cells []terminalCell, st internal.AnsiStyle, font ui.Font, x, y, cw float32, fg s.Color) {
	runes := make([]rune, len(cells))
	blank := true
	for i, cell := range cells {
		runes[i] = cell.r
		if cell.r == 0 {
			runes[i] = ' '
		} else if cell.r != ' ' {
			blank = false
		}
	}
	if blank {
		return
	}
	if st.Bold {
		font.Weight = 700
	}
	font.Italic = st.Italic
	p.Glyphs(terminalShape(state, string(runes), font), x, y, fg)
}

// terminalShape shapes text into cells, cached across frames.
func terminalShape(state *TerminalState, text string, f ui.Font) []ui.Glyph {
	key := string(rune(f.Weight)) + string(rune(int(f.Size*4))) + text
	if f.Italic {
		key = "i" + key
	}
	if g, ok := state.shaped[key]; ok {
		return g
	}
	if state.shaped == nil || len(state.shaped) > 4096 {
		state.shaped = map[string][]ui.Glyph{}
	}
	g := ui.Shape(text, f)
	cw := f.Size * 0.6
	if m := ui.Shape("M", ui.Font{Family: f.Family, Size: f.Size}); len(m) > 0 {
		cw = m[0].Advance
	}
	for i := range g {
		g[i].X = float32(g[i].Cluster) * cw
	}
	state.shaped[key] = g
	return g
}
