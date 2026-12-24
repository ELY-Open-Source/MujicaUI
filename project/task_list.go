package project

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TaskGrouping chooses the sections of a TaskList.
type TaskGrouping int

const (
	TaskGroupNone TaskGrouping = iota
	TaskGroupStatus
	TaskGroupPriority
)

// TaskFilter shows all, open or done tasks.
type TaskFilter int

const (
	TaskShowAll TaskFilter = iota
	TaskShowOpen
	TaskShowDone
)

// TaskListOptions configure a TaskList.
type TaskListOptions struct {
	// GroupBy follows; nil is TaskGroupNone.
	GroupBy func() TaskGrouping
	// Statuses order the status groups; required with TaskGroupStatus.
	Statuses []WorkflowStatus
	Members  []ProjectMember
	// Today anchors overdue marks; zero uses the system clock.
	Today core.Date
	Label string
	// OnEdit runs after the user edits a task.
	OnEdit func(id string)
	// OnOpen runs as the user activates a task.
	OnOpen func(id string)
}

// taskRow identifies a heading or task.
type taskRow struct {
	head, id string
}

type taskListData struct {
	rows    []taskRow
	byID    map[string]Task
	counted [3]int
}

// TaskList groups and filters tasks, virtualizing visible rows.
func TaskList(tasks *ui.Signal[[]Task], filter *ui.Signal[TaskFilter], opts TaskListOptions) ui.Element {
	projectRequire("TaskList", opts.Label, "tasks", tasks)
	projectRequire("TaskList", opts.Label, "filter", filter)
	k := core.Tokens()
	d := core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("task_list.label")
	}
	data := ui.NewMemoFunc(func() taskListData {
		group := TaskGroupNone
		if opts.GroupBy != nil {
			group = opts.GroupBy()
		}
		shown := filter.Get()
		if group < TaskGroupNone || group > TaskGroupPriority || shown < TaskShowAll || shown > TaskShowDone {
			panic(fmt.Sprintf("mujica: TaskList grouping %d or filter %d out of range", group, shown))
		}
		if group == TaskGroupStatus && len(opts.Statuses) == 0 {
			panic("mujica: TaskList grouping by status needs Statuses")
		}
		return taskListRows(tasks.Get(), group, opts.Statuses, shown)
	}, nil)
	ui.Effect(func() { data.Get() })
	byID := ui.NewMemoFunc(func() map[string]Task { return data.Get().byID }, nil)
	root := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(d.Unit()*2)).Role(ui.RoleGroup).Label(label)
	row := func(r taskRow, _ ui.ListRow) {
		if r.id == "" {
			h := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.PaddingX(d.Unit()*2), s.Background(k.Background)).Role(ui.RoleColumnHeader)
			h.Children(func() { ui.Text(r.head).Style(s.Font(theme.SerifFont), s.TextColor(k.Text)) })
			h.DrawOver(func(p *ui.Painter, rr ui.Rect) { internal.Rule(p, rr.X, rr.X+rr.W, rr.Y+rr.H-1, k.Ornament) })
			return
		}
		item := projectRow(byID, r.id)
		task := projectMirror(item, func(Task, Task) bool { return false })
		TaskItem(task, TaskItemOptions{Members: opts.Members, Today: opts.Today, OnOpen: func() {
			if opts.OnOpen != nil {
				opts.OnOpen(r.id)
			}
		}}).OnChange(func() {
			next := slices.Clone(tasks.Peek())
			if i := slices.IndexFunc(next, func(t Task) bool { return t.ID == r.id }); i >= 0 {
				next[i] = task.Peek()
				tasks.Set(next)
				root.SetChanged()
				if opts.OnEdit != nil {
					opts.OnEdit(r.id)
				}
			}
		})
	}
	return root.Children(func() {
		taskListFilter(filter, func() [3]int { return data.Get().counted }, func() {
			slog.Debug("mujica: task_list filter", "filter", filter.Peek())
			root.SetChanged()
		})
		list := ui.List(func() []taskRow { return data.Get().rows }, func(r taskRow) taskRow { return r }, row)
		list.Header(func(r taskRow) bool { return r.id == "" })
		list.Style(s.Grow(1), s.MinHeight(d.ControlHeight()*4))
		ui.Show(func() bool { return len(data.Get().rows) == 0 }, func() {
			ui.Text(core.Msg("task_list.empty")).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*3))
		})
	})
}

// taskListRows computes groups and completion counts.
func taskListRows(tasks []Task, group TaskGrouping, statuses []WorkflowStatus, filter TaskFilter) taskListData {
	out := taskListData{byID: map[string]Task{}}
	keep := make([]int, 0, len(tasks))
	for i, t := range tasks {
		out.counted[0]++
		if t.Done {
			out.counted[2]++
		} else {
			out.counted[1]++
		}
		if filter == TaskShowAll || (filter == TaskShowDone) == t.Done {
			keep = append(keep, i)
			out.byID[t.ID] = t
		}
	}
	section := func(head string, in func(Task) bool) {
		found := false
		for _, i := range keep {
			if in(tasks[i]) {
				if !found && head != "" {
					out.rows = append(out.rows, taskRow{head: head})
				}
				found = true
				out.rows = append(out.rows, taskRow{id: tasks[i].ID})
			}
		}
	}
	switch group {
	case TaskGroupNone:
		section("", func(Task) bool { return true })
	case TaskGroupStatus:
		for _, i := range keep {
			projectStatus(statuses, tasks[i].Status)
		}
		for _, st := range statuses {
			section(st.Name, func(t Task) bool { return t.Status == st.ID })
		}
	case TaskGroupPriority:
		for p := PriorityUrgent; p >= PriorityNone; p-- {
			section(PriorityName(p), func(t Task) bool { return t.Priority == p })
		}
	}
	return out
}

// taskListFilter marks the selected completion filter with an inset.
func taskListFilter(filter *ui.Signal[TaskFilter], counts func() [3]int, changed func()) {
	k, d := core.Tokens(), core.Density()
	value := projectMirror(func() int { return int(filter.Get()) }, projectSame[int])
	parts := ui.SegmentedBase(value)
	group := parts.Group.Style(s.MinHeight(max(d.ControlHeight(), theme.MinHitSize+4)), s.Align(s.Stretch), s.Padding(2), s.Gap(2),
		s.Radius(theme.ControlRadius+2), s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder)).
		Label(core.Msg("task_list.filter"))
	group.OnChange(func() {
		filter.Set(TaskFilter(value.Peek()))
		changed()
	})
	group.Children(func() {
		for i, key := range []string{"task_list.all", "task_list.open", "task_list.done"} {
			text := func() string { return fmt.Sprintf(core.Msg(key), counts()[i]) }
			selected := func() bool { return value.Get() == i }
			seg := parts.Segment().Label(text)
			seg.Style(s.MinWidth(theme.MinHitSize), s.MinHeight(theme.MinHitSize), s.PaddingX(d.Unit()*3), s.Radius(theme.ControlRadius),
				s.Align(s.Center), s.Justify(s.Center), s.TextColor(k.TextMuted), core.Ease(),
				s.When(selected, s.TextColor(k.AccentText), s.Background(k.Selection), s.FontWeight(600)),
				s.When(func() bool { return !selected() }, s.Hover(s.TextColor(k.Text), s.Background(k.SurfaceHover))))
			seg.Draw(func(p *ui.Painter, r ui.Rect) {
				if value.Peek() == i {
					p.Border(ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, k.AccentText, 1, theme.ControlRadius)
				}
			})
			ui.Effect(func() {
				value.Get()
				seg.Repaint()
			})
			seg.Children(func() { ui.Text(text).Style(s.SingleLine(true)) })
		}
	})
}
