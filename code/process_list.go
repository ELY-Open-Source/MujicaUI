package code

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Process is one row of a ProcessList.
type Process struct {
	PID  int
	Name string
	// CPU is percent of one core; Memory is resident bytes.
	CPU    float64
	Memory uint64
}

// ProcessListOptions configure a ProcessList.
type ProcessListOptions struct {
	// OnEnd gets the process whose end the user confirmed.
	OnEnd func(Process)
}

// ProcessList is a sortable process table with confirmed ending; sort is by name, pid, cpu or memory, and a zero one starts by CPU.
func ProcessList[V ui.ListValue[Process]](procs V, sort *ui.Signal[ui.SortOrder], opts ProcessListOptions) ui.Element {
	read := core.List[Process](procs)
	if read == nil {
		panic("mujica: ProcessList requires non-nil procs")
	}
	if sort == nil {
		panic("mujica: ProcessList needs a state")
	}
	pid := func(p Process) int { return p.PID }
	byPID := ui.NewMemoFunc(func() map[int]Process {
		all := read()
		core.Unique(all, pid, "mujica: ProcessList")
		out := make(map[int]Process, len(all))
		for _, p := range all {
			out[p.PID] = p
		}
		return out
	}, nil)
	order := ui.NewMemoFunc(func() []int { return processListSort(read(), processListBy(sort.Get())) }, slices.Equal)
	ui.Effect(func() {
		byPID.Get()
		order.Get()
	})
	confirm := ui.NewSignal(false)
	ending := ui.NewSignal(Process{})
	root := CodePanel()
	ask := func(p Process) {
		ending.Set(p)
		confirm.Set(true)
	}
	root.Children(func() {
		ui.Show(func() bool { return len(order.Get()) == 0 }, func() {
			CodeCaption(core.Msg("process_list.empty")).Style(s.Padding(core.Density().Unit() * 4))
		}, func() {
			processTable(root, order, byPID, sort, ask)
		})
	})
	title, warning, button := core.Msg("process_list.confirm"), core.Msg("process_list.warning"), core.Msg("process_list.endButton")
	core.CloseBlocked(root, confirm, nil, func() {
		overlay.AlertDialog(confirm, overlay.AlertDialogOptions{
			Title:        func() string { return fmt.Sprintf(title, ending.Get().Name, ending.Get().PID) },
			Description:  func() string { return warning },
			ConfirmLabel: func() string { return button },
			OnAction: func(string) {
				p := ending.Peek()
				slog.Debug("mujica: process_list end", "pid", p.PID)
				if opts.OnEnd != nil {
					opts.OnEnd(p)
				}
			},
		})
	})
	return root
}

// processTable is the sorted rows with their end buttons.
func processTable(root ui.Element, order *ui.Memo[[]int], byPID *ui.Memo[map[int]Process], sort *ui.Signal[ui.SortOrder], ask func(Process)) {
	d := core.Density()
	cols := []ui.TableColumn{
		{Title: core.Msg("process_list.name"), ID: "name", Sortable: true, MinWidth: 120},
		{Title: core.Msg("process_list.pid"), ID: "pid", Width: 80, Align: s.End, Sortable: true},
		{Title: core.Msg("process_list.cpu"), ID: "cpu", Width: 90, Align: s.End, Sortable: true},
		{Title: core.Msg("process_list.memory"), ID: "memory", Width: 100, Align: s.End, Sortable: true},
		{Title: core.Msg("process_list.actions"), ID: "end", Width: 56, Fixed: true, Align: s.Center},
	}
	endFormat := core.Msg("process_list.end")
	// -1 is no process: 0 is a PID.
	chosen := ui.NewSignal(-1)
	// The table writes this one, so that a difference tells a header click.
	header := ui.NewSignal(processListBy(sort.Peek()))
	ui.Watch(sort.Get, func(now, _ ui.SortOrder) { header.Set(processListBy(now)) })
	table := ui.Table(order, func(id int) int { return id }, cols, func(id, col int) {
		p := func() Process { return byPID.Get()[id] }
		switch col {
		case 0:
			ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
				CodeSelectMark(func() bool { return chosen.Get() == id })
				ui.Text(func() string { return p().Name }).Style(s.SingleLine(true))
			})
		case 1:
			CodeMono(fmt.Sprint(id))
		case 2:
			CodeMono(func() string { return fmt.Sprintf("%.1f%%", p().CPU) })
		case 3:
			CodeMono(func() string { return ProcessListBytes(p().Memory) })
		case 4:
			core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(endFormat, p().Name) }, func() { ask(byPID.Peek()[id]) })
		}
	}).Sort(header).Select(chosen).RowLabel(func(id int) string { return byPID.Peek()[id].Name })
	table.RowHeight(d.ControlHeight()+d.Unit()).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*4))
	table.Rows.SelectionColor(core.Tokens().Selection).FocusRingOffset(-theme.FocusGap - theme.FocusWidth)
	table.Rows.OnKey(func(ev ui.KeyEvent) bool {
		p, ok := byPID.Peek()[chosen.Peek()]
		if ev.Mods != 0 || ev.Key != ui.KeyDelete || !ok {
			return false
		}
		ask(p)
		return true
	})
	table.Element.OnChange(func() {
		if now := header.Peek(); now != processListBy(sort.Peek()) {
			sort.Set(now)
			root.SetChanged()
		}
	})
}

// processListBy is the order shown: a zero one is by CPU, the largest first.
func processListBy(o ui.SortOrder) ui.SortOrder {
	if o == (ui.SortOrder{}) {
		return ui.SortOrder{Column: "cpu", Descending: true}
	}
	return o
}

// processListSort returns the PIDs in the order by says.
func processListSort(procs []Process, by ui.SortOrder) []int {
	sorted := slices.Clone(procs)
	compare := func(a, b Process) int {
		switch by.Column {
		case "name":
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		case "pid":
			return cmp.Compare(a.PID, b.PID)
		case "cpu":
			return cmp.Compare(a.CPU, b.CPU)
		case "memory":
			return cmp.Compare(a.Memory, b.Memory)
		case "":
			return 0
		}
		panic("mujica: ProcessList sorts by name, pid, cpu or memory, not " + by.Column)
	}
	slices.SortStableFunc(sorted, func(a, b Process) int {
		if by.Descending {
			return compare(b, a)
		}
		return compare(a, b)
	})
	out := make([]int, len(sorted))
	for i, p := range sorted {
		out[i] = p.PID
	}
	slog.Debug("mujica: process_list sort", "by", by.Column, "descending", by.Descending)
	return out
}

// ProcessListBytes formats a resident size.
func ProcessListBytes(b uint64) string {
	const unit = 1024
	switch {
	case b >= unit*unit*unit:
		return fmt.Sprintf("%.1f GB", float64(b)/(unit*unit*unit))
	case b >= unit*unit:
		return fmt.Sprintf("%.1f MB", float64(b)/(unit*unit))
	case b >= unit:
		return fmt.Sprintf("%.0f KB", float64(b)/unit)
	}
	return fmt.Sprintf("%d B", b)
}
