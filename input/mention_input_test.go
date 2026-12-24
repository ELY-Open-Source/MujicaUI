package input

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mentionPeople = []MentionCandidate{{ID: "u1", Name: "Alice"}, {ID: "u2", Name: "Albert"}, {ID: "u3", Name: "Bob"}}

func mentionFind(q string) []MentionCandidate {
	var out []MentionCandidate
	for _, p := range mentionPeople {
		if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(q)) {
			out = append(out, p)
		}
	}
	return out
}

func TestMentionDocWholeTokens(t *testing.T) {
	d := mentionDoc{text: []rune("hi @al"), caret: 6, anchor: 6}
	at, q := d.query()
	if at != 3 || q != "al" {
		t.Fatalf("query %d %q", at, q)
	}
	d.choose(at, "u1", "Alice")
	d.insert("there")
	if string(d.text) != "hi @Alice there" || d.mentions[0] != (Mention{ID: "u1", Name: "Alice", Start: 3, End: 9}) {
		t.Fatalf("after choose: %q %+v", string(d.text), d.mentions)
	}
	d.moveTo(10, false)
	d.move(-1, false) // to the mention's end
	d.move(-1, false) // over the whole mention
	if d.caret != 3 {
		t.Fatalf("Left over a mention lands at %d", d.caret)
	}
	d.moveTo(9, false)
	d.erase(false)
	if string(d.text) != "hi  there" || len(d.mentions) != 0 || d.caret != 3 {
		t.Fatalf("Backspace after a mention: %q %+v %d", string(d.text), d.mentions, d.caret)
	}
	if at, _ := (&mentionDoc{text: []rune("a@b"), caret: 3, anchor: 3}).query(); at != -1 {
		t.Fatal("an email-like @ started a query")
	}
}

// mentionProbe is a shown MentionInput with what its caller holds and hears.
type mentionProbe struct {
	*ui.Tester
	c                *ui.Context
	v                *ui.Signal[string]
	ms               *ui.Signal[[]Mention]
	off              *ui.Signal[bool]
	in               ui.Element
	changes, submits int
}

func mentionTester(t *testing.T, text string, mentions ...Mention) *mentionProbe {
	t.Helper()
	p := &mentionProbe{v: ui.NewSignal(text), ms: ui.NewSignalFunc(mentions, nil), off: ui.NewSignal(false)}
	p.Tester = open(t, 500, 400, func() {
		p.c = ui.Current()
		ui.Column().Style(s.Width(400)).Children(func() {
			root, in := MentionInput(p.v, p.ms, MentionInputOptions{Candidates: mentionFind, Label: "Comment", OnSubmit: func() { p.submits++ }})
			root.Disabled(p.off).OnChange(func() { p.changes++ })
			p.in = in
		})
	})
	return p
}

// set gives the field another value from outside, as a handler of the app does.
func (p *mentionProbe) set(text string, mentions ...Mention) {
	p.c.Post(func() {
		p.v.Set(text)
		p.ms.Set(mentions)
	})
	p.Frame()
}

func TestMentionInputCandidatesKeyboard(t *testing.T) {
	p := mentionTester(t, "")
	p.Key(0, ui.KeyTab)
	p.Type("ping @al")
	if !p.HasText("@Alice") || !p.HasText("@Albert") || p.HasText("@Bob") {
		t.Fatalf("candidates %q", p.Texts())
	}
	p.Key(0, ui.KeyDown)
	p.Key(0, ui.KeyEnter)
	if v, ms := p.v.Peek(), p.ms.Peek(); v != "ping @Albert " || len(ms) != 1 || ms[0].ID != "u2" || ms[0].Start != 5 || ms[0].End != 12 {
		t.Fatalf("chose: %q %+v", v, ms)
	}
	if p.HasText("@Alice") {
		t.Fatal("popup stayed open")
	}
	if p.changes != 2 || p.submits != 0 {
		t.Fatalf("typing and choosing: %d changes, %d submits", p.changes, p.submits)
	}
	p.Type("ok")
	keys(p.Tester, ui.KeyBackspace, ui.KeyBackspace)
	p.Key(0, ui.KeyBackspace) // the space
	p.Key(0, ui.KeyBackspace) // the whole mention
	if p.v.Peek() != "ping " || len(p.ms.Peek()) != 0 {
		t.Fatalf("whole delete: %q %+v", p.v.Peek(), p.ms.Peek())
	}
	p.Command("undo")
	if p.v.Peek() != "ping @Albert" || len(p.ms.Peek()) != 1 {
		t.Fatalf("undo: %q %+v", p.v.Peek(), p.ms.Peek())
	}
	p.Command("redo")
	if p.v.Peek() != "ping " || len(p.ms.Peek()) != 0 {
		t.Fatalf("redo: %q %+v", p.v.Peek(), p.ms.Peek())
	}
	p.Command("undo")
	p.Type(" @b")
	if !p.HasText("@Bob") {
		t.Fatalf("no candidates for b: %q", p.Texts())
	}
	p.Key(0, ui.KeyEscape)
	if p.HasText("@Bob") {
		t.Fatal("Escape did not close the candidates")
	}
	p.Key(0, ui.KeyEnter)
	if p.submits != 1 {
		t.Fatalf("Enter without candidates: %d submits", p.submits)
	}
}

func TestMentionInputClickCompositionDisabled(t *testing.T) {
	p := mentionTester(t, "")
	p.Key(0, ui.KeyTab)
	p.Type("@b")
	must(t, p.Click("Bob"))
	if v, ms := p.v.Peek(), p.ms.Peek(); v != "@Bob " || !slices.Equal(ms, []Mention{{ID: "u3", Name: "Bob", Start: 0, End: 4}}) {
		t.Fatalf("click: %q %+v", v, ms)
	}
	if !p.Focused("Comment") {
		t.Fatal("a click on a candidate took the focus")
	}
	p.Compose("你", 1)
	if p.v.Peek() != "@Bob " {
		t.Fatalf("composition committed early: %q", p.v.Peek())
	}
	p.Type("你好")
	if p.v.Peek() != "@Bob 你好" {
		t.Fatalf("commit: %q", p.v.Peek())
	}
	before := p.changes
	p.off.Set(true)
	p.Frame()
	p.Type("x")
	p.Key(0, ui.KeyBackspace)
	if p.v.Peek() != "@Bob 你好" || p.changes != before {
		t.Fatalf("disabled edit: %q", p.v.Peek())
	}
}

func TestMentionInputClipboard(t *testing.T) {
	p := mentionTester(t, "hi @Bob", Mention{ID: "u3", Name: "Bob", Start: 3, End: 7})
	p.Key(0, ui.KeyTab)
	p.Key(ui.Shift, ui.KeyLeft)
	p.Command("copy")
	if got := p.Clipboard(); got != "@Bob" {
		t.Fatalf("copied %q, want the whole mention", got)
	}
	p.Command("cut")
	if p.v.Peek() != "hi " || len(p.ms.Peek()) != 0 || p.changes != 1 {
		t.Fatalf("cut: %q %+v, %d changes", p.v.Peek(), p.ms.Peek(), p.changes)
	}
	p.Command("paste")
	if p.v.Peek() != "hi @Bob" || len(p.ms.Peek()) != 0 || p.changes != 2 {
		t.Fatalf("paste: %q %+v, %d changes", p.v.Peek(), p.ms.Peek(), p.changes)
	}
	p.Command("selectAll")
	p.Type("x")
	if p.v.Peek() != "x" || p.changes != 3 {
		t.Fatalf("typing over all: %q, %d changes", p.v.Peek(), p.changes)
	}
}

func TestMentionInputPointer(t *testing.T) {
	p := mentionTester(t, "hi @Bob you", Mention{ID: "u3", Name: "Bob", Start: 3, End: 7})
	b := p.in.LayoutBounds()
	at := func(x float32) ui.Point { return ui.Point{X: b.X + x, Y: b.Y + b.H/2} }
	p.ClickAt(at(0))
	if !p.Focused("Comment") {
		t.Fatal("a click does not focus the field")
	}
	p.Type("A")
	if p.v.Peek() != "Ahi @Bob you" {
		t.Fatalf("typed at a click on the start: %q", p.v.Peek())
	}
	// Inside the mention the caret goes to its end.
	w := p.c.ShapeText("Ahi @B", s.FontSize(14), 0).Width
	p.ClickAt(at(w))
	p.Type("!")
	if p.v.Peek() != "Ahi @Bob! you" || p.ms.Peek()[0].Start != 4 {
		t.Fatalf("typed at a click on the mention: %q %+v", p.v.Peek(), p.ms.Peek())
	}
	p.Press(at(0), 0)
	p.MoveTo(at(b.W - 1))
	p.Release(at(b.W - 1))
	p.Key(0, ui.KeyDelete)
	if p.v.Peek() != "" || len(p.ms.Peek()) != 0 || p.changes != 3 {
		t.Fatalf("a drag over all, then Delete: %q %+v, %d changes", p.v.Peek(), p.ms.Peek(), p.changes)
	}
}

func TestMentionInputFollowsFromOutside(t *testing.T) {
	p := mentionTester(t, "")
	empty := picture(t, p.Tester)
	p.set("see @Bob", Mention{ID: "u3", Name: "Bob", Start: 4, End: 8})
	if bytes.Equal(empty, picture(t, p.Tester)) {
		t.Fatal("an outside value does not show")
	}
	if p.changes != 0 {
		t.Fatalf("an outside value counted as %d edits", p.changes)
	}
	p.Key(0, ui.KeyTab)
	p.Key(0, ui.KeyBackspace)
	if p.v.Peek() != "see " || p.changes != 1 {
		t.Fatalf("Backspace after an outside value: %q, %d changes", p.v.Peek(), p.changes)
	}
	p.set("new")
	p.Command("undo")
	if p.v.Peek() != "new" {
		t.Fatalf("undo went past an outside value: %q", p.v.Peek())
	}
}

func TestMentionInputRejectsBadMentions(t *testing.T) {
	const want = "mujica: MentionInput mention {ID:u3 Name:Bob Start:3 End:6} does not match its text"
	bad := Mention{ID: "u3", Name: "Bob", Start: 3, End: 6}
	panics(t, want, func() {
		MentionInput(ui.NewSignal("hi Bob"), ui.NewSignalFunc([]Mention{bad}, nil), MentionInputOptions{Candidates: mentionFind})
	})
	p := mentionTester(t, "hi Bob")
	panicsLater(t, p.Tester, want, func() { p.ms.Set([]Mention{bad}) })
	panics(t, "mujica: MentionInput needs a value, mentions and Candidates", func() {
		MentionInput(ui.NewSignal(""), ui.NewSignalFunc[[]Mention](nil, nil), MentionInputOptions{})
	})
	tt := open(t, 300, 200, func() {
		MentionInput(ui.NewSignal(""), ui.NewSignalFunc[[]Mention](nil, nil), MentionInputOptions{Label: "Comment",
			Candidates: func(string) []MentionCandidate { return []MentionCandidate{{"u1", "Alice"}, {"u1", "Bob"}} }})
	})
	tt.Key(0, ui.KeyTab)
	panicsLater(t, tt, `mujica: MentionInput "Comment" duplicate key u1 (keys must be unique)`, func() { tt.Type("@") })
}

func TestMentionInputSnapshot(t *testing.T) {
	v := ui.NewSignal("thanks @Alice, see @Bob")
	ms := ui.NewSignalFunc([]Mention{{ID: "u1", Name: "Alice", Start: 7, End: 13}, {ID: "u3", Name: "Bob", Start: 19, End: 23}}, nil)
	e, none := ui.NewSignal(""), ui.NewSignalFunc[[]Mention](nil, nil)
	snapshot(t, "mention_input", 420, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			MentionInput(v, ms, MentionInputOptions{Candidates: mentionFind})
			MentionInput(e, none, MentionInputOptions{Candidates: mentionFind, Placeholder: "Write a comment…"})
		})
	})
}

func TestMentionInputHoverMovesNothing(t *testing.T) {
	p := mentionTester(t, "abc")
	keys(p.Tester, ui.KeyTab, ui.KeyHome)
	b := p.in.LayoutBounds()
	p.MoveTo(ui.Point{X: b.X + 10, Y: b.Y + b.H/2})
	p.MoveTo(ui.Point{X: b.X + 60, Y: b.Y + b.H/2})
	p.Type("!")
	if p.v.Peek() != "!abc" {
		t.Fatalf("a hover moved the caret or selected: %q", p.v.Peek())
	}
}
