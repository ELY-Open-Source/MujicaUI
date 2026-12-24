package project

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// IssueCardOptions configure an IssueCard.
type IssueCardOptions struct {
	Statuses []WorkflowStatus
	Members  []ProjectMember
	Labels   []TaskLabel
	// Selected follows and marks the card; nil is unselected.
	Selected func() bool
	// OnOpen runs as the user activates the card.
	OnOpen func()
}

// IssueCard displays task fields in a selectable card.
func IssueCard(task func() Task, opts IssueCardOptions) ui.Element {
	projectRequire("IssueCard", "", "task", task)
	k := core.Tokens()
	d := core.Density()
	status := func() WorkflowStatus {
		t := task()
		projectCheckPriority(t.Priority)
		return projectStatus(opts.Statuses, t.Status)
	}
	selected := func() bool { return opts.Selected != nil && opts.Selected() }
	b := ui.ButtonBase().OnClick(func() {
		slog.Debug("mujica: issue_card open", "id", task().ID)
		if opts.OnOpen != nil {
			opts.OnOpen()
		}
	})
	b.Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Padding(d.Unit()*3), s.Gap(d.Unit()*2), s.Radius(theme.CardRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Background(k.Surface), core.ColorFade,
		s.When(selected, s.Background(k.Selection)),
		s.When(func() bool { return !selected() }, s.Hover(s.Background(k.SurfaceHover), s.BorderColor(k.ControlBorder)))).
		Label(func() string { t := task(); return t.ID + " " + t.Title }).
		Description(func() string {
			return fmt.Sprintf(core.Msg("issue_card.description"), status().Name, PriorityName(task().Priority))
		})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if selected() {
			core.DatetimeSelectedMark(p, r, k.AccentText)
		}
	})
	if opts.Selected != nil {
		marked := ui.NewMemo(selected)
		ui.Effect(func() {
			marked.Get()
			b.Repaint()
		})
	}
	return b.Children(func() {
		var shown Task
		var at WorkflowStatus
		ui.DynamicOn(func() string {
			shown, at = task(), status()
			return fmt.Sprintf("%#v%#v", shown, at)
		}, func(string) { issueCardBody(shown, at, opts) })
	})
}

// issueCardBody builds the fields of one version of a task.
func issueCardBody(task Task, st WorkflowStatus, opts IssueCardOptions) {
	k := core.Tokens()
	d := core.Density()
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
		statusGlyphBox(st.Group)
		ui.Text(task.ID).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Grow(1))
		PriorityIndicator(func() Priority { return task.Priority }, PriorityIndicatorOptions{IconOnly: true})
	})
	title := ui.Text(task.Title).Style(s.TextColor(k.Text), s.MaxLines(2), s.Ellipsis("…"))
	if st.Group == StatusCanceled {
		title.Style(s.Strikethrough(true), s.TextColor(k.TextMuted))
	}
	if len(task.Labels) == 0 && len(task.Assignees) == 0 {
		return
	}
	ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.Wrap(true)).Children(func() {
		for _, id := range task.Labels {
			issueLabelChip(projectLabel(opts.Labels, id))
		}
		ui.Spacer()
		projectAvatars(func() []string { return task.Assignees }, opts.Members, 3, 22)
	})
}

// issueLabelChip displays a label with its color dot.
func issueLabelChip(l TaskLabel) {
	k := core.Tokens()
	d := core.Density()
	col := datetime.EventTone(k, l.Color)
	ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.Padding(1, d.Unit()*1.5), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Children(func() {
		ui.Box().Style(s.Size(8, 8), s.Radius(4), s.Background(col))
		projectCaption(l.Name, k.Text).Style(s.SingleLine(true))
	})
}
