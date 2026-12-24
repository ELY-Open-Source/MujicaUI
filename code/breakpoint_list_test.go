package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type breakpointProbe struct {
	bps                     *ui.Signal[[]Breakpoint]
	disabled                bool
	toggled, edited, opened []string
	changed                 int
}

func (p *breakpointProbe) view() {
	record := func(out *[]string) func(string) { return func(id string) { *out = append(*out, id) } }
	BreakpointList(p.bps, BreakpointListOptions{OnToggle: record(&p.toggled), OnEdit: record(&p.edited), OnOpen: record(&p.opened)}).
		OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(300))
}

func newBreakpointProbe() *breakpointProbe {
	return &breakpointProbe{bps: ui.NewSignalFunc([]Breakpoint{
		{ID: "a", File: "court/seal.go", Line: 12, Enabled: true},
		{ID: "b", File: "court/ledger.go", Line: 40, Enabled: false, Condition: "n > 3"},
	}, nil)}
}

func TestBreakpointListToggleAndOpen(t *testing.T) {
	p := newBreakpointProbe()
	tt := open(t, 520, 320, p.view)
	if err := tt.Click("Enable ledger.go:40"); err != nil {
		t.Fatal(err)
	}
	if !p.bps.Peek()[1].Enabled || len(p.toggled) != 1 || p.toggled[0] != "b" || p.changed != 1 {
		t.Fatalf("toggle: %+v %v changed %d", p.bps.Peek()[1], p.toggled, p.changed)
	}
	if err := tt.Click("court/seal.go:12"); err != nil {
		t.Fatal(err)
	}
	if len(p.opened) != 1 || p.opened[0] != "a" || p.changed != 1 {
		t.Fatalf("opened %v changed %d", p.opened, p.changed)
	}
	if !tt.HasText("when n > 3") {
		t.Fatalf("condition not shown: %q", tt.Texts())
	}
}

func TestBreakpointListEditCondition(t *testing.T) {
	p := newBreakpointProbe()
	tt := open(t, 520, 320, p.view)
	if err := tt.Click("Edit condition of seal.go:12"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Condition") {
		t.Fatal("editor did not take the focus")
	}
	tt.Type("i == 7")
	tt.Key(0, ui.KeyEnter)
	if got := p.bps.Peek()[0].Condition; got != "i == 7" || len(p.edited) != 1 || p.changed != 1 || !tt.HasText("when i == 7") {
		t.Fatalf("condition %q edited %v changed %d", got, p.edited, p.changed)
	}
	if err := tt.Click("Edit condition of ledger.go:40"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	if got := p.bps.Peek()[1].Condition; got != "n > 3" || tt.Focused("Condition") || p.changed != 1 {
		t.Fatalf("Escape kept %q", got)
	}
}

func TestBreakpointListFollowsOutside(t *testing.T) {
	p := newBreakpointProbe()
	tt := open(t, 520, 320, p.view)
	p.bps.Set([]Breakpoint{{ID: "a", File: "court/seal.go", Line: 13, Enabled: true, Condition: "ok"}})
	tt.Frame()
	if !tt.HasText("when ok") || tt.HasText("when n > 3") || !tt.HasText("court:13") || p.changed != 0 {
		t.Fatalf("texts %q changed %d", tt.Texts(), p.changed)
	}
	p.bps.Set(nil)
	tt.Frame()
	if !tt.HasText("No breakpoints") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestBreakpointListKeyboardToggle(t *testing.T) {
	p := newBreakpointProbe()
	tt := open(t, 520, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if p.bps.Peek()[0].Enabled {
		t.Fatal("Space did not disable the first breakpoint")
	}
}

func TestBreakpointListDisabledAndDuplicate(t *testing.T) {
	p := newBreakpointProbe()
	p.disabled = true
	tt := open(t, 520, 320, p.view)
	_ = tt.Click("Enable ledger.go:40")
	_ = tt.Click("court/seal.go:12")
	if p.bps.Peek()[1].Enabled || len(p.opened) != 0 {
		t.Fatal("disabled list changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate IDs did not panic")
		}
	}()
	p = newBreakpointProbe()
	p.bps.Peek()[1].ID = "a"
	open(t, 520, 320, p.view)
}

func TestBreakpointListSnapshot(t *testing.T) {
	snapshot(t, "breakpoint_list", 460, 170, func() {
		p := newBreakpointProbe()
		ui.Column().Style(s.Padding(12)).Children(func() {
			BreakpointList(p.bps, BreakpointListOptions{}).Style(s.Height(146))
		})
	})
}
