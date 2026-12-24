package project

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TaskItemOptions configure a TaskItem.
type TaskItemOptions struct {
	Members []ProjectMember
	// Today anchors the overdue mark; zero uses the system clock.
	Today core.Date
	// OnOpen runs as the user activates the title.
	OnOpen func()
}

// TaskItem displays task fields with completion and inline editing.
func TaskItem(task *ui.Signal[Task], opts TaskItemOptions) ui.Element {
	projectRequire("TaskItem", "", "task", task)
	ui.Effect(func() {
		t := task.Get()
		projectCheckPriority(t.Priority)
		core.DatetimeCheckDate("project due", t.Due)
		for _, id := range t.Assignees {
			projectMember(opts.Members, id)
		}
	})
	k := core.Tokens()
	d := core.Density()
	today := core.DatetimeToday(opts.Today)
	title := func() string { return task.Get().Title }
	row := ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*3), s.Align(s.Center), s.PaddingX(d.Unit()*2),
		s.Hover(s.Background(k.SurfaceHover))).Role(ui.RoleListItem).Label(title)
	done := projectMirror(func() bool { return task.Get().Done }, projectSame[bool])
	editing, draft := ui.NewSignal(false), ui.NewSignal("")
	off := core.Disabled(row)
	ui.AfterFrame(func() {
		if editing.Peek() && off() {
			editing.Set(false)
		}
	})
	edit := func(t Task, what string) {
		task.Set(t)
		row.SetChanged()
		slog.Debug("mujica: task_item "+what, "id", t.ID)
	}
	start := func() {
		draft.Set(task.Peek().Title)
		editing.Set(true)
	}
	return row.Children(func() {
		input.Checkbox(done, "", input.CheckboxOptions{}).Label(title).OnChange(func() {
			t := task.Peek()
			t.Done = done.Peek()
			edit(t, "done")
		})
		ui.Show(editing, func() {
			save := func() {
				name := strings.TrimSpace(draft.Peek())
				if name == "" {
					return
				}
				editing.Set(false)
				if t := task.Peek(); t.Title != name {
					t.Title = name
					edit(t, "rename")
				}
			}
			box, in := input.TextInput(draft, input.TextInputOptions{Label: core.Msg("task_item.rename"), OnSubmit: save})
			box.Style(s.Grow(1))
			in.AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key != ui.KeyEscape || ev.Mods != 0 {
					return false
				}
				editing.Set(false)
				return true
			})
		}, func() { taskItemTitle(task, start, opts.OnOpen) })
		PriorityIndicator(func() Priority { return task.Get().Priority }, PriorityIndicatorOptions{IconOnly: true})
		ui.DynamicOn(func() projectNote {
			t := task.Get()
			text, late := projectDueText(t.Due, today(), t.Done)
			if late {
				return projectNote{text: text, fg: k.Danger}
			}
			return projectNote{text: text, fg: k.TextMuted}
		}, func(n projectNote) {
			if n.text != "" {
				projectCaption(n.text, n.fg).Style(s.SingleLine(true), s.NoShrink(true))
			}
		})
		projectAvatars(func() []string { return task.Get().Assignees }, opts.Members, 2, 24)
	})
}

// taskItemTitle opens on a click and edits on a double click or F2.
func taskItemTitle(task *ui.Signal[Task], edit, open func()) {
	k := core.Tokens()
	name := func() string { return task.Get().Title }
	title := ui.ButtonBase().OnClick(func() {
		if open != nil {
			open()
		}
	})
	title.Style(s.Grow(1), s.Shrink(1), s.Justify(s.Start), s.MinHeight(theme.MinHitSize), s.Radius(theme.ControlRadius)).Label(name)
	title.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
			edit()
		}
	})
	title.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyF2 || ev.Mods != 0 {
			return false
		}
		edit()
		return true
	})
	title.Children(func() {
		closed := func() bool { return task.Get().Done }
		ui.Text(name).Style(s.SingleLine(true), s.Ellipsis("…"), s.TextColor(k.Text), s.When(closed, s.Strikethrough(true), s.TextColor(k.TextMuted)))
	})
}
