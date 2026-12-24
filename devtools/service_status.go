package devtools

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ServiceHealth is a service's state. The zero value is ServiceOperational.
type ServiceHealth int

const (
	ServiceOperational ServiceHealth = iota
	ServiceDegraded
	ServiceOutage
)

// ServiceItem is one service the caller reports.
type ServiceItem struct {
	// ID lasts as long as the service.
	ID     string
	Name   string
	Health ServiceHealth
	// Note explains a degraded or down service.
	Note string
}

// ServiceStatusOptions configure a ServiceStatus.
type ServiceStatusOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
}

type serviceSummary struct {
	worst  ServiceHealth
	counts [3]int
}

// ServiceStatus lists service health and an overall summary.
func ServiceStatus[V ui.ListValue[ServiceItem]](services V, opts ServiceStatusOptions) ui.Element {
	if opts.MaxHeight < 0 {
		panic("mujica: ServiceStatus MaxHeight is negative")
	}
	read := core.List[ServiceItem](services)
	if read == nil {
		panic("mujica: ServiceStatus requires non-nil services")
	}
	id := func(it ServiceItem) string { return it.ID }
	all := ui.NewMemoFunc(func() []ServiceItem {
		list := read()
		for i, it := range list {
			if it.Name == "" || it.Health < ServiceOperational || it.Health > ServiceOutage {
				panic(fmt.Sprintf("mujica: ServiceStatus service %d needs a Name and a known Health", i))
			}
		}
		core.Unique(list, id, "mujica: ServiceStatus")
		return list
	}, nil)
	sum := ui.NewMemo(func() serviceSummary {
		var r serviceSummary
		for _, it := range all.Get() {
			r.worst = max(r.worst, it.Health)
			r.counts[it.Health]++
		}
		return r
	})
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 360
	}
	k := core.Tokens()
	u := core.Density().Unit()
	word := func(worst ServiceHealth) string {
		return core.Msg([...]string{"service_status.all_ok", "service_status.some_degraded", "service_status.some_down"}[worst])
	}
	summary := func() string { return word(sum.Get().worst) }
	col := ui.Column().Style(s.NoShrink(true), s.Gap(u*2)).Label(summary)
	return col.Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.Padding(u*3), s.Radius(theme.CardRadius), s.BorderWidth(theme.BorderWidth),
			s.BorderColor(k.Border), s.Background(k.Surface)).Role(ui.RoleStatus).Label(summary).Children(func() {
			ui.DynamicOn(func() ServiceHealth { return sum.Get().worst }, func(worst ServiceHealth) {
				devtoolsSeverity(serviceSeverity(worst), word(worst))
			})
			ui.Box().Style(s.Grow(1))
			agent.AgentCaption(func() string {
				n := sum.Get().counts
				return fmt.Sprintf(core.Msg("service_status.counts"), n[0], n[1], n[2])
			})
		})
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			agent.AgentCaption(core.Msg("service_status.empty"))
		}, func() {
			agent.AgentRows(all, id, serviceRow).Style(s.Shrink(1), s.MaxHeight(maxH), s.Background(k.Surface),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius)).
				Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border})
		})
	})
}

func serviceRow(it ServiceItem) {
	d := core.Density()
	u := d.Unit()
	word := serviceWord(it.Health)
	ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Padding(u, u*3)).
		Label(it.Name + ", " + word).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1)).Children(func() {
			ui.Text(it.Name).Style(s.SingleLine(true))
			if it.Note != "" {
				agent.AgentCaption(it.Note)
			}
		})
		devtoolsSeverity(serviceSeverity(it.Health), word)
	})
}

func serviceSeverity(h ServiceHealth) core.Severity {
	return [...]core.Severity{core.SeveritySuccess, core.SeverityWarning, core.SeverityError}[h]
}

func serviceWord(h ServiceHealth) string {
	return core.Msg([...]string{"service_status.operational", "service_status.degraded", "service_status.outage"}[h])
}
