package project

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Sprint is one iteration: its name, goal and inclusive dates.
type Sprint struct {
	Name       string
	Goal       string
	Start, End core.Date
}

// SprintBoardOptions configure a SprintBoard.
type SprintBoardOptions struct {
	Board KanbanBoardOptions
	// Today counts the days left; zero uses the system clock.
	Today core.Date
}

// SprintBoard combines iteration information, completion and a task board.
func SprintBoard(sprint Sprint, tasks *ui.Signal[[]Task], opts SprintBoardOptions) ui.Element {
	core.DatetimeCheckDate("SprintBoard Start", sprint.Start)
	core.DatetimeCheckDate("SprintBoard End", sprint.End)
	if sprint.Start.IsZero() || sprint.End.Compare(sprint.Start) < 0 {
		panic(fmt.Sprintf("mujica: SprintBoard dates %v..%v are not a span", sprint.Start, sprint.End))
	}
	projectRequire("SprintBoard", sprint.Name, "tasks", tasks)
	k := core.Tokens()
	d := core.Density()
	today := core.DatetimeToday(opts.Today)
	type counts struct{ done, total int }
	count := ui.NewMemo(func() counts {
		var out counts
		for _, t := range tasks.Get() {
			if g := projectStatus(opts.Board.Statuses, t.Status).Group; g != StatusCanceled {
				out.total++
				if g == StatusCompleted {
					out.done++
				}
			}
		}
		return out
	})
	col := ui.Column().Style(s.Gap(d.Unit()*4), s.Grow(1), s.MinHeight(0)).Role(ui.RoleGroup).Label(sprint.Name)
	return col.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*6), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(d.Unit()), s.Grow(1)).Children(func() {
				ui.Text(sprint.Name).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.TextColor(k.Text))
				if sprint.Goal != "" {
					ui.Text(sprint.Goal).Style(s.TextColor(k.TextMuted))
				}
				projectCaption(datetime.WeekViewTitle(sprint.Start, sprint.End), k.TextMuted)
			})
			sprintStat(func() string { return sprintDaysLeft(sprint, today()) }, core.Msg("sprint_board.time"))
			frac := func() float64 {
				if v := count.Get(); v.total > 0 {
					return float64(v.done) / float64(v.total)
				}
				return 0
			}
			ui.Column().Style(s.Width(d.ControlHeight()*5), s.Gap(d.Unit())).Children(func() {
				ui.Text(func() string {
					v := count.Get()
					return fmt.Sprintf(core.Msg("sprint_board.done"), v.done, v.total)
				}).Style(s.TextColor(k.Text), s.FontFeatures("tnum"))
				feedback.Progress(frac, feedback.ProgressOptions{Label: core.Msg("sprint_board.progress")})
			})
		})
		ui.Box().Style(s.Height(12), s.Width(s.Fill)).Draw(func(p *ui.Painter, rr ui.Rect) { internal.RuleDiamond(p, rr, 8, 6, k.Ornament) })
		KanbanBoard(tasks, opts.Board).OnChange(func() { col.SetChanged() })
	})
}

// sprintDaysLeft formats remaining time relative to the iteration.
func sprintDaysLeft(sp Sprint, today core.Date) string {
	switch {
	case today.Compare(sp.Start) < 0:
		return core.CalendarCount("sprint_board.starts_in", int(sp.Start.Civil().Sub(today.Civil()).Hours()/24))
	case today.Compare(sp.End) > 0:
		return core.Msg("sprint_board.ended")
	}
	return core.CalendarCount("sprint_board.left", int(sp.End.Civil().Sub(today.Civil()).Hours()/24)+1)
}

// sprintStat is a figure above its caption.
func sprintStat(value func() string, caption string) {
	k := core.Tokens()
	ui.Column().Style(s.Gap(2)).Role(ui.RoleStatus).Label(func() string { return caption + ": " + value() }).Children(func() {
		ui.Text(value).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.AccentText))
		projectCaption(caption, k.TextMuted)
	})
}
