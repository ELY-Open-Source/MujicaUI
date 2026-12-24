package project

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TaskDetailPanelOptions configure a TaskDetailPanel.
type TaskDetailPanelOptions struct {
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	// Activity builds the caller's activity log below the fields.
	Activity func()
	// Today anchors the due date; zero uses the system clock.
	Today core.Date
	// OnClose runs on Close or Escape.
	OnClose func()
}

// TaskDetailPanel edits task fields and hosts an activity slot.
func TaskDetailPanel(task *ui.Signal[Task], opts TaskDetailPanelOptions) ui.Element {
	projectRequire("TaskDetailPanel", "", "task", task)
	ui.Effect(func() { projectStatus(opts.Statuses, task.Get().Status) })
	k := core.Tokens()
	d := core.Density()
	panel := ui.Column().Style(s.Gap(d.Unit()*4), s.Padding(d.Unit()*4), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Radius(theme.CardRadius)).Role(ui.RoleGroup).
		Label(func() string { t := task.Get(); return t.ID + " " + t.Title })
	close := func() {
		slog.Debug("mujica: task_detail_panel close", "id", task.Peek().ID)
		if opts.OnClose != nil {
			opts.OnClose()
		}
	}
	panel.OnShortcut(0, ui.KeyEscape, close)
	return panel.Children(func() {
		ui.DynamicOn(func() string { return task.Get().ID }, func(id string) { taskDetailFields(panel, task, id, close, opts) })
	})
}

// taskBind makes a signal of one field and writes the user's edits of child back.
func taskBind[T any](panel ui.Element, task *ui.Signal[Task], get func(Task) T, set func(*Task, T), equal func(a, b T) bool) (*ui.Signal[T], func()) {
	field := projectMirror(func() T { return get(task.Get()) }, equal)
	return field, func() {
		t := task.Peek()
		set(&t, field.Peek())
		task.Set(t)
		slog.Debug("mujica: task_detail_panel change", "id", t.ID)
		panel.SetChanged()
	}
}

// taskDetailFields builds the fields of the task id.
func taskDetailFields(panel ui.Element, task *ui.Signal[Task], id string, close func(), opts TaskDetailPanelOptions) {
	k := core.Tokens()
	d := core.Density()
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		IssueIdBadge(id, IssueIdBadgeOptions{Copyable: true})
		ui.Spacer()
		core.IconAction(icons.Must("x"), core.Msg("task_detail_panel.close"), close)
	})
	title, titled := taskBind(panel, task, func(t Task) string { return t.Title }, func(t *Task, v string) { t.Title = v }, projectSame[string])
	box, in := input.TextInput(title, input.TextInputOptions{Label: core.Msg("task_detail_panel.title")})
	in.Style(s.Font(theme.SerifFont))
	box.OnChange(titled)
	taskField(core.Msg("task_detail_panel.status"), func() {
		v, edit := taskBind(panel, task, func(t Task) string { return t.Status }, func(t *Task, v string) { t.Status = v }, projectSame[string])
		StatusSelect(v, opts.Statuses, StatusSelectOptions{}).OnChange(edit)
	})
	taskField(core.Msg("task_detail_panel.priority"), func() {
		prios := make([]input.SelectOption[Priority], 0, 5)
		for p := PriorityUrgent; p >= PriorityNone; p-- {
			prios = append(prios, input.SelectOption[Priority]{Value: p, Label: PriorityName(p)})
		}
		v, edit := taskBind(panel, task, func(t Task) Priority { return t.Priority }, func(t *Task, v Priority) { t.Priority = v }, projectSame[Priority])
		input.Select(v, prios, input.SelectOptions{Label: core.Msg("task_detail_panel.priority")}).OnChange(edit)
	})
	taskField(core.Msg("assignee_picker.label"), func() {
		v, edit := taskBind(panel, task, func(t Task) []string { return t.Assignees }, func(t *Task, v []string) { t.Assignees = v }, slices.Equal[[]string])
		AssigneePicker(v, opts.Members, AssigneePickerOptions{}).OnChange(edit)
	})
	taskField(core.Msg("due_date_picker.label"), func() {
		v, edit := taskBind(panel, task, func(t Task) core.Date { return t.Due }, func(t *Task, v core.Date) { t.Due = v }, projectSame[core.Date])
		due, _ := DueDatePicker(v, DueDatePickerOptions{Done: func() bool { return task.Get().Done }, Today: opts.Today})
		due.OnChange(edit)
	})
	taskField(core.Msg("label_manager.label"), func() {
		options := make([]input.SelectOption[string], len(opts.Labels))
		for i, l := range opts.Labels {
			options[i] = input.SelectOption[string]{Value: l.ID, Label: l.Name}
		}
		v, edit := taskBind(panel, task, func(t Task) []string { return t.Labels }, func(t *Task, v []string) { t.Labels = v }, slices.Equal[[]string])
		input.MultiSelect(v, options, input.MultiSelectOptions{Label: core.Msg("label_manager.label")}).OnChange(edit)
	})
	subs, edit := taskBind(panel, task, func(t Task) []Subtask { return t.Subtasks }, func(t *Task, v []Subtask) { t.Subtasks = v }, slices.Equal[[]Subtask])
	SubtaskList(subs, SubtaskListOptions{}).OnChange(edit)
	if opts.Activity != nil {
		ui.Box().Style(s.Height(16), s.Width(s.Fill)).Draw(func(p *ui.Painter, rr ui.Rect) { internal.RuleDiamond(p, rr, 8, 6, k.Ornament) })
		ui.Text(core.Msg("task_detail_panel.activity")).Style(s.Font(theme.SerifFont), s.TextColor(k.Text))
		opts.Activity()
	}
}

// taskField puts a caption above a control.
func taskField(label string, control func()) {
	ui.Column().Style(s.Gap(core.Density().Unit())).Children(func() {
		projectCaption(label, core.Tokens().TextMuted)
		control()
	})
}
