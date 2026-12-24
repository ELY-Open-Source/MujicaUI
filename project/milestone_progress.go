package project

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Milestone holds a goal, due date and completion counts.
type Milestone struct {
	Title       string
	Due         core.Date
	Done, Total int
}

// MilestoneProgressOptions configure a MilestoneProgress.
type MilestoneProgressOptions struct {
	// Today anchors the date note; zero uses the system clock.
	Today core.Date
}

// MilestoneProgress shows completion counts, progress and due dates.
func MilestoneProgress(milestone func() Milestone, opts MilestoneProgressOptions) ui.Element {
	projectRequire("MilestoneProgress", "", "milestone", milestone)
	checked := ui.NewMemo(func() Milestone {
		m := milestone()
		core.DatetimeCheckDate("MilestoneProgress Due", m.Due)
		if m.Total < 0 || m.Done < 0 || m.Done > m.Total {
			panic(fmt.Sprintf("mujica: MilestoneProgress %d of %d is not valid", m.Done, m.Total))
		}
		return m
	})
	k := core.Tokens()
	d := core.Density()
	today := core.DatetimeToday(opts.Today)
	frac := func() float64 {
		if m := checked.Get(); m.Total > 0 {
			return float64(m.Done) / float64(m.Total)
		}
		return 0
	}
	pct := func() string { return fmt.Sprintf("%d%%", int(frac()*100)) }
	col := ui.Column().Style(s.Gap(d.Unit()*2), s.Padding(d.Unit()*3), s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(k.Border), s.Background(k.Surface)).Role(ui.RoleGroup).
		Label(func() string { return checked.Get().Title }).Description(pct)
	title := func() string { return checked.Get().Title }
	return col.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Size(12, 12), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), k.Ornament)
			})
			ui.Text(title).Style(s.Font(theme.SerifFont), s.TextColor(k.Text), s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
			ui.Text(pct).Style(s.TextColor(k.AccentText), s.FontFeatures("tnum"))
		})
		projectBar(frac, title)
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			projectCaption(func() string {
				m := checked.Get()
				return fmt.Sprintf(core.Msg("milestone_progress.count"), m.Done, m.Total)
			}, k.TextMuted).Style(s.Grow(1), s.FontFeatures("tnum"))
			reached := func() bool { m := checked.Get(); return m.Total > 0 && m.Done == m.Total }
			projectDueNote(func() core.Date { return checked.Get().Due }, today, reached, core.Msg("milestone_progress.reached"))
		})
	})
}
