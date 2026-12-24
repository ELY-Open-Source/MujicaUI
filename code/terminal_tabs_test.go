package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type terminalTabsProbe struct {
	tabs            *ui.Signal[[]TerminalTab]
	active          *ui.Signal[string]
	disabled        bool
	changed         int
	renamed, closed []string
}

func (p *terminalTabsProbe) open(t *testing.T) *ui.Tester {
	return open(t, 600, 400, func() {
		TerminalTabs(p.tabs, p.active, TerminalTabsOptions{
			OnRename: func(id string) { p.renamed = append(p.renamed, id) },
			OnClose:  func(id string) { p.closed = append(p.closed, id) },
		}, func(id string) { ui.Text("Content of " + id) }).Disabled(p.disabled).OnChange(func() { p.changed++ })
	})
}

func newTerminalTabsProbe() *terminalTabsProbe {
	return &terminalTabsProbe{tabs: ui.NewSignalFunc([]TerminalTab{{ID: "a", Title: "zsh"}, {ID: "b", Title: "build", Busy: true}, {ID: "c", Title: "logs"}}, nil), active: ui.NewSignal("a")}
}

func TestTerminalTabsSwitch(t *testing.T) {
	p := newTerminalTabsProbe()
	tt := p.open(t)
	if err := tt.Click("logs"); err != nil {
		t.Fatal(err)
	}
	if p.active.Peek() != "c" || !tt.HasText("Content of c") || p.changed != 1 {
		t.Fatalf("active %q changed %d", p.active.Peek(), p.changed)
	}
	tt.Key(0, ui.KeyLeft)
	if p.active.Peek() != "b" {
		t.Fatalf("Left gave %q", p.active)
	}
}

func TestTerminalTabsRename(t *testing.T) {
	p := newTerminalTabsProbe()
	tt := p.open(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("server")
	tt.Key(0, ui.KeyEnter)
	if p.tabs.Peek()[0].Title != "server" || len(p.renamed) != 1 || p.renamed[0] != "a" {
		t.Fatalf("title %q renamed %v", p.tabs.Peek()[0].Title, p.renamed)
	}
	// Escape cancels a rename.
	tt.Key(0, ui.KeyF2)
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	if p.tabs.Peek()[0].Title != "server" || !tt.HasText("server") {
		t.Fatalf("Escape kept %q", p.tabs.Peek()[0].Title)
	}
}

func TestTerminalTabsCloseIdleAndBusy(t *testing.T) {
	p := newTerminalTabsProbe()
	tt := p.open(t)
	if err := tt.Click("Close zsh"); err != nil {
		t.Fatal(err)
	}
	if len(p.tabs.Peek()) != 2 || p.active.Peek() != "b" || p.closed[0] != "a" {
		t.Fatalf("after closing idle: tabs %v active %q", p.tabs.Peek(), p.active.Peek())
	}
	if err := tt.Click("Close build"); err != nil {
		t.Fatal(err)
	}
	if len(p.tabs.Peek()) != 2 || !tt.HasText("Close “build”?") {
		t.Fatalf("busy tab closed without asking: %v", p.tabs.Peek())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if len(p.tabs.Peek()) != 2 {
		t.Fatal("Cancel closed the tab")
	}
	_ = tt.Click("Close build")
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if len(p.tabs.Peek()) != 1 || p.active.Peek() != "c" || len(p.closed) != 2 {
		t.Fatalf("after confirm: tabs %v active %q closed %v", p.tabs.Peek(), p.active.Peek(), p.closed)
	}
}

func TestTerminalTabsDisabled(t *testing.T) {
	p := newTerminalTabsProbe()
	p.disabled = true
	tt := p.open(t)
	_ = tt.Click("logs")
	_ = tt.Click("Close zsh")
	if p.active.Peek() != "a" || len(p.tabs.Peek()) != 3 {
		t.Fatalf("disabled tabs changed: active %q tabs %d", p.active.Peek(), len(p.tabs.Peek()))
	}
}

func TestTerminalTabsFollowsOutsideSet(t *testing.T) {
	p := newTerminalTabsProbe()
	tt := p.open(t)
	p.active.Set("c")
	tt.Frame()
	if !tt.HasText("Content of c") || tt.HasText("Content of a") {
		t.Fatalf("texts %q", tt.Texts())
	}
	p.tabs.Set([]TerminalTab{{ID: "c", Title: "tail"}, {ID: "d", Title: "ssh"}})
	tt.Frame()
	if !tt.HasText("tail") || !tt.HasText("ssh") || tt.HasText("zsh") || p.changed != 0 {
		t.Fatalf("changed %d, texts %q", p.changed, tt.Texts())
	}
}

func TestTerminalTabsDoubleClickRenames(t *testing.T) {
	p := newTerminalTabsProbe()
	tt := p.open(t)
	r, ok := tt.Find("logs")
	if !ok {
		t.Fatal("no logs tab")
	}
	tt.ClickCount(ui.Point{X: r.X + 2, Y: r.Y + r.H/2}, 2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("tail")
	tt.Key(0, ui.KeyEnter)
	if p.tabs.Peek()[2].Title != "tail" || p.changed == 0 {
		t.Fatalf("tabs %v", p.tabs.Peek())
	}
}

func TestTerminalTabsSnapshot(t *testing.T) {
	p := newTerminalTabsProbe()
	snapshot(t, "terminal_tabs", 460, 120, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			TerminalTabs(p.tabs, p.active, TerminalTabsOptions{}, func(id string) { CodeMono("~/court $ make seal") })
		})
	})
}
