package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PinInputOptions configure a PinInput. Length is 6 when zero.
type PinInputOptions struct {
	Length int
	// Label names the input; empty uses the built-in "Verification code".
	Label string
	// Invalid follows and draws the cells in the danger color.
	Invalid func() bool
	// OnComplete runs as the user fills the last cell.
	OnComplete func()
}

// pinInput takes what is typed into a PinInput; it is its ui.TextClient.
type pinInput struct {
	c       *ui.Context
	value   *ui.Signal[string]
	compose *ui.Signal[string]
	n       int
	full    func()
	root    ui.Element
	cells   []ui.Element
}

// active is the cell the next digit goes to, or the last one.
func (p *pinInput) active(value string) int { return min(len(value), p.n-1) }

// put makes the digits of text the value.
func (p *pinInput) put(text string) {
	var b strings.Builder
	for _, r := range text {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	next, was := b.String(), p.value.Peek()
	if len(next) > p.n {
		next = next[:p.n]
	}
	if next == was {
		return
	}
	p.value.Set(next)
	p.root.SetChanged()
	if len(next) == p.n && len(was) < p.n {
		slog.Debug("mujica: pin input completed", "length", p.n)
		if p.full != nil {
			p.full()
		}
	}
}

func (p *pinInput) paste() { p.put(p.c.Clipboard().Text()) }

// key takes Backspace and the paste shortcut.
func (p *pinInput) key(ev ui.KeyEvent) bool {
	switch {
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyV:
		p.paste()
	case ev.Mods == 0 && ev.Key == ui.KeyBackspace:
		if v := p.value.Peek(); v != "" {
			p.put(v[:len(v)-1])
		}
	default:
		return false
	}
	return true
}

func (p *pinInput) InsertText(text string, _ bool, _, _ int) {
	p.compose.Set("")
	p.put(p.value.Peek() + text)
}

func (p *pinInput) Compose(text string, _ int, _ bool, _, _ int) { p.compose.Set(text) }

func (p *pinInput) EndComposition() { p.compose.Set("") }

// TextInputState puts an input method's candidates below the active cell.
func (p *pinInput) TextInputState() ui.TextInputState {
	return ui.TextInputState{Caret: p.cells[p.active(p.value.Peek())].Bounds()}
}

// Command takes Paste of the Edit menu.
func (p *pinInput) Command(name string, run bool) bool {
	if name != "paste" {
		return false
	}
	if run {
		p.paste()
	}
	return true
}

// PinInput edits a fixed-length digit code, one cell per digit, keeping leading zeros.
func PinInput(value *ui.Signal[string], opts PinInputOptions) ui.Element {
	if value == nil {
		panic(titled("PinInput", opts.Label) + " requires non-nil value signal")
	}
	n := cmp.Or(opts.Length, 6)
	ui.Effect(func() {
		if v := value.Get(); len(v) > n || strings.Trim(v, "0123456789") != "" {
			panic(fmt.Sprintf("mujica: PinInput value %q does not fit %d digits", v, n))
		}
	})
	filled := core.Msg("pin_input.filled")
	p := &pinInput{c: ui.Current(), value: value, compose: ui.NewSignal(""), n: n, full: opts.OnComplete, cells: make([]ui.Element, n)}
	p.root = ui.Row().Role(ui.RoleTextField).Label(cmp.Or(opts.Label, core.Msg("pin_input.label"))).
		Description(func() string { return fmt.Sprintf(filled, len(value.Get()), n) }).
		TextClient(p).OnKey(p.key).FocusRing(false).Style(s.Gap(core.Density().Unit()*2), s.NoShrink(true))
	return p.root.Children(func() {
		for i := range n {
			p.cells[i] = p.cell(i, optional(opts.Invalid))
		}
	})
}

// cell shows digit i, and the focus, the caret and what is composed while it is the active one.
func (p *pinInput) cell(i int, invalid func() bool) ui.Element {
	k, d := core.Tokens(), core.Density()
	size := s.Length(d.ControlHeight() + d.Unit()*2)
	font := s.Of(s.FontSize(core.FontSize(theme.H3Size)), s.SingleLine(true))
	active := func() bool { return p.root.Focused() && p.active(p.value.Get()) == i }
	composing := func() bool { return active() && p.compose.Get() != "" }
	cell := ui.Box().Role(ui.RoleNone).Style(s.Size(size, size), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(func() s.Color {
			switch {
			case invalid():
				return k.Danger
			case active():
				return k.Focus
			}
			return k.ControlBorder
		}))
	cell.Children(func() {
		ui.Show(composing, func() {
			ui.Text(p.compose).Style(font, s.Underline(true))
		}, func() {
			ui.Text(func() string {
				if v := p.value.Get(); i < len(v) {
					return v[i : i+1]
				}
				return ""
			}).Style(font, s.FontFeatures("tnum"))
		})
	})
	cell.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if !ui.Untrack(active) {
			return
		}
		pt.FocusRing(r, theme.ControlRadius)
		if len(p.value.Peek()) < p.n && p.compose.Peek() == "" {
			h := r.H * 0.4
			pt.Fill(ui.Rect{X: r.X + r.W/2 - 0.5, Y: r.Y + (r.H-h)/2, W: 1, H: h}, k.Text, 0)
		}
	})
	ui.Effect(func() {
		active()
		composing()
		p.value.Get()
		cell.Repaint()
	})
	return cell
}
