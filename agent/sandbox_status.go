package agent

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SandboxState is a sandbox's lifecycle. The zero value is SandboxStarting.
type SandboxState int

const (
	SandboxStarting SandboxState = iota
	SandboxRunning
	SandboxStopped
	SandboxFailed
)

// SandboxResource is one metered resource, as CPU or memory.
type SandboxResource struct {
	Name        string
	Used, Limit float64
	// Unit follows the numbers, as "GB" or "cores".
	Unit string
}

// SandboxInfo is the sandbox the caller reports.
type SandboxInfo struct {
	Name      string
	State     SandboxState
	Resources []SandboxResource
	// Expires is the shutdown time; zero means none.
	Expires time.Time
}

// SandboxStatusOptions configure a SandboxStatus.
type SandboxStatusOptions struct {
	Still bool
}

// SandboxStatus shows sandbox state, resources and time left.
func SandboxStatus(info func() SandboxInfo, opts SandboxStatusOptions) ui.Element {
	if info == nil {
		panic("mujica: SandboxStatus requires non-nil info")
	}
	states := [...]AgentState{AgentPlanning, AgentRunning, AgentSkipped, AgentFailed}
	now := ui.NewMemoFunc(func() SandboxInfo {
		v := info()
		if v.State < SandboxStarting || v.State > SandboxFailed {
			panic(fmt.Sprintf("mujica: unknown SandboxState %d", int(v.State)))
		}
		for _, r := range v.Resources {
			if r.Name == "" || !(r.Limit > 0) || r.Used < 0 || math.IsNaN(r.Used) || r.Used > r.Limit {
				panic(fmt.Sprintf("mujica: SandboxStatus resource %q needs a name and 0 <= Used <= Limit", r.Name))
			}
		}
		return v
	}, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	words := [...]string{core.Msg("sandbox_status.starting"), core.Msg("sandbox_status.running"),
		core.Msg("sandbox_status.stopped"), core.Msg("sandbox_status.failed")}
	word := func() string { return words[now.Get().State] }
	name := func() string { return now.Get().Name }
	// Resources of one name are told apart by their turn.
	type resource struct {
		name string
		turn int
	}
	resources := func() []resource {
		seen := map[string]int{}
		out := make([]resource, 0, len(now.Get().Resources))
		for _, r := range now.Get().Resources {
			out = append(out, resource{r.Name, seen[r.Name]})
			seen[r.Name]++
		}
		return out
	}
	expires := func() time.Time {
		v := now.Get()
		if v.State == SandboxStopped || v.State == SandboxFailed {
			return time.Time{}
		}
		return v.Expires
	}
	left := agentCountdown(expires, true, nil)
	expired, format := core.Msg("sandbox_status.expired"), core.Msg("sandbox_status.left")
	text := func() string {
		if rest := left(); rest > 0 {
			return fmt.Sprintf(format, AgentDuration(rest.Truncate(time.Second)))
		}
		return expired
	}
	card := AgentCard().Label(func() string { return name() + ", " + word() })
	return card.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(name).Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Shrink(1))
			ui.DynamicOn(func() SandboxState { return now.Get().State }, func(v SandboxState) {
				AgentStatus(func() AgentState { return states[v] }, AgentStatusOptions{Label: words[v], Still: opts.Still})
			})
		})
		ui.For(resources, func(r resource) resource { return r }, func(id resource) {
			var last SandboxResource
			read := func() SandboxResource {
				turn := 0
				for _, r := range now.Get().Resources {
					if r.Name != id.name {
						continue
					}
					if turn == id.turn {
						last = r
					}
					turn++
				}
				return last
			}
			frac := func() float64 { return read().Used / read().Limit }
			ui.Column().Style(s.Gap(u)).Children(func() {
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
					AgentCaption(id.name).Style(s.Grow(1))
					ui.Show(func() bool { return frac() >= 0.9 }, func() {
						ui.Icon(icons.Must("triangle-alert")).Style(s.Size(12, 12), s.TextColor(k.Warning)).Label(core.Msg("sandbox_status.high"))
					})
					ui.Text(func() string {
						r := read()
						return fmt.Sprintf("%s / %s %s", SandboxNum(r.Used), SandboxNum(r.Limit), r.Unit)
					}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.TextColor(k.Text))
				})
				agentBar(frac, func() string { return fmt.Sprintf("%s %.0f%%", id.name, frac()*100) })
			})
		})
		ui.Show(func() bool { return !expires().IsZero() }, func() {
			ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center)).Role(ui.RoleStatus).Label(text).Children(func() {
				ui.Icon(icons.Must("clock")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
				AgentCaption(text)
			})
		})
	})
}

// SandboxNum prints a resource amount with at most one decimal.
func SandboxNum(v float64) string {
	if v == math.Trunc(v) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}
