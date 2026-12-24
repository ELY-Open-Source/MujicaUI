package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func callStackSample() []DebugThread {
	return []DebugThread{
		{ID: "t1", Name: "main", Frames: []StackFrame{
			{"f1", "court.Seal", "court/seal.go", 14},
			{"f2", "court.Decree", "court/decree.go", 88},
			{"f3", "main.main", "main.go", 9},
		}},
		{ID: "t2", Name: "herald worker", Frames: []StackFrame{{"f4", "herald.Run", "herald/run.go", 31}}},
	}
}

type callProbe struct {
	threads   []DebugThread
	current   *ui.Signal[string]
	collapsed *ui.Set[string]
	disabled  bool
	changed   int
}

func newCallProbe(current string) *callProbe {
	return &callProbe{threads: callStackSample(), current: ui.NewSignal(current), collapsed: ui.NewSet[string]()}
}

func (p *callProbe) view() {
	CallStack(p.threads, p.current, p.collapsed).OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(320))
}

// callSelected returns the name of the selected row.
func callSelected(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Selected {
			return a.Name
		}
	}
	return ""
}

func TestCallStackChooseFrame(t *testing.T) {
	p := newCallProbe("f1")
	tt := open(t, 460, 340, p.view)
	if got := callSelected(tt); got != "court.Seal seal.go:14" {
		t.Fatalf("current frame row %q", got)
	}
	if err := tt.Click("court.Decree"); err != nil {
		t.Fatal(err)
	}
	if p.current.Peek() != "f2" || p.changed != 1 {
		t.Fatalf("current %q changed %d", p.current.Peek(), p.changed)
	}
	tt.Key(0, ui.KeyDown)
	if got := callSelected(tt); p.current.Peek() != "f3" || got != "main.main main.go:9" {
		t.Fatalf("keys: current %q row %q", p.current.Peek(), got)
	}
	tt.Key(0, ui.KeyDown)
	if got := callSelected(tt); p.current.Peek() != "f3" || got != "herald worker" || p.changed != 2 {
		t.Fatalf("header: current %q row %q changed %d", p.current.Peek(), got, p.changed)
	}
	tt.Key(0, ui.KeyDown)
	if p.current.Peek() != "f4" || p.changed != 3 {
		t.Fatalf("keys did not pass the thread header: %q changed %d", p.current.Peek(), p.changed)
	}
}

func TestCallStackFoldThread(t *testing.T) {
	p := newCallProbe("f4")
	tt := open(t, 460, 340, p.view)
	if err := tt.Click("Fold main"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("court.Seal") || !tt.HasText("herald.Run") || p.current.Peek() != "f4" || p.changed != 0 {
		t.Fatalf("fold: %q current %q", tt.Texts(), p.current.Peek())
	}
	if !tt.HasText("depth 3") {
		t.Fatal("thread header lacks its count")
	}
	if err := tt.Click("Unfold main"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("court.Seal") {
		t.Fatalf("unfold: %q", tt.Texts())
	}
}

func TestCallStackHeaderKeys(t *testing.T) {
	p := newCallProbe("f1")
	tt := open(t, 460, 340, p.view)
	if err := tt.Click("court.Seal"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyLeft)
	if !p.collapsed.Has("t1") || tt.HasText("court.Seal") || p.current.Peek() != "f1" || p.changed != 0 {
		t.Fatalf("Left did not fold: %q", tt.Texts())
	}
}

func TestCallStackCallerSetsCurrent(t *testing.T) {
	p := newCallProbe("")
	tt := open(t, 460, 340, p.view)
	p.current.Set("f3")
	tt.Frame()
	if got := callSelected(tt); got != "main.main main.go:9" || p.changed != 0 {
		t.Fatalf("row %q changed %d", got, p.changed)
	}
	// Down goes on from the row the app chose.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if p.current.Peek() != "f4" {
		t.Fatalf("current %q", p.current.Peek())
	}
}

func TestCallStackDisabledAndEmpty(t *testing.T) {
	p := newCallProbe("f1")
	p.disabled = true
	tt := open(t, 460, 340, p.view)
	_ = tt.Click("court.Decree")
	if p.current.Peek() != "f1" {
		t.Fatal("disabled stack changed frame")
	}
	empty := newCallProbe("")
	empty.threads = nil
	tt = open(t, 460, 340, empty.view)
	if !tt.HasText("Not paused") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestCallStackSnapshot(t *testing.T) {
	snapshot(t, "call_stack", 420, 230, func() {
		p := newCallProbe("f2")
		ui.Column().Style(s.Padding(12)).Children(func() {
			CallStack(p.threads, p.current, p.collapsed).Style(s.Height(206))
		})
	})
}
