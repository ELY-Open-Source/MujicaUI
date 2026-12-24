package code

import (
	"fmt"
	"log/slog"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// hexPerRow is how many bytes a row shows.
const hexPerRow = 16

// HexViewerState is the cursor and selection anchor.
type HexViewerState struct {
	// Anchor is where a Shift selection started.
	Cursor, Anchor int
}

// Selection returns the selected byte range, start inclusive, end exclusive.
func (st HexViewerState) Selection() (start, end int) {
	return min(st.Cursor, st.Anchor), max(st.Cursor, st.Anchor) + 1
}

// HexViewer shows bytes as synced hex and ASCII columns.
func HexViewer[V ui.ListValue[byte]](data V, state *ui.Signal[HexViewerState]) ui.Element {
	read := core.List[byte](data)
	if read == nil {
		panic("mujica: HexViewer requires non-nil data")
	}
	if state == nil {
		panic("mujica: HexViewer needs a state")
	}
	bytes := ui.NewMemoFunc(read, nil)
	at := ui.NewMemo(func() HexViewerState {
		n, st := len(bytes.Get()), state.Get()
		if n > 0 && (st.Cursor < 0 || st.Cursor >= n || st.Anchor < 0 || st.Anchor >= n) {
			panic("mujica: HexViewer cursor outside the data")
		}
		return st
	})
	ui.Effect(func() { at.Get() })
	c := ui.Current()
	k := core.Tokens()
	d := core.Density()
	cw := codeTextWidth(strings.Repeat("0", hexPerRow*3)) / (hexPerRow * 3)
	frame := CodePanel().Focusable().Label(core.Msg("hex_viewer.label"))
	var list *ui.ListElement[int, int]
	move := func(to int, extend bool) {
		n, st := len(bytes.Peek()), state.Peek()
		if n == 0 {
			return
		}
		to = max(0, min(to, n-1))
		if to == st.Cursor && (extend || st.Anchor == to) {
			return
		}
		st.Cursor = to
		if !extend {
			st.Anchor = to
		}
		state.Set(st)
		list.Reveal(to/hexPerRow, 0, d.ControlHeight())
		frame.SetChanged()
		slog.Debug("mujica: hex_viewer select", "cursor", st.Cursor, "anchor", st.Anchor)
	}
	frame.OnKey(func(ev ui.KeyEvent) bool { return hexKey(c, ev, bytes.Peek(), state.Peek(), move) })
	frame.Description(func() string {
		a, b := at.Get().Selection()
		return fmt.Sprintf(core.Msg("hex_viewer.at"), at.Get().Cursor, b-a)
	})
	rows := func() []int { return codeIndexes((len(bytes.Get()) + hexPerRow - 1) / hexPerRow) }
	return frame.Children(func() {
		ui.Show(func() bool { return len(bytes.Get()) == 0 }, func() {
			CodeCaption(core.Msg("hex_viewer.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			list = ui.List(rows, func(r int) int { return r }, func(r int, _ ui.ListRow) {
				start := r * hexPerRow
				ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(cw*2), s.Align(s.Center)).Children(func() {
					CodeMono(fmt.Sprintf("%08x", start)).Style(s.TextColor(k.TextMuted), s.NoShrink(true))
					hexColumn(at, bytes, start, cw, true, move)
					hexColumn(at, bytes, start, cw, false, move)
				})
			})
			list.Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
		})
	})
}

// hexColumn draws a row's hex or ASCII with marks.
func hexColumn(at *ui.Memo[HexViewerState], bytes *ui.Memo[[]byte], start int, cw float32, hex bool, move func(int, bool)) {
	k := core.Tokens()
	step := cw
	if hex {
		step = 3 * cw
	}
	end := func(data []byte) int { return min(start+hexPerRow, len(data)) }
	text := func() string {
		var b strings.Builder
		data := bytes.Get()
		for i := start; i < end(data); i++ {
			if hex {
				fmt.Fprintf(&b, "%02x ", data[i])
			} else if data[i] >= 0x20 && data[i] < 0x7f {
				b.WriteByte(data[i])
			} else {
				b.WriteByte('.')
			}
		}
		return strings.TrimRight(b.String(), " ")
	}
	box := ui.Box().Style(s.NoShrink(true), s.Width(step*hexPerRow), s.Cursor(s.CursorText))
	// A hex mark covers the two digits.
	mark := step
	if hex {
		mark = 2 * cw
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		st, last := at.Peek(), end(bytes.Peek())
		lo, hi := st.Selection()
		for i := max(lo, start); i < min(hi, last); i++ {
			x := r.X + float32(i-start)*step
			p.Fill(ui.Rect{X: x - 1, Y: r.Y, W: mark + 2, H: r.H}, k.Selection, 2)
		}
		if st.Cursor >= start && st.Cursor < last {
			x := r.X + float32(st.Cursor-start)*step
			p.Border(ui.Rect{X: x - 1, Y: r.Y, W: mark + 2, H: r.H}, k.AccentText, 1.5, 2)
		}
	})
	ui.Effect(func() {
		at.Get()
		bytes.Get()
		box.Repaint()
	})
	var press ui.PointerEvent
	box.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			press = ev
		}
	})
	box.OnClick(func() {
		move(start+max(0, min(int(press.X/step), end(bytes.Peek())-start-1)), press.Mods&ui.Shift != 0)
	})
	box.Children(func() { CodeMono(text) })
}

// hexKey moves, extends and copies the selection.
func hexKey(c *ui.Context, ev ui.KeyEvent, data []byte, st HexViewerState, move func(int, bool)) bool {
	copyMods := ui.Cmd
	if runtime.GOOS != "darwin" {
		copyMods = ui.Ctrl
	}
	if len(data) == 0 {
		return false
	}
	if ev.Mods == copyMods && ev.Key == ui.KeyC {
		a, b := st.Selection()
		c.WriteClipboard(fmt.Sprintf("% x", data[a:b]))
		slog.Debug("mujica: hex_viewer copy", "bytes", b-a)
		return true
	}
	if ev.Mods != 0 && ev.Mods != ui.Shift {
		return false
	}
	to := st.Cursor
	switch ev.Key {
	case ui.KeyRight:
		to++
	case ui.KeyLeft:
		to--
	case ui.KeyDown:
		to += hexPerRow
	case ui.KeyUp:
		to -= hexPerRow
	case ui.KeyHome:
		to = to / hexPerRow * hexPerRow
	case ui.KeyEnd:
		to = to/hexPerRow*hexPerRow + hexPerRow - 1
	default:
		return false
	}
	move(to, ev.Mods == ui.Shift)
	return true
}
