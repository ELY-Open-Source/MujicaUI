package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type findProbe struct {
	text     *ui.Signal[string]
	st       *ui.Signal[FindState]
	replaced int
	changes  int
}

func newFindProbe(text string, st FindState) *findProbe {
	return &findProbe{text: ui.NewSignal(text), st: ui.NewSignal(st)}
}

func (p *findProbe) open(t *testing.T, readOnly, disabled bool) *ui.Tester {
	t.Helper()
	return open(t, 640, 200, func() {
		FindWidget(p.text, p.st, FindWidgetOptions{ReadOnly: func() bool { return readOnly }, OnReplace: func(n int) { p.replaced += n }}).
			Disabled(disabled).OnChange(func() { p.changes++ })
	})
}

func (p *findProbe) matches() [][2]int { return p.st.Peek().Matches(p.text.Peek()) }

func (p *findProbe) query(q string) {
	st := p.st.Peek()
	st.Query = q
	p.st.Set(st)
}

func TestFindWidgetOptions(t *testing.T) {
	p := newFindProbe("Seal the seal; sealing wax. SEAL", FindState{Query: "seal"})
	tt := p.open(t, false, false)
	if len(p.matches()) != 4 || !tt.HasText("1 of 4") {
		t.Fatalf("plain matches %d", len(p.matches()))
	}
	if err := tt.Click("Match case"); err != nil {
		t.Fatal(err)
	}
	if len(p.matches()) != 2 || !tt.HasText("1 of 2") || p.changes != 1 {
		t.Fatalf("case-sensitive matches %d, want 2, after %d changes", len(p.matches()), p.changes)
	}
	_ = tt.Click("Whole word")
	if len(p.matches()) != 1 || p.matches()[0][0] != 9 {
		t.Fatalf("whole-word matches %v", p.matches())
	}
	_ = tt.Click("Match case")
	_ = tt.Click("Whole word")
	_ = tt.Click("Regular expression")
	p.query(`seal(ing)?`)
	tt.Frame()
	if len(p.matches()) != 4 || p.matches()[2] != [2]int{15, 22} || !tt.HasText("1 of 4") {
		t.Fatalf("regex matches %v", p.matches())
	}
}

func TestFindWidgetInvalidRegex(t *testing.T) {
	p := newFindProbe("abc", FindState{Query: "a(", Regex: true})
	tt := p.open(t, false, false)
	if len(p.matches()) != 0 || !tt.HasText("Invalid pattern: error parsing regexp: missing closing ): `(?i)a(`") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFindWidgetReplace(t *testing.T) {
	p := newFindProbe("one cat, two cat, red cat", FindState{Query: "cat", Replacement: "owl", ShowReplace: true, Current: 1})
	tt := p.open(t, false, false)
	if err := tt.Click("Replace"); err != nil {
		t.Fatal(err)
	}
	if got := p.text.Peek(); got != "one cat, two owl, red cat" || p.replaced != 1 || p.changes != 1 {
		t.Fatalf("replace one gave %q (%d, %d changes)", got, p.replaced, p.changes)
	}
	if err := tt.Click("Replace all"); err != nil {
		t.Fatal(err)
	}
	if got := p.text.Peek(); got != "one owl, two owl, red owl" || p.replaced != 3 || len(p.matches()) != 0 || p.st.Peek().Current != 0 {
		t.Fatalf("replace all gave %q (%d)", got, p.replaced)
	}
	p.st.Set(FindState{Query: `([a-z])(\d)`, Regex: true, Replacement: "$2$1", ShowReplace: true})
	p.text.Set("a1 b2")
	tt.Frame()
	_ = tt.Click("Replace all")
	if got := p.text.Peek(); got != "1a 2b" {
		t.Fatalf("regex replace gave %q", got)
	}
}

func TestFindWidgetKeysAndReadOnly(t *testing.T) {
	p := newFindProbe("x y x y x", FindState{})
	tt := p.open(t, true, false)
	if tt.HasText("Replace all") {
		t.Fatal("read-only widget offers replace")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	if p.changes != 1 || !tt.HasText("1 of 3") {
		t.Fatalf("typing reported %d changes: %q", p.changes, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if p.st.Peek().Current != 1 || !tt.HasText("2 of 3") {
		t.Fatalf("Enter went to %d", p.st.Peek().Current)
	}
}

func TestFindWidgetDisabled(t *testing.T) {
	p := newFindProbe("cat", FindState{Query: "cat", Replacement: "dog", ShowReplace: true})
	tt := p.open(t, false, true)
	_ = tt.Click("Replace all")
	_ = tt.Click("Match case")
	if p.text.Peek() != "cat" || p.st.Peek().MatchCase {
		t.Fatalf("disabled widget changed %q case=%v", p.text.Peek(), p.st.Peek().MatchCase)
	}
}

func TestFindWidgetKeepsCurrentInside(t *testing.T) {
	p := newFindProbe("x y x", FindState{Query: "x", Current: 9})
	tt := p.open(t, false, false)
	tt.Frame()
	if p.st.Peek().Current != 1 || !tt.HasText("2 of 2") {
		t.Fatalf("current %d", p.st.Peek().Current)
	}
	p.text.Set("x")
	tt.Frame()
	if p.st.Peek().Current != 0 || !tt.HasText("1 of 1") || p.changes != 0 {
		t.Fatalf("current %d after the app's text, %d changes", p.st.Peek().Current, p.changes)
	}
}

func TestFindWidgetSnapshot(t *testing.T) {
	p := newFindProbe("the seal and the seal", FindState{Query: "seal", Replacement: "signet", ShowReplace: true, WholeWord: true})
	snapshot(t, "find_widget", 640, 130, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			FindWidget(p.text, p.st, FindWidgetOptions{})
		})
	})
}
