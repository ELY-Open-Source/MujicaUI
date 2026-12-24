package agent

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PlanItem is a plan task: pending, running, done or skipped.
type PlanItem struct {
	ID    string
	Text  string
	State AgentState
}

// AgentPlanOptions configure an AgentPlan.
type AgentPlanOptions struct {
	// Title heads the checklist; empty uses "Plan".
	Title string
	Still bool
}

// agentGone takes out of a disabled plan what only edits it.
var agentGone = s.Disabled(s.Invisible(true), s.Position(s.Absolute))

// AgentPlan is a live checklist with skip, restore and add.
func AgentPlan(items *ui.Signal[[]PlanItem], opts AgentPlanOptions) ui.Element {
	if items == nil {
		panic("mujica: AgentPlan needs items")
	}
	checked := ui.NewMemoFunc(func() []PlanItem {
		v := items.Get()
		agentPlanCheck(v)
		return v
	}, nil)
	ids, at := agentByID(checked.Get, func(it PlanItem) string { return it.ID })
	u := core.Density().Unit()
	title := opts.Title
	if title == "" {
		title = core.Msg("agent_plan.title")
	}
	format := core.Msg("agent_plan.progress")
	count := func() (done, counted int) {
		for _, it := range checked.Get() {
			if it.State != AgentSkipped {
				counted++
			}
			done += agentB2I(it.State == AgentDone)
		}
		return done, counted
	}
	progress := func() string {
		done, counted := count()
		return fmt.Sprintf(format, done, counted)
	}
	frac := func() float64 {
		done, counted := count()
		if counted == 0 {
			return 0
		}
		return float64(done) / float64(counted)
	}
	root := AgentCard().Label(title)
	edit := func(change func([]PlanItem) []PlanItem) {
		next := change(slices.Clone(items.Peek()))
		items.Set(next)
		slog.Debug("mujica: agent_plan change", "items", len(next))
		root.SetChanged()
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.Grow(1))
			AgentCaption(progress)
		})
		agentBar(frac, progress)
		ui.For(ids, agentSame, func(id string) {
			agentPlanRow(at(id), opts.Still, func(state AgentState) {
				edit(func(list []PlanItem) []PlanItem {
					for i := range list {
						if list[i].ID == id {
							list[i].State = state
						}
					}
					return list
				})
			})
		})
		agentPlanAdd(func(text string) {
			edit(func(list []PlanItem) []PlanItem {
				return append(list, PlanItem{ID: agentPlanID(list), Text: text})
			})
		})
	})
}

func agentPlanCheck(items []PlanItem) {
	seen := map[string]bool{}
	for i, it := range items {
		if it.ID == "" || seen[it.ID] {
			panic(fmt.Sprintf("mujica: AgentPlan item %d needs a unique ID", i))
		}
		switch it.State {
		case AgentPending, AgentRunning, AgentDone, AgentSkipped:
		default:
			panic(fmt.Sprintf("mujica: AgentPlan item %q has state %v", it.ID, it.State))
		}
		seen[it.ID] = true
	}
}

// agentPlanRow builds one item; set reports a user change of its state.
func agentPlanRow(item func() PlanItem, still bool, set func(AgentState)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	state := ui.NewMemo(func() AgentState { return item().State })
	text := func() string { return item().Text }
	done := ui.NewSignal(ui.Untrack(state.Get) == AgentDone)
	ui.Watch(state.Get, func(v, _ AgentState) { done.Set(v == AgentDone) })
	skipped := func() bool { return state.Get() == AgentSkipped }
	ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinHeight(d.ControlHeight())).Children(func() {
		box := input.Checkbox(done, "", input.CheckboxOptions{}).Label(text).Disabled(skipped)
		box.OnChange(func() {
			if done.Peek() {
				set(AgentDone)
				return
			}
			set(AgentPending)
		})
		ui.Text(text).Style(s.Grow(1), s.Shrink(1), s.When(skipped, s.Strikethrough(true), s.TextColor(k.TextMuted)))
		ui.Show(func() bool { return state.Get() == AgentRunning }, func() {
			agentFixed(AgentRunning, 14, still)
			AgentCaption(core.Msg("agent_plan.doing"))
		})
		skip, restore := core.Msg("agent_plan.skip"), core.Msg("agent_plan.restore")
		label := func() string {
			if skipped() {
				return restore
			}
			return skip
		}
		icon := func() string {
			if skipped() {
				return "refresh-cw"
			}
			return "ban"
		}
		ui.Show(func() bool { return state.Get() != AgentDone }, func() {
			AgentToggle(label, icon, func() {
				if state.Peek() == AgentSkipped {
					set(AgentPending)
					return
				}
				set(AgentSkipped)
			}).Style(agentGone)
		})
	})
}

// agentPlanAdd builds the new-item field; add takes a non-empty submit.
func agentPlanAdd(add func(string)) {
	u := core.Density().Unit()
	draft := ui.NewSignal("")
	blank := func() bool { return strings.TrimSpace(draft.Get()) == "" }
	submit := func() {
		if text := strings.TrimSpace(draft.Peek()); text != "" {
			draft.Set("")
			add(text)
		}
	}
	ui.Row().Style(s.Gap(u*2), s.Align(s.Center), agentGone).Children(func() {
		hint := core.Msg("agent_plan.placeholder")
		field, in := input.TextInput(draft, input.TextInputOptions{Placeholder: hint, Label: hint, OnSubmit: submit})
		field.Style(s.Grow(1))
		input.Button(core.Msg("agent_plan.add"), func() {
			in.Focus() // the button turns off under the focus
			submit()
		}, input.ButtonOptions{Variant: agentVariant(input.Secondary)}).Disabled(blank)
	})
}

// agentPlanID returns an ID no item uses yet.
func agentPlanID(items []PlanItem) string {
	seen := map[string]bool{}
	for _, it := range items {
		seen[it.ID] = true
	}
	for n := len(seen) + 1; ; n++ {
		if id := fmt.Sprintf("item-%d", n); !seen[id] {
			return id
		}
	}
}

func agentVariant(v input.ButtonVariant) func() input.ButtonVariant {
	return func() input.ButtonVariant { return v }
}
