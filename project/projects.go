package project

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Priority describes urgency; zero means no priority.
type Priority int

const (
	PriorityNone Priority = iota
	PriorityLow
	PriorityMedium
	PriorityHigh
	PriorityUrgent
)

// ProjectMember is a person tasks can be assigned to.
type ProjectMember struct {
	ID   string
	Name string
}

// TaskLabel is a colored tag tasks carry.
type TaskLabel struct {
	ID    string
	Name  string
	Color datetime.EventColor
}

// Subtask is one checklist step of a task.
type Subtask struct {
	ID    string
	Title string
	Done  bool
}

// Task is one unit of project work.
type Task struct {
	// ID is the issue key, as ENG-123.
	ID        string
	Title     string
	Done      bool
	Priority  Priority
	Due       core.Date
	Status    string
	Assignees []string
	Labels    []string
	Subtasks  []Subtask
}

// StatusGroup is the workflow stage a status belongs to.
type StatusGroup int

const (
	StatusBacklog StatusGroup = iota
	StatusUnstarted
	StatusStarted
	StatusCompleted
	StatusCanceled
)

// WorkflowStatus is one workflow state.
type WorkflowStatus struct {
	ID    string
	Name  string
	Group StatusGroup
}

// projectCheckPriority panics on an unknown priority.
func projectCheckPriority(p Priority) {
	if p < PriorityNone || p > PriorityUrgent {
		panic(fmt.Sprintf("mujica: Priority %d out of range", p))
	}
}

// projectMember resolves a member ID or panics.
func projectMember(members []ProjectMember, id string) ProjectMember {
	i := slices.IndexFunc(members, func(m ProjectMember) bool { return m.ID == id })
	if i < 0 {
		panic(fmt.Sprintf("mujica: unknown member %q", id))
	}
	return members[i]
}

// projectLabel resolves a label ID or panics.
func projectLabel(labels []TaskLabel, id string) TaskLabel {
	i := slices.IndexFunc(labels, func(l TaskLabel) bool { return l.ID == id })
	if i < 0 {
		panic(fmt.Sprintf("mujica: unknown label %q", id))
	}
	return labels[i]
}

// projectStatus resolves a status ID or panics.
func projectStatus(statuses []WorkflowStatus, id string) WorkflowStatus {
	i := slices.IndexFunc(statuses, func(s WorkflowStatus) bool { return s.ID == id })
	if i < 0 {
		panic(fmt.Sprintf("mujica: unknown status %q", id))
	}
	return statuses[i]
}

// projectDueText formats a date relative to today.
func projectDueText(due, today core.Date, done bool) (string, bool) {
	core.DatetimeCheckDate("project due", due)
	if due.IsZero() {
		return "", false
	}
	days := int(due.Civil().Sub(today.Civil()).Hours() / 24)
	switch {
	case days < 0 && !done:
		return core.CalendarCount("projects.overdue", -days), true
	case days == 0:
		return core.Msg("projects.due_today"), false
	case days == 1:
		return core.Msg("projects.due_tomorrow"), false
	}
	return fmt.Sprintf(core.Msg("projects.due"), core.DatetimeMonthName(due.Month), due.Day), false
}

// projectBar draws a named completion bar.
func projectBar[L ui.StringValue](frac func() float64, label L) ui.Element {
	k := core.Tokens()
	bar := ui.Box().Style(s.Height(6), s.Width(s.Fill)).Role(ui.RoleProgress).Label(label).
		Description(func() string { return fmt.Sprintf("%d%%", int(frac()*100)) })
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, k.Border, 3)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(frac()), H: r.H}, k.AccentText, 3)
	})
	ui.Effect(func() {
		frac()
		bar.Repaint()
	})
	return bar
}

// projectRequire panics on a nil argument of a component.
func projectRequire(component, label, what string, value any) {
	if !core.IsNil(value) {
		return
	}
	if label == "" {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", component, what))
	}
	panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", component, label, what))
}

// projectRow follows one item by ID and keeps the last one seen while its row leaves.
func projectRow[T any](byID *ui.Memo[map[string]T], id string) func() T {
	var last T
	return func() T {
		if v, ok := byID.Get()[id]; ok {
			last = v
		}
		return last
	}
}

// projectMirror is a signal that follows get; a child edits it.
func projectMirror[T any](get func() T, equal func(a, b T) bool) *ui.Signal[T] {
	var first T
	out := ui.NewSignalFunc(first, nil)
	ui.WatchFunc(get, func(v, _ T) { out.Set(v) }, equal)
	return out
}

func projectSame[T comparable](a, b T) bool { return a == b }

// projectAvatars shows the members holding a task.
func projectAvatars(ids func() []string, members []ProjectMember, max int, size float32) {
	items := func() []display.AvatarItem {
		out := make([]display.AvatarItem, len(ids()))
		for i, id := range ids() {
			out[i] = display.AvatarItem{ID: id, Name: projectMember(members, id).Name}
		}
		return out
	}
	ui.Show(func() bool { return len(ids()) > 0 }, func() {
		display.AvatarGroup(items, display.AvatarGroupOptions{Max: max, Size: size})
	})
}

// projectCaption is caption-sized text in color.
func projectCaption[L ui.StringValue](text L, color s.Color) ui.Element {
	return ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(color))
}

// projectSnap rounds v to a quarter of a device pixel, the cache grid of paths.
func projectSnap(p *ui.Painter, v float32) float32 {
	g := 4 * p.Scale()
	return float32(math.Round(float64(v*g))) / g
}
