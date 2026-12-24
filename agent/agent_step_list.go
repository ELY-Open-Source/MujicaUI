package agent

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AgentStep is one step of an agent run.
type AgentStep struct {
	ID       string
	Title    string
	Detail   string
	State    AgentState
	Duration time.Duration
}

// AgentStepListOptions configure an AgentStepList.
type AgentStepListOptions struct {
	Still bool
	// OnRetry hears the failed step to retry.
	OnRetry func(id string)
	// OnToggle hears the step whose detail toggled.
	OnToggle func(id string)
}

// AgentStepList is a step timeline with details and retries.
func AgentStepList[V ui.ListValue[AgentStep]](steps V, opts AgentStepListOptions) ui.Element {
	read := core.List[AgentStep](steps)
	if read == nil {
		panic("mujica: AgentStepList requires non-nil steps")
	}
	checked := ui.NewMemoFunc(func() []AgentStep {
		v := read()
		seen := make(map[string]bool, len(v))
		for i, step := range v {
			if step.ID == "" || step.Title == "" || seen[step.ID] {
				panic(fmt.Sprintf("mujica: AgentStepList step %d needs a unique ID and a Title", i))
			}
			seen[step.ID] = true
		}
		return v
	}, nil)
	ids, at := agentByID(checked.Get, func(step AgentStep) string { return step.ID })
	current := ui.NewMemo(func() string {
		for _, step := range checked.Get() {
			if step.State == AgentRunning || step.State == AgentWaiting || step.State == AgentPlanning {
				return step.ID
			}
		}
		return ""
	})
	open := ui.NewSet[string]()
	ui.Watch(func() string { return strings.Join(ids(), "\x00") }, func(string, string) {
		for _, id := range open.Keys() {
			if !slices.Contains(ui.Untrack(ids), id) {
				open.Delete(id)
			}
		}
	})
	root := ui.Column().Style(s.NoShrink(true)).FocusGroup(ui.Vertical)
	return root.Children(func() {
		ui.For(ids, agentSame, func(id string) {
			agentStepRow(id, at(id), func() (int, int) {
				all := ids()
				return slices.Index(all, id), len(all)
			}, func() bool { return current.Get() == id }, open, opts)
		})
	})
}

// agentStepRail joins the marks; it is drawn, not focusable.
func agentStepRail(state func() AgentState, place func() (int, int), still bool) {
	k := core.Tokens()
	top := (core.Density().ControlHeight() - 18) / 2 // centers the mark on the step header
	rail := ui.Column().Style(s.Width(20), s.NoShrink(true), s.Align(s.Center))
	rail.Draw(func(p *ui.Painter, rc ui.Rect) {
		i := ui.Untrack(func() int { i, _ := place(); return i })
		n := ui.Untrack(func() int { _, n := place(); return n })
		x := agentSnap(p, rc.X+rc.W/2)
		if i > 0 {
			p.Line(x, rc.Y, x, rc.Y+top-3, 1, k.ControlBorder)
		}
		if i < n-1 {
			p.Line(x, rc.Y+top+21, x, rc.Y+rc.H, 1, k.ControlBorder)
		}
	}).Children(func() {
		ui.Box().Style(s.Height(top))
		agentMark(state, 18, still)
	})
	ui.Effect(func() {
		place()
		rail.Repaint()
	})
}

// agentStepRow builds one step.
func agentStepRow(id string, step func() AgentStep, place func() (int, int), current func() bool, open *ui.Set[string], opts AgentStepListOptions) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	state := func() AgentState { return step().State }
	title := func() string { return step().Title }
	detail := func() string { return step().Detail }
	ui.Row().Style(s.Gap(u*3), s.Align(s.Stretch)).Children(func() {
		agentStepRail(state, place, opts.Still)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u), s.Padding(0, 0, u*2, 0)).Children(func() {
			head := ui.ButtonBase().Style(s.Justify(s.Start), s.Gap(u*2), s.MinHeight(d.ControlHeight()), s.Padding(0, u*2),
				s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)),
				s.When(current, s.Background(k.Selection), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText))).
				Label(func() string { return title() + ", " + agentWord(state()) })
			head.OnClick(func() {
				if step().Detail == "" {
					return
				}
				if open.Has(id) {
					open.Delete(id)
				} else {
					open.Add(id)
				}
				slog.Debug("mujica: agent_step_list event", "toggled", id)
				if opts.OnToggle != nil {
					opts.OnToggle(id)
				}
			})
			head.Children(func() {
				ui.Text(title).Style(s.FontWeight(600), s.Grow(1), s.Shrink(1))
				ui.Show(current, func() { AgentCaption(core.Msg("agent_step_list.current")) })
				AgentCaption(func() string { return agentWord(state()) })
				ui.Show(func() bool { return state() == AgentDone || state() == AgentFailed }, func() {
					AgentCaption(func() string { return AgentDuration(step().Duration) })
				})
				ui.Show(func() bool { return detail() != "" }, func() {
					ui.DynamicOn(func() bool { return open.Has(id) }, func(on bool) {
						chev := "chevron-right"
						if on {
							chev = "chevron-down"
						}
						ui.Icon(icons.Must(chev)).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
					})
				})
			})
			ui.Show(func() bool { return open.Has(id) && detail() != "" }, func() {
				ui.Text(detail).Style(s.TextColor(k.TextMuted), s.Padding(0, u*2)).Selectable()
			})
			ui.Show(func() bool { return state() == AgentFailed }, func() {
				ui.Row().Children(func() {
					AgentToggle(core.Msg("agent_step_list.retry"), "refresh-cw", func() {
						slog.Debug("mujica: agent_step_list event", "retry", id)
						if opts.OnRetry != nil {
							opts.OnRetry(id)
						}
					})
				})
			})
		})
	})
}
