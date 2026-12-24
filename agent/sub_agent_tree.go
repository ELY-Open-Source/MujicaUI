package agent

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SubAgent is one agent in a hierarchy.
type SubAgent struct {
	ID       string
	Name     string
	Task     string
	State    AgentState
	Children []SubAgent
}

// SubAgentTreeOptions configure a SubAgentTree.
type SubAgentTreeOptions struct {
	Still bool
}

// SubAgentTree shows nested agents and their states.
func SubAgentTree[V ui.ListValue[SubAgent]](roots V, opts SubAgentTreeOptions) ui.Element {
	read := core.List[SubAgent](roots)
	if read == nil {
		panic("mujica: SubAgentTree requires non-nil roots")
	}
	type tree struct {
		roots []string
		byID  map[string]SubAgent
		kids  map[string][]string
	}
	all := ui.NewMemoFunc(func() tree {
		t := tree{byID: map[string]SubAgent{}, kids: map[string][]string{}}
		var walk func([]SubAgent) []string
		walk = func(list []SubAgent) []string {
			var ids []string
			for _, a := range list {
				if _, twin := t.byID[a.ID]; a.ID == "" || a.Name == "" || twin {
					panic(fmt.Sprintf("mujica: SubAgentTree agent %q needs a unique ID and a Name", a.ID))
				}
				t.byID[a.ID] = a
				ids = append(ids, a.ID)
				if kids := walk(a.Children); kids != nil {
					t.kids[a.ID] = kids
				}
			}
			return ids
		}
		t.roots = walk(read())
		return t
	}, nil)
	open := ui.NewSet[string]()
	chosen := ui.NewSignal("")
	root := ui.Column().Style(s.NoShrink(true))
	toggle := func(id string) {
		if all.Peek().kids[id] == nil {
			return
		}
		if open.Has(id) {
			open.Delete(id)
		} else {
			open.Add(id)
		}
	}
	// Only the user changes what is open.
	ui.Watch(func() string {
		ids := slices.Clone(open.Keys())
		slices.Sort(ids)
		return strings.Join(ids, "\x00")
	}, func(string, string) {
		slog.Debug("mujica: sub_agent_tree toggle", "open", open.Len())
		root.SetChanged()
	})
	return root.Children(func() {
		t := ui.TreeBase(func() []string { return all.Get().roots }, agentSame, func(id string) []string { return all.Get().kids[id] },
			func(id string, r ui.TreeRow) {
				var last SubAgent
				subAgentRow(func() SubAgent {
					if a, ok := all.Get().byID[id]; ok {
						last = a
					}
					return last
				}, r, opts.Still, func() {
					// A click chooses the row and folds it.
					chosen.Set(id)
					toggle(id)
				})
			}).Expanded(open).Select(chosen).RowLabel(func(id string) string {
			a := all.Get().byID[id]
			return a.Name + ", " + agentWord(a.State)
		})
		t.SelectionColor(core.Tokens().SurfaceHover)
		t.Element.OnKey(func(e ui.KeyEvent) bool {
			if e.Mods != 0 || e.Key != ui.KeyEnter && e.Key != ui.KeySpace {
				return false
			}
			toggle(chosen.Peek())
			return true
		})
	})
}

// subAgentRow builds the content of one row.
func subAgentRow(agent func() SubAgent, r ui.TreeRow, still bool, click func()) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	format := core.Msg("sub_agent_tree.children")
	state := func() AgentState { return agent().State }
	parent := func() bool { return len(agent().Children) > 0 }
	ui.Row().Style(s.Grow(1), s.Gap(u*2), s.Align(s.Center), s.MinHeight(d.ControlHeight()), s.Radius(theme.ControlRadius),
		s.Padding(0, u*2), s.PaddingLeft(func() float32 { return u*2 + float32(r.Depth())*u*5 }), s.Hover(s.Background(k.SurfaceHover))).OnClick(click).
		Children(func() {
			ui.Box().Style(s.Size(14, 14), s.NoShrink(true)).Children(func() {
				ui.Show(parent, func() {
					ui.Icon(icons.Must("chevron-right")).Style(s.Size(14, 14), s.TextColor(k.TextMuted), s.When(r.Expanded, s.Rotate(90)))
				})
			})
			agentMark(state, 16, still)
			ui.Text(func() string { return agent().Name }).Style(s.FontWeight(600), s.SingleLine(true), s.NoShrink(true))
			ui.Text(func() string { return agent().Task }).
				Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true), s.Grow(1), s.Shrink(1))
			AgentCaption(func() string { return agentWord(state()) })
			ui.Show(parent, func() {
				AgentCaption(func() string { return fmt.Sprintf(format, len(agent().Children)) })
			})
		})
}
