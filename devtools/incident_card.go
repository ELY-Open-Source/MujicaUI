package devtools

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

// IncidentStatus tracks investigation; zero means IncidentInvestigating.
type IncidentStatus int

const (
	IncidentInvestigating IncidentStatus = iota
	IncidentIdentified
	IncidentMonitoring
	IncidentResolved
)

// IncidentImpact tracks severity; zero means ImpactNone.
type IncidentImpact int

const (
	ImpactNone IncidentImpact = iota
	ImpactMinor
	ImpactMajor
	ImpactCritical
)

// IncidentUpdate is one timeline entry, oldest first; ID names its row.
type IncidentUpdate struct {
	ID     string
	At     time.Time
	Status IncidentStatus
	Text   string
}

// Incident is what the caller reports about an incident.
type Incident struct {
	Title   string
	Status  IncidentStatus
	Impact  IncidentImpact
	Started time.Time
	Updates []IncidentUpdate
}

// IncidentCard shows an incident's title, status, impact and update timeline.
func IncidentCard(inc func() Incident) ui.Element {
	if inc == nil {
		panic("mujica: IncidentCard requires non-nil inc")
	}
	id := func(up IncidentUpdate) string { return up.ID }
	now := ui.NewMemoFunc(func() Incident {
		v := inc()
		if v.Title == "" {
			panic("mujica: IncidentCard needs a Title")
		}
		incidentStatusWord(v.Status)
		if v.Impact < ImpactNone || v.Impact > ImpactCritical {
			panic(fmt.Sprintf("mujica: unknown IncidentImpact %d", int(v.Impact)))
		}
		core.Unique(v.Updates, id, fmt.Sprintf("mujica: IncidentCard %q", v.Title))
		return v
	}, nil)
	ui.Effect(func() { now.Get() })
	u := core.Density().Unit()
	card := agent.AgentCard().Label(func() string { return now.Get().Title + ", " + incidentStatusWord(now.Get().Status) })
	return card.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			devtoolsTitle(func() string { return now.Get().Title }).Style(s.Grow(1), s.Shrink(1))
			ui.DynamicOn(func() IncidentStatus { return now.Get().Status }, func(v IncidentStatus) {
				if v == IncidentResolved {
					devtoolsSeverity(core.SeveritySuccess, incidentStatusWord(v))
				} else {
					devtoolsSeverity(core.SeverityWarning, incidentStatusWord(v))
				}
			})
		})
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() IncidentImpact { return now.Get().Impact }, func(v IncidentImpact) {
				sev := [...]core.Severity{core.SeverityInfo, core.SeverityWarning, core.SeverityError, core.SeverityError}[v]
				impact := core.Msg([...]string{"incident_card.none", "incident_card.minor", "incident_card.major", "incident_card.critical"}[v])
				devtoolsSeverity(sev, fmt.Sprintf(core.Msg("incident_card.impact"), impact))
			})
			ui.Show(func() bool { return !now.Get().Started.IsZero() }, func() {
				agent.AgentCaption(func() string {
					return fmt.Sprintf(core.Msg("incident_card.started"), now.Get().Started.Format("2006-01-02 15:04"))
				})
			})
		})
		ui.Show(func() bool { return len(now.Get().Updates) > 0 }, func() {
			agent.AgentRows(func() []IncidentUpdate { return now.Get().Updates }, id, func(up IncidentUpdate) {
				incidentUpdate(up, func() bool {
					all := now.Get().Updates
					return len(all) > 0 && all[len(all)-1].ID == up.ID
				})
			}).Style(s.Shrink(1), s.MaxHeight(320))
		})
	})
}

// incidentUpdate draws one timeline entry on a diamond rail.
func incidentUpdate(up IncidentUpdate, isLast func() bool) {
	k := core.Tokens()
	u := core.Density().Unit()
	last := ui.NewMemo(isLast)
	ui.Row().Style(s.Gap(u*3), s.Align(s.Stretch)).Children(func() {
		rail := ui.Box().Style(s.Width(12), s.NoShrink(true))
		rail.Draw(func(p *ui.Painter, r ui.Rect) {
			cx := r.X + r.W/2
			cy := r.Y + 9
			if !last.Peek() {
				p.Line(cx, cy+5, cx, r.Y+r.H, 1, k.ControlBorder)
			}
			p.FillPath(internal.Diamond(cx, cy, 9), k.Ornament)
		})
		ui.Effect(func() {
			last.Get()
			rail.Repaint()
		})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u/2), s.Padding(0, 0, u*2, 0)).Children(func() {
			ui.Row().Style(s.Gap(u * 2)).Children(func() {
				ui.Text(incidentStatusWord(up.Status)).Style(s.FontWeight(600))
				if !up.At.IsZero() {
					agent.AgentCaption(up.At.Format("15:04"))
				}
			})
			ui.Text(up.Text).Style(s.TextColor(k.TextMuted))
		})
	})
}

func incidentStatusWord(v IncidentStatus) string {
	if v < IncidentInvestigating || v > IncidentResolved {
		panic(fmt.Sprintf("mujica: unknown IncidentStatus %d", int(v)))
	}
	return core.Msg([...]string{"incident_card.investigating", "incident_card.identified", "incident_card.monitoring", "incident_card.resolved"}[v])
}
