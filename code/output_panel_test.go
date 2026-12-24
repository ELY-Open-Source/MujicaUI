package code

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type outputProbe struct {
	channels *ui.Signal[[]OutputChannel]
	channel  *ui.Signal[string]
	follow   *ui.Signal[bool]
	disabled bool
	changed  int
	cleared  []string
}

func (p *outputProbe) view() {
	OutputPanel(p.channels, p.channel, p.follow, OutputPanelOptions{OnClear: func(name string) {
		p.cleared = append(p.cleared, name)
		all := slices.Clone(p.channels.Peek())
		for i := range all {
			if all[i].Name == name {
				all[i].Lines = nil
			}
		}
		p.channels.Set(all)
	}}).OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(300))
}

func newOutputProbe() *outputProbe {
	var build []string
	for i := range 200 {
		build = append(build, fmt.Sprintf("compile unit %d", i))
	}
	all := []OutputChannel{{"build", "Build", build}, {"tests", "Tests", []string{"\x1b[32mPASS\x1b[0m court", "\x1b[31mFAIL\x1b[0m ledger"}}}
	return &outputProbe{channels: ui.NewSignalFunc(all, nil), channel: ui.NewSignal("build"), follow: ui.NewSignal(true)}
}

func TestOutputPanelFollowsTail(t *testing.T) {
	p := newOutputProbe()
	tt := open(t, 520, 320, p.view)
	if !tt.HasText("compile unit 199") || tt.HasText("compile unit 0") {
		t.Fatal("panel did not start at the tail")
	}
	all := slices.Clone(p.channels.Peek())
	all[0].Lines = append(slices.Clone(all[0].Lines), "linked")
	p.channels.Set(all)
	tt.Frame()
	if !tt.HasText("linked") {
		t.Fatal("new output not followed")
	}
}

func TestOutputPanelSwitchAndClear(t *testing.T) {
	p := newOutputProbe()
	tt := open(t, 520, 320, p.view)
	if err := tt.Click("Build"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Tests"); err != nil {
		t.Fatal(err)
	}
	if p.channel.Peek() != "tests" || p.changed != 1 || !tt.HasText("PASS court") {
		t.Fatalf("channel %s changed %d texts %q", p.channel.Peek(), p.changed, tt.Texts())
	}
	if err := tt.Click("Clear output"); err != nil {
		t.Fatal(err)
	}
	if len(p.cleared) != 1 || p.cleared[0] != "Tests" || !tt.HasText("No output") {
		t.Fatalf("cleared %v", p.cleared)
	}
}

func TestOutputPanelAnsiColors(t *testing.T) {
	var spans []ui.Span
	open(t, 10, 10, func() { spans = CodeAnsiSpans("\x1b[1;32mPASS\x1b[0m court") })
	if len(spans) != 2 || spans[0].Text != "PASS" || spans[1].Text != " court" {
		t.Fatalf("spans %+v", spans)
	}
}

func TestOutputPanelFollowsOutside(t *testing.T) {
	p := newOutputProbe()
	tt := open(t, 520, 320, p.view)
	p.channel.Set("tests")
	tt.Frame()
	if !tt.HasText("PASS court") || p.changed != 0 {
		t.Fatalf("changed %d texts %q", p.changed, tt.Texts())
	}
}

func TestOutputPanelDisabledAndBadChannel(t *testing.T) {
	p := newOutputProbe()
	p.disabled = true
	tt := open(t, 520, 320, p.view)
	_ = tt.Click("Clear output")
	if len(p.cleared) != 0 {
		t.Fatal("disabled panel cleared")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("channel out of range did not panic")
		}
	}()
	p = newOutputProbe()
	p.channel.Set("none")
	open(t, 520, 320, p.view)
}

func TestOutputPanelSnapshot(t *testing.T) {
	snapshot(t, "output_panel", 520, 200, func() {
		p := newOutputProbe()
		p.channel = ui.NewSignal("tests")
		ui.Column().Style(s.Padding(12)).Children(func() {
			OutputPanel(p.channels, p.channel, p.follow, OutputPanelOptions{}).Style(s.Height(176))
		})
	})
}
