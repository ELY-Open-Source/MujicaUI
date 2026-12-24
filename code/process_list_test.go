package code

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func processListSample() []Process {
	return []Process{
		{PID: 101, Name: "chancellor", CPU: 3.5, Memory: 200 << 20},
		{PID: 7, Name: "archivist", CPU: 42.1, Memory: 50 << 20},
		{PID: 330, Name: "Herald", CPU: 0.2, Memory: 2 << 30},
	}
}

type processProbe struct {
	procs    *ui.Signal[[]Process]
	sort     *ui.Signal[ui.SortOrder]
	disabled bool
	ended    []int
	changed  int
}

func newProcessProbe(procs []Process) *processProbe {
	return &processProbe{procs: ui.NewSignalFunc(procs, nil), sort: ui.NewSignal(ui.SortOrder{})}
}

func (p *processProbe) view() {
	ProcessList(p.procs, p.sort, ProcessListOptions{OnEnd: func(x Process) { p.ended = append(p.ended, x.PID) }}).
		OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(300))
}

func (p *processProbe) order() []int {
	return processListSort(p.procs.Peek(), processListBy(p.sort.Peek()))
}

// processRows returns the names as the table shows them, top first.
func processRows(t *testing.T, tt *ui.Tester) []string {
	t.Helper()
	names := []string{"chancellor", "archivist", "Herald"}
	y := map[string]float32{}
	for _, n := range names {
		node, ok := tt.Find(n)
		if !ok {
			t.Fatalf("no row %s: %q", n, tt.Texts())
		}
		y[n] = node.Y
	}
	slices.SortFunc(names, func(a, b string) int { return int(y[a] - y[b]) })
	return names
}

func TestProcessListSortsByCPUThenMemory(t *testing.T) {
	p := newProcessProbe(processListSample())
	tt := open(t, 560, 340, p.view)
	if got := p.order(); got[0] != 7 || got[2] != 330 {
		t.Fatalf("default CPU order %v", got)
	}
	if got := processRows(t, tt); got[0] != "archivist" || got[2] != "Herald" {
		t.Fatalf("default rows %v", got)
	}
	if err := tt.Click("Memory"); err != nil {
		t.Fatal(err)
	}
	if got := processRows(t, tt); got[0] != "archivist" || got[2] != "Herald" || p.sort.Peek() != (ui.SortOrder{Column: "memory"}) || p.changed != 1 {
		t.Fatalf("memory ascending %v changed %d", got, p.changed)
	}
	if err := tt.Click("Memory"); err != nil {
		t.Fatal(err)
	}
	if got := processRows(t, tt); got[0] != "Herald" || p.changed != 2 {
		t.Fatalf("memory descending %v", got)
	}
	if !tt.HasText("2.0 GB") || !tt.HasText("42.1%") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestProcessListFollowsOutside(t *testing.T) {
	p := newProcessProbe(processListSample())
	tt := open(t, 560, 340, p.view)
	p.sort.Set(ui.SortOrder{Column: "name"})
	tt.Frame()
	if got := processRows(t, tt); got[0] != "archivist" || got[2] != "Herald" || got[1] != "chancellor" || p.changed != 0 {
		t.Fatalf("rows %v changed %d", got, p.changed)
	}
	all := processListSample()
	all[0].CPU = 99.9
	p.procs.Set(all)
	tt.Frame()
	if !tt.HasText("99.9%") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestProcessListEndAsksFirst(t *testing.T) {
	p := newProcessProbe(processListSample())
	tt := open(t, 560, 340, p.view)
	if err := tt.Click("End Herald"); err != nil {
		t.Fatal(err)
	}
	if len(p.ended) != 0 || !tt.HasText("End “Herald” (PID 330)?") {
		t.Fatalf("ended %v before confirmation", p.ended)
	}
	if err := tt.Click("End process"); err != nil {
		t.Fatal(err)
	}
	if len(p.ended) != 1 || p.ended[0] != 330 {
		t.Fatalf("ended %v", p.ended)
	}
}

func TestProcessListKeyboardEnd(t *testing.T) {
	p := newProcessProbe(processListSample())
	tt := open(t, 560, 340, p.view)
	// The headers stop Tab before the rows do.
	for range 8 {
		tt.Key(0, ui.KeyTab)
		if a, ok := tt.AccessByRole(ui.RoleTable, ""); ok && a.Focused {
			break
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDelete)
	if !tt.HasText("End “archivist” (PID 7)?") {
		t.Fatalf("Delete did not ask for the chosen row: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if len(p.ended) != 0 || tt.HasText("End process") {
		t.Fatal("Escape ended the process")
	}
}

func TestProcessListDisabledAndEmpty(t *testing.T) {
	p := newProcessProbe(processListSample())
	p.disabled = true
	tt := open(t, 560, 340, p.view)
	_ = tt.Click("End Herald")
	if tt.HasText("End process") {
		t.Fatal("disabled list asked to end a process")
	}
	tt = open(t, 560, 340, newProcessProbe(nil).view)
	if !tt.HasText("No processes") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestProcessListBadSortPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unknown sort column did not panic")
		}
	}()
	processListSort(processListSample(), ui.SortOrder{Column: "owner"})
}

func TestProcessListSnapshot(t *testing.T) {
	snapshot(t, "process_list", 560, 220, func() {
		p := newProcessProbe(processListSample())
		ui.Column().Style(s.Padding(12)).Children(func() {
			ProcessList(p.procs, p.sort, ProcessListOptions{}).Style(s.Height(196))
		})
	})
}
