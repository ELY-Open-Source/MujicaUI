package input

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MentionCandidate is someone a MentionInput may mention.
type MentionCandidate struct {
	ID, Name string
}

// MentionInputOptions configure a MentionInput.
type MentionInputOptions struct {
	// Candidates is required: it returns matches for the text after "@", called when that text changes.
	Candidates  func(query string) []MentionCandidate
	Placeholder string
	Label       string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter while no candidates show.
	OnSubmit func()
}

// mentionInput is one field's document, history and popup; rev tells what reads it that it changed.
type mentionInput struct {
	c          *ui.Context
	root, in   ui.Element
	value      *ui.Signal[string]
	mentions   *ui.Signal[[]Mention]
	opts       MentionInputOptions
	rev        *ui.Signal[int]
	doc        mentionDoc
	undo, redo []mentionDoc
	compose    string
	query      string
	at, pick   int
	found      []MentionCandidate
	dismissed  bool
	offset     float32
}

// mentionValue is the value with its mentions, which belong together.
type mentionValue struct {
	text     string
	mentions []Mention
}

// MentionInput edits value with "@" mentions kept in mentions; a mention is deleted and stepped over whole. Set both signals in one handler; in is the field inside root.
func MentionInput(value *ui.Signal[string], mentions *ui.Signal[[]Mention], opts MentionInputOptions) (root, in ui.Element) {
	if value == nil || mentions == nil || opts.Candidates == nil {
		panic("mujica: MentionInput needs a value, mentions and Candidates")
	}
	return textInputFrame(textInputLook{err: opts.Error}, func(root, frame ui.Element) ui.Element {
		m := &mentionInput{c: ui.Current(), root: root, value: value, mentions: mentions, opts: opts, rev: ui.NewSignal(0), at: -1}
		m.in = ui.Box().Role(ui.RoleTextField).Label(opts.Label).TextClient(m).OnKey(m.key).OnPointer(m.pointer).Draw(m.draw)
		m.in.Style(s.Grow(1), s.MinWidth(core.Density().Unit()*20), s.MinHeight(m.layout("@").Height), s.Overflow(s.Clip), s.Cursor(s.CursorText))
		ui.WatchFunc(m.read, func(now, _ mentionValue) {
			if m.rev.Peek() == 0 || now.text != string(m.doc.text) || !slices.Equal(now.mentions, m.doc.mentions) {
				// Set from outside: start over at the end.
				text := []rune(now.text)
				m.doc = mentionDoc{text: text, mentions: slices.Clone(now.mentions), caret: len(text), anchor: len(text)}
				m.undo, m.redo = nil, nil
				m.refresh()
			}
		}, nil)
		ui.Effect(func() {
			m.rev.Get()
			m.in.Focused()
			m.in.Repaint()
		})
		ui.Show(m.open, func() {
			ui.AttachTo(frame, ui.Placement{Offset: 4}, func(panel ui.Element) { m.popup(panel, frame.LayoutBounds().W) })
		})
		return m.in
	})
}

// read returns what the signals hold, and panics on mentions that do not match the text.
func (m *mentionInput) read() mentionValue {
	now := mentionValue{m.value.Get(), m.mentions.Get()}
	text := []rune(now.text)
	for _, at := range now.mentions {
		if at.Start < 0 || at.End > len(text) || at.Start >= at.End || string(text[at.Start:at.End]) != "@"+at.Name {
			panic(fmt.Sprintf("mujica: MentionInput mention %+v does not match its text", at))
		}
	}
	return now
}

// refresh shows what changed, with new candidates when the "@" text did.
func (m *mentionInput) refresh() {
	if at, q := m.doc.query(); at != m.at || q != m.query {
		m.at, m.query, m.pick, m.dismissed = at, q, 0, false
		m.found = nil
		if at >= 0 {
			m.found = m.opts.Candidates(q)
		}
	}
	m.rev.Update(func(n int) int { return n + 1 })
}

// open reports whether the candidates show, and follows.
func (m *mentionInput) open() bool {
	m.rev.Get()
	return m.in.Focused() && m.at >= 0 && !m.dismissed && len(m.found) > 0
}

// edit runs f on the document as the user's edit, which undo takes back.
func (m *mentionInput) edit(f func()) {
	m.undo = append(m.undo, m.doc.clone())
	m.redo = nil
	f()
	m.commit()
}

// commit gives the document to the caller.
func (m *mentionInput) commit() {
	text, mentions := string(m.doc.text), slices.Clone(m.doc.mentions)
	changed := text != m.value.Peek() || !slices.Equal(mentions, m.mentions.Peek())
	m.refresh()
	if changed {
		m.value.Set(text)
		m.mentions.Set(mentions)
		slog.Debug("mujica: mention_input change", "mentions", len(mentions))
		m.root.SetChanged()
	}
}

// choose puts the candidate in place of the "@" text.
func (m *mentionInput) choose(who MentionCandidate) {
	m.edit(func() { m.doc.choose(m.at, who.ID, who.Name) })
	slog.Debug("mujica: mention_input mention", "id", who.ID)
}

// InsertText types text over the selection.
func (m *mentionInput) InsertText(text string, _ bool, _, _ int) {
	m.compose = ""
	m.edit(func() { m.doc.insert(text) })
}

// Compose shows what an input method composes at the caret.
func (m *mentionInput) Compose(text string, _ int, _ bool, _, _ int) {
	m.compose = text
	m.refresh()
}

// EndComposition drops what is composed.
func (m *mentionInput) EndComposition() { m.Compose("", 0, false, 0, 0) }

// TextInputState puts an input method's candidates at the caret.
func (m *mentionInput) TextInputState() ui.TextInputState {
	r := m.in.LayoutBounds()
	l := m.layout(string(m.doc.text))
	x := m.scroll(l, r.W)
	return ui.TextInputState{Caret: ui.Rect{X: r.X + x - m.offset, Y: r.Y + (r.H-l.Height)/2, W: 1, H: l.Height}}
}

// Command takes the Edit menu's commands.
func (m *mentionInput) Command(name string, run bool) bool {
	if !slices.Contains([]string{"copy", "cut", "paste", "selectAll", "delete", "undo", "redo"}, name) {
		return false
	}
	if !run {
		return true
	}
	a, b := m.doc.span()
	switch name {
	case "copy", "cut":
		m.c.WriteClipboard(string(m.doc.text[a:b]))
		if name == "cut" && a != b {
			m.edit(func() { m.doc.erase(false) })
		}
	case "paste":
		m.edit(func() { m.doc.insert(m.c.Clipboard().Text()) })
	case "selectAll":
		m.doc.anchor, m.doc.caret = 0, len(m.doc.text)
		m.refresh()
	case "delete":
		m.edit(func() { m.doc.erase(true) })
	case "undo", "redo":
		from, to := &m.undo, &m.redo
		if name == "redo" {
			from, to = to, from
		}
		if n := len(*from); n > 0 {
			*to = append(*to, m.doc.clone())
			m.doc, *from = (*from)[n-1], (*from)[:n-1]
			m.commit()
		}
	}
	return true
}

func (m *mentionInput) pointer(ev ui.PointerEvent) {
	switch {
	case ev.Kind == ui.PointerPress, ev.Kind == ui.PointerMove && ev.Button == 0:
	default:
		return
	}
	at := m.layout(string(m.doc.text)).IndexAt(ev.X+m.offset, 0)
	for _, in := range m.doc.mentions {
		if at > in.Start && at < in.End {
			at = in.End
		}
	}
	m.doc.moveTo(at, ev.Kind == ui.PointerMove || ev.Mods&ui.Shift != 0)
	m.refresh()
}

// key handles editing and popup keys; others go on to Tab and shortcuts.
func (m *mentionInput) key(ev ui.KeyEvent) bool {
	if m.compose != "" {
		return false
	}
	if m.open() {
		n := len(m.found)
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp:
			by := 1
			if ev.Key == ui.KeyUp {
				by = n - 1
			}
			m.pick = (m.pick + by) % n
			m.refresh()
			return true
		case ui.KeyEnter, ui.KeyTab:
			m.choose(m.found[m.pick])
			return true
		case ui.KeyEscape:
			m.dismissed = true
			m.refresh()
			return true
		}
	}
	extend, end := ev.Mods&ui.Shift != 0, len(m.doc.text)
	switch ev.Key {
	case ui.KeyBackspace, ui.KeyDelete:
		forward := ev.Key == ui.KeyDelete
		if at := m.doc.caret; at == m.doc.anchor && (!forward && at == 0 || forward && at == end) {
			return true
		}
		m.edit(func() { m.doc.erase(forward) })
		return true
	case ui.KeyLeft:
		m.doc.move(-1, extend)
	case ui.KeyRight:
		m.doc.move(1, extend)
	case ui.KeyHome:
		m.doc.moveTo(0, extend)
	case ui.KeyEnd:
		m.doc.moveTo(end, extend)
	case ui.KeyEnter:
		if m.opts.OnSubmit != nil {
			m.opts.OnSubmit()
		}
		return true
	default:
		return false
	}
	m.refresh()
	return true
}

// layout shapes text as the field shows it.
func (m *mentionInput) layout(text string) *ui.TextLayout {
	return m.c.ShapeText(text, s.FontSize(core.FontSize(theme.BodySize)), 0)
}

// scroll keeps the caret in view of a field w wide and returns its place in the text.
func (m *mentionInput) scroll(l *ui.TextLayout, w float32) float32 {
	x, _, _ := l.Caret(m.doc.caret)
	if w > 0 {
		m.offset = max(0, min(m.offset, x), x-w+2)
	}
	return x
}

// draw paints the text with mention chips, the selection and the caret.
func (m *mentionInput) draw(p *ui.Painter, r ui.Rect) {
	k, l, focused := core.Resolved(), m.layout(string(m.doc.text)), m.in.Focused()
	x, h := m.scroll(l, r.W), m.layout("@").Height
	left, y := r.X-m.offset, r.Y+(r.H-h)/2
	fill := func(from, to int, pad float32, c s.Color, radius float32) {
		a, _, _ := l.Caret(from)
		b, _, _ := l.Caret(to)
		p.Fill(ui.Rect{X: left + a - pad, Y: y, W: b - a + 2*pad, H: h}, c, radius)
	}
	for _, at := range m.doc.mentions {
		fill(at.Start, at.End, 1, k.Selection, theme.ControlRadius)
	}
	if a, b := min(m.doc.caret, m.doc.anchor), max(m.doc.caret, m.doc.anchor); a != b && focused {
		fill(a, b, 0, k.Selection.Mix(k.AccentText, 0.25), 0)
	}
	p.RichText(left, y, 0, m.spans(k)...)
	if focused && m.compose == "" {
		p.Fill(ui.Rect{X: left + x, Y: y, W: 1, H: h}, k.Text, 0)
	}
}

// spans is the field's text: mentions in AccentText, a composition underlined.
func (m *mentionInput) spans(k theme.Tokens) []ui.Span {
	size := s.FontSize(core.FontSize(theme.BodySize))
	if len(m.doc.text) == 0 && m.compose == "" {
		return []ui.Span{{Text: m.opts.Placeholder, Style: s.Of(size, s.TextColor(k.TextMuted))}}
	}
	var spans []ui.Span
	at := 0
	seg := func(to int, fg s.Color) {
		if to > at {
			spans = append(spans, ui.Span{Text: string(m.doc.text[at:to]), Style: s.Of(size, s.TextColor(fg))})
			at = to
		}
	}
	composed := m.compose == ""
	compose := func() {
		seg(m.doc.caret, k.Text)
		spans = append(spans, ui.Span{Text: m.compose, Style: s.Of(size, s.TextColor(k.Text), s.Underline(true))})
		composed = true
	}
	for _, in := range m.doc.mentions {
		if !composed && m.doc.caret <= in.Start {
			compose()
		}
		seg(in.Start, k.Text)
		seg(in.End, k.AccentText)
	}
	if !composed {
		compose()
	}
	seg(len(m.doc.text), k.Text)
	return spans
}

// popup lists the candidates under the field, which keeps the focus; a click or Enter picks one.
func (m *mentionInput) popup(panel ui.Element, field float32) {
	k, d, window := core.Tokens(), core.Density(), m.c.Size()
	u := d.Unit()
	panel.Style(core.OverlayStyle(), s.Padding(u), s.Width(func() float32 { return min(max(field, 200), window.Get().Width-8) }),
		s.MaxHeight(func() float32 { return window.Get().Height / 2 })).Role(ui.RoleList).KeepFocus()
	found := func() []MentionCandidate {
		m.rev.Get()
		core.Unique(m.found, func(who MentionCandidate) string { return who.ID }, titled("MentionInput", m.opts.Label))
		return m.found
	}
	ui.ScrollView().Style(s.Shrink(1)).Children(func() {
		ui.For(found, func(who MentionCandidate) string { return who.ID }, func(who MentionCandidate) {
			picked := ui.NewMemo(func() bool {
				m.rev.Get()
				return m.pick < len(m.found) && m.found[m.pick].ID == who.ID
			})
			row := ui.Row().Role(ui.RoleListItem).Label(who.Name).Checked(picked).OnClick(func() { m.choose(who) })
			row.Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(k.SurfaceHover)), s.When(picked, s.Background(k.Selection), s.TextColor(k.AccentText), s.Hover(s.Background(k.Selection))))
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				if picked.Peek() {
					p.Fill(ui.Rect{X: r.X, Y: r.Y + 6, W: 2, H: r.H - 12}, k.AccentText, 0)
				}
			})
			ui.Effect(func() {
				picked.Get()
				row.Repaint()
			})
			row.Children(func() { ui.Text("@" + who.Name).Style(s.SingleLine(true)) })
		})
	})
}
