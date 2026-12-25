package finance

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScreenerField is a numeric column conditions test.
type ScreenerField struct {
	ID, Label string
	Decimals  int
}

// ScreenerOp compares a row's value with a condition's.
type ScreenerOp int

const (
	ScreenerAbove ScreenerOp = iota
	ScreenerAtLeast
	ScreenerBelow
	ScreenerAtMost
	ScreenerEqual
)

var screenerOps = [5]string{">", "≥", "<", "≤", "="}

// ScreenerCondition is one test: Field Op Value.
type ScreenerCondition struct {
	// ID identifies the condition; unique.
	ID    int
	Field string
	Op    ScreenerOp
	Value float64
}

// ScreenerRow is one instrument and its field values; ID is stable.
type ScreenerRow struct {
	ID           string
	Symbol, Name string
	Values       map[string]float64
}

// ScreenerMatch reports whether row passes every condition.
func ScreenerMatch(row ScreenerRow, conds []ScreenerCondition) bool {
	for _, cd := range conds {
		v, ok := row.Values[cd.Field]
		if !ok || math.IsNaN(v) {
			return false
		}
		pass := [5]bool{v > cd.Value, v >= cd.Value, v < cd.Value, v <= cd.Value, v == cd.Value}
		if cd.Op < ScreenerAbove || cd.Op > ScreenerEqual {
			panic("mujica: ScreenerOp out of range")
		}
		if !pass[cd.Op] {
			return false
		}
	}
	return true
}

// ScreenerOptions configure a Screener.
type ScreenerOptions struct {
	// Version must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r ScreenerRow)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// Selected, Sort, Hidden and Layout are the table's state; nil keeps it inside.
	Selected *ui.Signal[string]
	Sort     *ui.Signal[ui.SortOrder]
	Hidden   *ui.Set[string]
	Layout   *ui.Signal[ui.TableLayout]
	// OnSave runs as the user saves the conditions.
	OnSave func()
}

// Screener filters rows by the caller's conditions, which the user edits.
func Screener[V ui.ListValue[ScreenerRow]](conditions *ui.Signal[[]ScreenerCondition], fields []ScreenerField, rows V, opts ScreenerOptions) ui.Element {
	if conditions == nil || len(fields) == 0 {
		panic("mujica: Screener needs a state and fields")
	}
	seen := map[string]bool{}
	for _, f := range fields {
		if f.ID == "" || seen[f.ID] || f.Decimals < 0 || f.Decimals > 12 {
			panic("mujica: Screener fields need unique IDs and decimals in 0..12")
		}
		seen[f.ID] = true
	}
	if core.IsNil(rows) {
		panic("mujica: Screener requires non-nil rows")
	}
	read := core.List[ScreenerRow](rows)
	condID := func(cd ScreenerCondition) int { return cd.ID }
	checked := ui.NewMemoFunc(func() []ScreenerCondition {
		list := conditions.Get()
		for _, cd := range list {
			if cd.Op < ScreenerAbove || cd.Op > ScreenerEqual || math.IsNaN(cd.Value) || math.IsInf(cd.Value, 0) {
				panic("mujica: Screener condition is invalid")
			}
			screenerField(fields, cd.Field)
		}
		core.Unique(list, condID, "mujica: Screener")
		return list
	}, nil)
	checked.Peek()
	matched := ui.NewMemoFunc(func() []ScreenerRow {
		if opts.Version != nil {
			opts.Version()
		}
		conds := checked.Get()
		var out []ScreenerRow
		for _, r := range read() {
			if ScreenerMatch(r, conds) {
				out = append(out, r)
			}
		}
		return out
	}, nil)
	k, u := core.Tokens(), core.Density().Unit()
	fieldItems := make([]input.SelectOption[string], len(fields))
	for i, f := range fields {
		fieldItems[i] = input.SelectOption[string]{Value: f.ID, Label: f.Label}
	}
	opItems := make([]input.SelectOption[ScreenerOp], len(screenerOps))
	for i, o := range screenerOps {
		opItems[i] = input.SelectOption[ScreenerOp]{Value: ScreenerOp(i), Label: o + " " + core.Msg(fmt.Sprintf("screener.op_%d", i))}
	}
	cols := []data.DataColumn[ScreenerRow]{{ID: "symbol", Title: core.Msg("screener.symbol"), Sortable: true,
		Compare: func(a, b ScreenerRow) int { return cmp.Compare(a.Symbol, b.Symbol) },
		Text:    func(r ScreenerRow) string { return r.Symbol }}}
	for _, f := range fields {
		cols = append(cols, data.DataColumn[ScreenerRow]{ID: f.ID, Title: f.Label, Align: s.End, Sortable: true,
			Compare: func(a, b ScreenerRow) int { return cmp.Compare(a.Values[f.ID], b.Values[f.ID]) },
			Text:    func(r ScreenerRow) string { return data.StatisticFormat(r.Values[f.ID], f.Decimals) }})
	}
	selected := opts.Selected
	if selected == nil {
		selected = ui.NewSignal("")
	}
	root := ui.Column().Style(s.Gap(u*3), s.Grow(1), s.MinHeight(0))
	store := func(next []ScreenerCondition) {
		conditions.Set(next)
		slog.Debug("mujica: screener conditions", "count", len(next))
		root.SetChanged()
	}
	secondary := func() input.ButtonVariant { return input.Secondary }
	ghost := func() input.ButtonVariant { return input.Ghost }
	plus, cross := icons.Must("plus"), icons.Must("x")
	none, remove, matches, empty := core.Msg("screener.none"), core.Msg("screener.remove"), core.Msg("screener.matches"), core.Msg("screener.empty")
	return root.Children(func() {
		ui.Column().Style(s.Gap(u*2), s.Padding(u*3), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
			s.Radius(theme.CardRadius)).Role(ui.RoleGroup).Label(core.Msg("screener.conditions")).Children(func() {
			ui.Show(func() bool { return len(checked.Get()) == 0 }, func() {
				ui.Text(none).Style(s.TextColor(k.TextMuted))
			})
			ids := func() []int {
				var out []int
				for _, cd := range checked.Get() {
					out = append(out, cd.ID)
				}
				return out
			}
			ui.For(ids, func(id int) int { return id }, func(id int) {
				index := func() int {
					return slices.IndexFunc(conditions.Get(), func(cd ScreenerCondition) bool { return cd.ID == id })
				}
				get := func() ScreenerCondition {
					if i := index(); i >= 0 {
						return conditions.Get()[i]
					}
					return ScreenerCondition{ID: id, Field: fields[0].ID}
				}
				first := ui.Untrack(get)
				field, op, value := ui.NewSignal(first.Field), ui.NewSignal(first.Op), ui.NewSignal(first.Value)
				ui.Watch(get, func(cd, _ ScreenerCondition) {
					field.Set(cd.Field)
					op.Set(cd.Op)
					value.Set(cd.Value)
				})
				write := func() {
					i := ui.Untrack(index)
					if i < 0 {
						return
					}
					next := slices.Clone(conditions.Peek())
					next[i] = ScreenerCondition{ID: id, Field: field.Peek(), Op: op.Peek(), Value: value.Peek()}
					if next[i] != conditions.Peek()[i] {
						store(next)
					}
				}
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
					input.Select(field, fieldItems, input.SelectOptions{Label: core.Msg("screener.field")}).OnChange(write)
					input.Select(op, opItems, input.SelectOptions{Label: core.Msg("screener.compare")}).OnChange(write).Style(s.MinWidth(120))
					ui.DynamicOn(field.Get, func(name string) {
						f := screenerField(fields, name)
						number, _ := input.NumberInput(value, input.NumberInputOptions{Step: math.Pow(10, -float64(f.Decimals)),
							Precision: f.Decimals, Label: core.Msg("screener.value")})
						number.OnChange(write).Style(s.Width(150))
					})
					core.IconAction(cross, func() string { return fmt.Sprintf(remove, index()+1) }, func() {
						if i := ui.Untrack(index); i >= 0 {
							store(slices.Delete(slices.Clone(conditions.Peek()), i, i+1))
						}
					})
				})
			})
			ui.Row().Style(s.Gap(u * 2)).Children(func() {
				input.Button(core.Msg("screener.add"), func() {
					next := 1
					for _, cd := range conditions.Peek() {
						next = max(next, cd.ID+1)
					}
					store(append(slices.Clone(conditions.Peek()), ScreenerCondition{ID: next, Field: fields[0].ID}))
				}, input.ButtonOptions{Variant: secondary, Icon: func() *ui.SVG { return plus }})
				input.Button(core.Msg("screener.save"), func() {
					slog.Debug("mujica: screener save", "count", len(conditions.Peek()))
					if opts.OnSave != nil {
						opts.OnSave()
					}
				}, input.ButtonOptions{Variant: ghost})
			})
		})
		ui.Text(func() string { return fmt.Sprintf(matches, len(matched.Get()), len(read())) }).
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
		t := data.DataTable(selected, matched, data.DataTableOptions[ScreenerRow, string]{Columns: cols, Key: func(r ScreenerRow) string { return r.ID },
			Sort: opts.Sort, Hidden: opts.Hidden, Layout: opts.Layout, Version: opts.Version, Status: opts.Status, Error: opts.Error, OnRetry: opts.OnRetry,
			OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, Empty: func() string { return empty }})
		t.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}

func screenerField(fields []ScreenerField, id string) ScreenerField {
	for _, f := range fields {
		if f.ID == id {
			return f
		}
	}
	panic("mujica: Screener condition on unknown field " + id)
}
