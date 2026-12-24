package code

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Variable is a debugged value; Changed marks new values.
type Variable struct {
	Name, Value, Type string
	Changed           bool
	Children          []Variable
}

// VariableEdit is a typed value for a dotted Path.
type VariableEdit struct{ Path, Value string }

// VariablesPanelOptions configure a VariablesPanel.
type VariablesPanelOptions struct {
	// OnEdit gets a committed edit.
	OnEdit func(VariableEdit)
}

// variablesTree is the variables keyed by dotted path.
type variablesTree struct {
	byPath map[string]*Variable
	kids   map[string][]string
	roots  []string
}

// VariablesPanel shows an editable variable tree.
func VariablesPanel[V ui.ListValue[Variable]](vars V, opts VariablesPanelOptions) ui.Element {
	return variablesPanel(vars, ui.NewSet[string](), opts)
}

// variablesPanel is VariablesPanel with the open rows given.
func variablesPanel[V ui.ListValue[Variable]](vars V, open *ui.Set[string], opts VariablesPanelOptions) ui.Element {
	read := core.List[Variable](vars)
	if read == nil {
		panic("mujica: VariablesPanel requires non-nil vars")
	}
	index := ui.NewMemoFunc(func() variablesTree { return variablesIndex(read()) }, nil)
	ui.Effect(func() { index.Get() })
	k := core.Tokens()
	d := core.Density()
	editing := ui.NewSignal(false)
	target, draft, chosen := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	root := CodePanel()
	root.Children(func() {
		ui.Show(func() bool { return len(index.Get().roots) == 0 }, func() {
			CodeCaption(core.Msg("variables_panel.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			var tree *ui.TreeElement[string, string]
			leaf := func(p string) bool {
				v := index.Peek().byPath[p]
				return v != nil && v.Children == nil
			}
			start := func(p string) {
				editing.Set(true)
				target.Set(p)
				draft.Set(index.Peek().byPath[p].Value)
				slog.Debug("mujica: variables_panel editing", "path", p)
			}
			done := func() {
				editing.Set(false)
				tree.Focus()
			}
			commit := func() {
				edit := VariableEdit{Path: target.Peek(), Value: draft.Peek()}
				done()
				slog.Debug("mujica: variables_panel edit", "path", edit.Path)
				if opts.OnEdit != nil {
					opts.OnEdit(edit)
				}
			}
			tree = ui.Tree(func() []string { return index.Get().roots }, func(p string) string { return p },
				func(p string) []string { return index.Get().kids[p] }, func(p string, row ui.TreeRow) {
					// A row hides what its content says of itself.
					changed := core.Msg("variables_panel.changed")
					row.Element().Description(func() string {
						if v := index.Get().byPath[p]; v != nil && v.Changed {
							return changed
						}
						return ""
					})
					ui.Row().Style(s.MinHeight(d.ControlHeight()-2*d.Unit()), s.Gap(d.Unit()*2), s.Align(s.Center), s.Grow(1), s.MinWidth(0)).Children(func() {
						variablesRow(index, p, func() bool { return editing.Get() && target.Get() == p }, func() {
							frame, in := input.TextInput(draft, input.TextInputOptions{Label: core.Msg("variables_panel.value"), OnSubmit: commit})
							frame.Style(s.Grow(1), s.MinWidth(0))
							in.AutoFocus()
							in.OnShortcut(0, ui.KeyEscape, done)
						})
					})
				})
			tree.Expanded(open).Select(chosen).RowLabel(func(p string) string {
				if v := index.Peek().byPath[p]; v != nil {
					return v.Name
				}
				return ""
			}).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3))
			tree.SelectionColor(k.Selection).FocusRingOffset(-theme.FocusGap - theme.FocusWidth)
			tree.OnActivate(func(p string) {
				if leaf(p) {
					start(p)
				}
			})
			tree.OnKey(func(ev ui.KeyEvent) bool {
				p := chosen.Peek()
				if ev.Mods != 0 || ev.Key != ui.KeyF2 || editing.Peek() || !leaf(p) {
					return false
				}
				start(p)
				return true
			})
		})
	})
	// A panel that is turned off drops the editor.
	core.CloseBlocked(root, editing, nil, func() {})
	return root
}

// variablesRow is a name, then the editor while edited, else the value.
func variablesRow(index *ui.Memo[variablesTree], p string, edited func() bool, editor func()) {
	k := core.Tokens()
	at := func() Variable {
		if v := index.Get().byPath[p]; v != nil {
			return Variable{Name: v.Name, Value: v.Value, Type: v.Type, Changed: v.Changed}
		}
		return Variable{}
	}
	CodeMono(func() string { return at().Name }).Style(s.TextColor(k.Info), s.NoShrink(true))
	ui.Show(edited, editor, func() {
		ui.Show(func() bool { return at().Changed }, func() {
			ui.Box().Style(s.Size(7, 7), s.NoShrink(true)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(internal.Diamond(r.X+r.W/2, r.Y+r.H/2, r.W), k.AccentText)
			})
		})
		ui.Show(func() bool { return at().Changed }, func() {
			CodeMono(func() string { return at().Value }).Style(s.MinWidth(0), s.FontWeight(700), s.TextColor(k.AccentText))
		}, func() {
			CodeMono(func() string { return at().Value }).Style(s.MinWidth(0))
		})
		ui.Spacer()
		ui.Show(func() bool { return at().Type != "" }, func() {
			CodeCaption(func() string { return at().Type }).Style(s.NoShrink(true))
		})
	})
}

// variablesIndex keys variables by dotted path.
func variablesIndex(vars []Variable) variablesTree {
	t := variablesTree{byPath: map[string]*Variable{}, kids: map[string][]string{}}
	var walk func(list []Variable, prefix string) []string
	walk = func(list []Variable, prefix string) []string {
		paths := []string{}
		for i := range list {
			p := list[i].Name
			if prefix != "" {
				p = prefix + "." + p
			}
			if _, dup := t.byPath[p]; dup {
				panic("mujica: duplicate variable path " + p)
			}
			t.byPath[p] = &list[i]
			if list[i].Children != nil {
				t.kids[p] = walk(list[i].Children, p)
			}
			paths = append(paths, p)
		}
		return paths
	}
	t.roots = walk(vars, "")
	return t
}
