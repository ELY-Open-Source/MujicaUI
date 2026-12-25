package feedback

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// EvalCase is one evaluation case and its outcome.
type EvalCase struct {
	ID     string
	Name   string
	Score  float64
	Passed bool
}

// EvalResultTableOptions configure an EvalResultTable.
type EvalResultTableOptions struct {
	// Decimals of scores; zero means 2.
	Decimals int
	// Status and Error follow, as a DataTable's.
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// Version follows and changes when cases are edited in place.
	Version func() int
	// Sort is the table's order; nil is the table's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnDiff runs with the case to show differences for.
	OnDiff func(id string)
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EvalCase)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}

// EvalResultTable lists scored cases with a pass summary; selected is the chosen case.
func EvalResultTable[V ui.ListValue[EvalCase]](selected *ui.Signal[string], cases V, opts EvalResultTableOptions) ui.Element {
	if opts.Decimals < 0 {
		panic("mujica: EvalResultTable Decimals is negative")
	}
	if selected == nil {
		panic("mujica: EvalResultTable requires non-nil selected")
	}
	if core.IsNil(cases) {
		panic("mujica: EvalResultTable requires non-nil cases")
	}
	dec := opts.Decimals
	if dec == 0 {
		dec = 2
	}
	read, version := core.List[EvalCase](cases), option(opts.Version)
	type summary struct {
		all    []EvalCase
		passed int
	}
	sum := ui.NewMemoFunc(func() *summary {
		version()
		all, passed := read(), 0
		seen := make(map[string]bool, len(all))
		for _, ec := range all {
			if ec.ID == "" || seen[ec.ID] || math.IsNaN(ec.Score) || math.IsInf(ec.Score, 0) {
				panic("mujica: EvalCase needs a unique ID and finite Score")
			}
			seen[ec.ID] = true
			if ec.Passed {
				passed++
			}
		}
		return &summary{all, passed}
	}, nil)
	k := core.Tokens()
	u := core.Density().Unit()
	pass, fail := core.Msg("eval_result_table.pass"), core.Msg("eval_result_table.fail")
	verdict := func(ec EvalCase) string {
		if ec.Passed {
			return pass
		}
		return fail
	}
	diff, view := core.Msg("eval_result_table.diff"), core.Msg("eval_result_table.view")
	cols := []data.DataColumn[EvalCase]{
		{ID: "name", Title: core.Msg("eval_result_table.case"), Sortable: true, Compare: func(a, b EvalCase) int { return cmp.Compare(a.Name, b.Name) }, Text: func(e EvalCase) string { return e.Name }},
		{ID: "score", Title: core.Msg("eval_result_table.score"), Width: 90, Align: s.End, Sortable: true, Compare: func(a, b EvalCase) int { return cmp.Compare(a.Score, b.Score) },
			Text: func(e EvalCase) string { return strconv.FormatFloat(e.Score, 'f', dec, 64) }},
		{ID: "result", Title: core.Msg("eval_result_table.result"), Width: 110, Sortable: true,
			Compare: func(a, b EvalCase) int { return cmp.Compare(evalRank(a), evalRank(b)) }, Text: verdict,
			Cell: func(e EvalCase) {
				icon, col := "circle-check", k.Success
				if !e.Passed {
					icon, col = "circle-x", k.Danger
				}
				ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(col)).Children(func() {
					ui.Icon(icons.Must(icon)).Style(s.Size(14, 14))
					ui.Text(verdict(e)).Style(s.FontWeight(600))
				})
			}},
		{ID: "diff", Title: "", Width: 48, Text: func(EvalCase) string { return "" },
			Cell: func(e EvalCase) {
				core.IconAction(icons.Must("arrow-left-right"), fmt.Sprintf(diff, e.Name), func() {
					slog.Debug("mujica: eval result diff", "case", e.ID)
					if opts.OnDiff != nil {
						opts.OnDiff(e.ID)
					}
				}).Tooltip(view)
			}},
	}
	line, empty := core.Msg("eval_result_table.summary"), core.Msg("eval_result_table.empty")
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2))
	return col.Children(func() {
		ui.Show(func() bool { return len(sum.Get().all) > 0 }, func() {
			ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Role(ui.RoleStatus).Children(func() {
				ui.Text(func() string { return fmt.Sprintf(line, sum.Get().passed, len(sum.Get().all)) }).Style(s.FontWeight(600))
				bar := ui.Box().Style(s.Height(6), s.Width(160), s.Radius(1)).Role(ui.RoleNone)
				bar.Draw(func(p *ui.Painter, r ui.Rect) {
					th := p.Theme()
					p.Fill(r, th.Resolve(k.Danger).Mix(th.Resolve(k.Surface), 0.6), 1)
					now := ui.Untrack(sum.Get)
					if len(now.all) > 0 {
						p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(now.passed) / float32(len(now.all)), H: r.H}, k.Success, 1)
					}
				})
				ui.Effect(func() {
					sum.Get()
					bar.Repaint()
				})
			})
		})
		t := data.DataTable(selected, func() []EvalCase { return sum.Get().all }, data.DataTableOptions[EvalCase, string]{Columns: cols,
			Key: func(e EvalCase) string { return e.ID }, Empty: func() string { return empty }, Status: opts.Status, Error: opts.Error, OnRetry: opts.OnRetry,
			Version: opts.Version, Sort: opts.Sort, OnSubmit: opts.OnSubmit, OnSort: opts.OnSort})
		t.Style(s.Grow(1))
		t.OnChange(func() { col.SetChanged() })
	})
}

func evalRank(e EvalCase) int {
	if e.Passed {
		return 1
	}
	return 0
}
