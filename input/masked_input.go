package input

import (
	"log/slog"
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MaskedInputOptions configure a MaskedInput.
type MaskedInputOptions struct {
	// Mask is required and follows: 9 takes a digit, a a letter, * either; anything else shows as is.
	Mask  func() string
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter.
	OnSubmit func()
}

// maskedInputFits reports whether r may fill the mask slot m.
func maskedInputFits(m, r rune) bool {
	switch m {
	case '9':
		return unicode.IsDigit(r)
	case 'a':
		return unicode.IsLetter(r)
	case '*':
		return unicode.IsLetter(r) || unicode.IsDigit(r)
	}
	return false
}

func maskedInputSlot(m rune) bool { return m == '9' || m == 'a' || m == '*' }

// MaskFormat lays raw into mask; unfilled slots show as underscores.
func MaskFormat(mask, raw string) string {
	rs := []rune(raw)
	var b strings.Builder
	i := 0
	for _, m := range mask {
		switch {
		case !maskedInputSlot(m):
			b.WriteRune(m)
		case i < len(rs):
			b.WriteRune(rs[i])
			i++
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

// maskedInputAt is the mask index of slot n, or the mask's length past the last.
func maskedInputAt(mask []rune, n int) int {
	for i, m := range mask {
		if maskedInputSlot(m) {
			if n == 0 {
				return i
			}
			n--
		}
	}
	return len(mask)
}

// maskedInputSlots are the slots of mask, of which there must be one.
func maskedInputSlots(mask string) []rune {
	slots := slices.DeleteFunc([]rune(mask), func(m rune) bool { return !maskedInputSlot(m) })
	if len(slots) == 0 {
		panic("mujica: MaskedInput Mask has no slots")
	}
	return slots
}

// maskedInputHolds reports whether each of raw fits its slot; raw is no longer than slots.
func maskedInputHolds(slots, raw []rune) bool {
	for i, r := range raw {
		if !maskedInputFits(slots[i], r) {
			return false
		}
	}
	return true
}

// maskedInputView is the field's text, cut at the caret and at the end of what is filled.
type maskedInputView struct{ before, after, rest string }

// maskedInput is the editor of one MaskedInput.
type maskedInput struct {
	c     *ui.Context
	value *ui.Signal[string]
	mask  func() string
	// caret goes over the typed characters; compose is what an input method has not committed.
	caret      *ui.Signal[int]
	compose    *ui.Signal[string]
	submit     func()
	root, head ui.Element
}

// MaskedInput edits value, the characters typed into Mask's slots; an input method's composition commits only when done. in is the text field inside root, for focus.
func MaskedInput(value *ui.Signal[string], opts MaskedInputOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: MaskedInput needs a value")
	}
	m := &maskedInput{c: ui.Current(), value: value, mask: optional(opts.Mask), compose: ui.NewSignal(""),
		caret: ui.NewSignal(len([]rune(value.Peek()))), submit: opts.OnSubmit}
	ui.Watch(func() int { return len([]rune(value.Get())) }, func(n, _ int) { m.caret.Set(min(m.caret.Peek(), n)) })
	return textInputFrame(textInputLook{err: opts.Error}, func(root, _ ui.Element) ui.Element {
		m.root = root
		return m.field(opts.Label)
	})
}

// view checks the value against the mask and lays it out.
func (m *maskedInput) view() maskedInputView {
	mask, raw := m.mask(), []rune(m.value.Get())
	slots := maskedInputSlots(mask)
	if len(raw) > len(slots) {
		panic("mujica: MaskedInput value is longer than its Mask")
	}
	if !maskedInputHolds(slots, raw) {
		panic("mujica: MaskedInput value does not fit its Mask")
	}
	all, shown := []rune(mask), []rune(MaskFormat(mask, string(raw)))
	at, filled := maskedInputAt(all, min(m.caret.Get(), len(raw))), maskedInputAt(all, len(raw))
	return maskedInputView{string(shown[:at]), string(shown[at:max(at, filled)]), string(shown[max(at, filled):])}
}

func (m *maskedInput) field(label string) ui.Element {
	view := ui.NewMemo(m.view)
	in := ui.Row().Role(ui.RoleTextField).Label(label).
		Description(func() string { return MaskFormat(m.mask(), m.value.Get()) }).TextClient(m).OnKey(m.key)
	in.Style(s.Grow(1), s.Cursor(s.CursorText)).Children(func() {
		ink := s.Of(s.TextColor(s.Palette.Text), s.FontSize(core.FontSize(theme.BodySize)), s.SingleLine(true))
		m.head = ui.Text(func() string { return view.Get().before }).PreserveSpaces().Style(ink)
		ui.Text(m.compose).Style(ink, s.Underline(true))
		ui.Text(func() string { return view.Get().after }).PreserveSpaces().Style(ink)
		ui.Text(func() string { return view.Get().rest }).Style(ink, s.TextColor(s.Palette.TextMuted))
	})
	in.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if in.Focused() && m.compose.Peek() == "" {
			head := m.head.LayoutBounds()
			p.Fill(ui.Rect{X: r.X + head.W, Y: r.Y + (r.H-head.H)/2, W: 1, H: head.H}, s.Palette.Text, 0)
		}
	})
	ui.Effect(func() {
		view.Get()
		m.compose.Get()
		in.Repaint()
	})
	return in
}

// insert types what fits of text at the caret.
func (m *maskedInput) insert(text string) {
	slots, raw, at := maskedInputSlots(m.mask()), []rune(m.value.Peek()), m.caret.Peek()
	n := len(raw)
	for _, ch := range text {
		if next := slices.Insert(slices.Clone(raw), at, ch); len(raw) < len(slots) && maskedInputHolds(slots, next) {
			raw = next
			at++
		}
	}
	if len(raw) != n {
		m.edit(slots, raw, at)
	}
}

// remove takes out the character at i, unless a later one would come to a slot of another kind.
func (m *maskedInput) remove(i int) {
	slots, raw := maskedInputSlots(m.mask()), []rune(m.value.Peek())
	if i < 0 || i >= len(raw) {
		return
	}
	if raw = slices.Delete(raw, i, i+1); maskedInputHolds(slots, raw) {
		m.edit(slots, raw, i)
	}
}

func (m *maskedInput) edit(slots, raw []rune, caret int) {
	m.caret.Set(caret)
	m.value.Set(string(raw))
	slog.Debug("mujica: masked_input change", "filled", len(raw), "slots", len(slots))
	m.root.SetChanged()
}

func (m *maskedInput) key(ev ui.KeyEvent) bool {
	if m.compose.Peek() != "" {
		return false // the input method owns the keys while composing
	}
	at, end := m.caret.Peek(), len([]rune(m.value.Peek()))
	switch ev.Key {
	case ui.KeyBackspace:
		m.remove(at - 1)
	case ui.KeyDelete:
		m.remove(at)
	case ui.KeyLeft:
		m.caret.Set(max(0, at-1))
	case ui.KeyRight:
		m.caret.Set(min(end, at+1))
	case ui.KeyHome:
		m.caret.Set(0)
	case ui.KeyEnd:
		m.caret.Set(end)
	case ui.KeyEnter:
		if m.submit != nil {
			m.submit()
		}
	default:
		return false
	}
	return true
}

// InsertText takes typed text, an input method's too.
func (m *maskedInput) InsertText(text string, _ bool, _, _ int) {
	m.compose.Set("")
	m.insert(text)
}

// Compose shows what an input method has not committed.
func (m *maskedInput) Compose(text string, _ int, _ bool, _, _ int) { m.compose.Set(text) }

// EndComposition drops it as the field loses the focus.
func (m *maskedInput) EndComposition() { m.compose.Set("") }

// TextInputState puts an input method's candidates at the caret.
func (m *maskedInput) TextInputState() ui.TextInputState {
	r := m.head.Bounds()
	return ui.TextInputState{Caret: ui.Rect{X: r.X + r.W, Y: r.Y, W: 1, H: r.H}}
}

// Command takes the Edit menu's copy and paste.
func (m *maskedInput) Command(name string, run bool) bool {
	switch {
	case name != "paste" && name != "copy":
		return false
	case !run:
	case name == "paste":
		m.insert(m.c.Clipboard().Text())
	default:
		m.c.WriteClipboard(m.value.Peek())
	}
	return true
}
