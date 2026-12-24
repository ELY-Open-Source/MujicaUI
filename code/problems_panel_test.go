package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func problemsSample() []Problem {
	return []Problem{
		{"w", ProblemWarning, "court/seal.go", 30, 2, "unused variable wax", "vet"},
		{"e", ProblemError, "court/seal.go", 12, 5, "undefined: Decree", "compiler"},
		{"i", ProblemInfo, "docs/ledger.md", 4, 1, "line is long", "lint"},
	}
}

type problemsProbe struct {
	problems  []Problem
	hidden    *ui.Signal[[3]bool]
	collapsed *ui.Set[string]
	disabled  bool
	changed   int
	opened    []Problem
}

func (p *problemsProbe) open(t *testing.T) *ui.Tester {
	if p.hidden == nil {
		p.collapsed = ui.NewSet[string]()
		p.hidden = ui.NewSignal([3]bool{})
	}
	return open(t, 640, 380, func() {
		ProblemsPanel(p.problems, p.hidden, p.collapsed, ProblemsPanelOptions{
			OnOpen: func(pr Problem) { p.opened = append(p.opened, pr) },
		}).Style(s.Height(360)).Disabled(p.disabled).OnChange(func() { p.changed++ })
	})
}

func TestProblemsPanelGroupsSortedByLine(t *testing.T) {
	p := &problemsProbe{problems: problemsSample()}
	tt := p.open(t)
	if !tt.HasText("Errors 1") || !tt.HasText("Warnings 1") || !tt.HasText("Info 1") {
		t.Fatalf("counts missing: %q", tt.Texts())
	}
	var last float32
	for _, text := range []string{"court/seal.go", "undefined: Decree", "unused variable wax", "docs/ledger.md", "line is long"} {
		r, ok := tt.Find(text)
		if !ok || r.Y <= last {
			t.Fatalf("%q is out of place: %q", text, tt.Texts())
		}
		last = r.Y
	}
}

func TestProblemsPanelFilterAndOpen(t *testing.T) {
	p := &problemsProbe{problems: problemsSample()}
	tt := p.open(t)
	if err := tt.Click("Warnings 1"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("unused variable wax") || !tt.HasText("undefined: Decree") || p.changed != 1 {
		t.Fatalf("filter kept warnings, changed %d: %q", p.changed, tt.Texts())
	}
	r, _ := tt.Find("undefined: Decree")
	tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
	tt.ClickCount(ui.Point{X: r.X + 10, Y: r.Y + r.H/2}, 2)
	if len(p.opened) != 1 || p.opened[0].Line != 12 || p.opened[0].Col != 5 {
		t.Fatalf("opened %v", p.opened)
	}
}

func TestProblemsPanelFollowsOutsideSet(t *testing.T) {
	p := &problemsProbe{problems: problemsSample()}
	tt := p.open(t)
	p.hidden.Set([3]bool{true})
	tt.Frame()
	if tt.HasText("undefined: Decree") || !tt.HasText("unused variable wax") {
		t.Fatalf("errors still show: %q", tt.Texts())
	}
	p.collapsed.Add("docs/ledger.md")
	tt.Frame()
	if tt.HasText("line is long") || !tt.HasText("docs/ledger.md") || p.changed != 0 {
		t.Fatalf("changed %d: %q", p.changed, tt.Texts())
	}
}

func TestProblemsPanelKeyboardFold(t *testing.T) {
	p := &problemsProbe{problems: problemsSample()}
	tt := p.open(t)
	for range 4 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !p.collapsed.PeekHas("court/seal.go") || tt.HasText("undefined: Decree") || p.changed != 1 {
		t.Fatalf("Left did not fold the file, changed %d", p.changed)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 1 || p.opened[0].Message != "undefined: Decree" {
		t.Fatalf("Enter opened %v", p.opened)
	}
}

func TestProblemsPanelDisabledAndEmpty(t *testing.T) {
	p := &problemsProbe{problems: problemsSample(), disabled: true}
	tt := p.open(t)
	_ = tt.Click("Errors 1")
	_ = tt.Click("Fold court/seal.go")
	if p.hidden.Peek()[ProblemError] || p.collapsed.PeekLen() != 0 {
		t.Fatal("disabled panel changed")
	}
	tt = (&problemsProbe{}).open(t)
	if !tt.HasText("No problems") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestProblemsPanelSnapshot(t *testing.T) {
	hidden, collapsed := ui.NewSignal([3]bool{}), ui.NewSet[string]()
	snapshot(t, "problems_panel", 600, 240, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ProblemsPanel(problemsSample(), hidden, collapsed, ProblemsPanelOptions{}).Style(s.Height(216))
		})
	})
}
