package code

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// ProblemSeverity ranks a Problem.
type ProblemSeverity int

const (
	ProblemError ProblemSeverity = iota
	ProblemWarning
	ProblemInfo
)

// Problem is one diagnostic; ID lasts as long as the problem.
type Problem struct {
	ID              string
	Severity        ProblemSeverity
	File            string
	Line, Col       int
	Message, Source string
}

// problemRow is a file header or a problem, which alone has an id to go by.
type problemRow struct {
	file, id string
	head     bool
}

// ProblemsPanelOptions configure a ProblemsPanel.
type ProblemsPanelOptions struct {
	// OnOpen runs with the problem the user opened.
	OnOpen func(Problem)
}

// problemsData is the problems by ID, their counts and the rows that show.
type problemsData struct {
	at     map[string]Problem
	counts [3]int
	rows   []problemRow
}

// ProblemsPanel lists diagnostics grouped by file, without the hidden severities and the folded files' problems.
func ProblemsPanel[V ui.ListValue[Problem]](problems V, hidden *ui.Signal[[3]bool], collapsed *ui.Set[string], opts ProblemsPanelOptions) ui.Element {
	read := core.List[Problem](problems)
	if read == nil {
		panic("mujica: ProblemsPanel requires non-nil problems")
	}
	if hidden == nil || collapsed == nil {
		panic("mujica: ProblemsPanel needs a state")
	}
	data := ui.NewMemoFunc(func() problemsData {
		collapsed.Len()
		return problemsGroup(read(), hidden.Get(), collapsed)
	}, nil)
	ui.Effect(func() { data.Get() })
	d := core.Density()
	root := CodePanel()
	fold := func(file string) {
		collapsed.Toggle(file)
		root.SetChanged()
		slog.Debug("mujica: problems_panel fold", "folded", collapsed.PeekHas(file))
	}
	return root.Children(func() {
		CodeHeader(func() {
			for sv := ProblemError; sv <= ProblemInfo; sv++ {
				on := ui.NewSignal(!hidden.Peek()[sv])
				ui.Watch(func() bool { return !hidden.Get()[sv] }, func(now, _ bool) { on.Set(now) })
				name := func() string { return fmt.Sprintf(core.Msg(problemsKeys[sv]), data.Get().counts[sv]) }
				input.Toggle(on, name, input.ToggleOptions{Icon: icons.Must(problemsIcons[sv])}).OnChange(func() {
					off := hidden.Peek()
					off[sv] = !on.Peek()
					hidden.Set(off)
					root.SetChanged()
					slog.Debug("mujica: problems_panel filter", "severity", sv, "shown", on.Peek())
				})
			}
		})
		ui.Show(func() bool { return len(data.Get().rows) == 0 }, func() {
			CodeCaption(core.Msg("problems_panel.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			chosen := ui.NewSignal(problemRow{})
			list := CodeRows(func() []problemRow { return data.Get().rows }, func(r problemRow) problemRow { return r }, chosen,
				func(r problemRow) { problemsRow(r, data, collapsed, fold) })
			list.RowLabel(func(r problemRow) string {
				if !r.head {
					return data.Peek().at[r.id].Message
				}
				return r.file
			})
			list.OnActivate(func(r problemRow) {
				if r.head {
					fold(r.file)
					return
				}
				p := data.Peek().at[r.id]
				slog.Debug("mujica: problems_panel open", "line", p.Line)
				if opts.OnOpen != nil {
					opts.OnOpen(p)
				}
			})
			list.OnKey(func(ev ui.KeyEvent) bool {
				r := chosen.Peek()
				if ev.Mods != 0 || !r.head || !slices.Contains(data.Peek().rows, r) {
					return false
				}
				if folded := collapsed.PeekHas(r.file); folded && ev.Key == ui.KeyRight || !folded && ev.Key == ui.KeyLeft {
					fold(r.file)
					return true
				}
				return false
			})
		})
	})
}

var (
	problemsKeys  = [3]string{"problems_panel.errors", "problems_panel.warnings", "problems_panel.infos"}
	problemsIcons = [3]string{"circle-x", "triangle-alert", "info"}
)

// problemsGroup counts problems and lists the rows by file, line and column.
func problemsGroup(problems []Problem, hidden [3]bool, collapsed *ui.Set[string]) problemsData {
	core.Unique(problems, func(p Problem) string { return p.ID }, "mujica: ProblemsPanel")
	out := problemsData{at: make(map[string]Problem, len(problems))}
	var shown []Problem
	for _, p := range problems {
		if p.Severity < ProblemError || p.Severity > ProblemInfo {
			panic("mujica: Problem severity out of range")
		}
		out.counts[p.Severity]++
		out.at[p.ID] = p
		if !hidden[p.Severity] {
			shown = append(shown, p)
		}
	}
	slices.SortStableFunc(shown, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})
	for i, p := range shown {
		if i == 0 || shown[i-1].File != p.File {
			out.rows = append(out.rows, problemRow{file: p.File, head: true})
		}
		if !collapsed.Has(p.File) {
			out.rows = append(out.rows, problemRow{file: p.File, id: p.ID})
		}
	}
	return out
}

func problemsRow(r problemRow, data *ui.Memo[problemsData], collapsed *ui.Set[string], fold func(string)) {
	k := core.Tokens()
	if r.head {
		folded := func() bool { return collapsed.Has(r.file) }
		icon := func() *ui.SVG {
			if folded() {
				return icons.Must("chevron-right")
			}
			return icons.Must("chevron-down")
		}
		name := func() string {
			if folded() {
				return fmt.Sprintf(core.Msg("search_panel.unfold"), r.file)
			}
			return fmt.Sprintf(core.Msg("search_panel.fold"), r.file)
		}
		core.IconAction(icon, name, func() { fold(r.file) })
		ui.Text(r.file).Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		return
	}
	type shown struct {
		p  Problem
		ok bool
	}
	ui.DynamicOn(func() shown {
		p, ok := data.Get().at[r.id]
		return shown{p, ok}
	}, func(now shown) {
		// A problem that is gone has no row to draw.
		if !now.ok {
			return
		}
		p := now.p
		col := [3]s.Color{k.Danger, k.Warning, k.Info}[p.Severity]
		ui.Icon(icons.Must(problemsIcons[p.Severity])).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(col), s.Margin(0, 0, 0, 28)).
			Label(core.Msg([3]string{"problems_panel.error", "problems_panel.warning", "problems_panel.info"}[p.Severity]))
		ui.Text(p.Message).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		if p.Source != "" {
			CodeCaption(p.Source).Style(s.NoShrink(true))
		}
		CodeCaption(fmt.Sprintf(core.Msg("problems_panel.at"), p.Line, p.Col)).Style(s.FontFeatures("tnum"), s.NoShrink(true))
	})
}
