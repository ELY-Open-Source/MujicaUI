package chat

import (
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PromptTemplate is a reusable prompt; {{name}} marks a variable.
type PromptTemplate struct {
	ID, Category, Title, Body string
}

// PromptLibraryOptions configure a PromptLibrary.
type PromptLibraryOptions struct {
	Label string
}

// PromptLibraryState holds category, query, chosen template and variable values; nil signals are made at the first build.
type PromptLibraryState struct {
	// Category filters templates; empty shows all.
	Category *ui.Signal[string]
	Query    *ui.Signal[string]
	Selected *ui.Signal[string]
	Values   *ui.Signal[map[string]string]
}

func (st *PromptLibraryState) init() {
	for _, p := range []**ui.Signal[string]{&st.Category, &st.Query, &st.Selected} {
		if *p == nil {
			*p = ui.NewSignal("")
		}
	}
	if st.Values == nil {
		st.Values = ui.NewSignalFunc(map[string]string{}, maps.Equal[map[string]string, map[string]string])
	}
}

var promptLibraryVar = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}`)

// PromptLibraryVariables lists a body's {{name}} variables in order, once each.
func PromptLibraryVariables(body string) []string {
	var out []string
	for _, m := range promptLibraryVar.FindAllStringSubmatch(body, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// PromptLibraryFill replaces each {{name}} in body with values[name].
func PromptLibraryFill(body string, values map[string]string) string {
	return promptLibraryVar.ReplaceAllStringFunc(body, func(m string) string {
		return values[promptLibraryVar.FindStringSubmatch(m)[1]]
	})
}

// PromptLibrary browses, previews, fills and inserts prompt templates; onInsert takes the filled text.
func PromptLibrary[V ui.ListValue[PromptTemplate]](st *PromptLibraryState, templates V, onInsert func(text string), opts PromptLibraryOptions) ui.Element {
	if st == nil {
		panic("mujica: PromptLibrary needs a state")
	}
	if core.IsNil(templates) {
		panic(chatName("PromptLibrary", opts.Label) + " requires non-nil templates")
	}
	if onInsert == nil {
		panic(chatName("PromptLibrary", opts.Label) + " requires non-nil onInsert")
	}
	st.init()
	read := core.List[PromptTemplate](templates)
	key := func(t PromptTemplate) string { return t.ID }
	all := func() []PromptTemplate {
		list := read()
		for _, t := range list {
			if t.ID == "" || t.Title == "" {
				panic("mujica: PromptTemplate needs an ID and a Title")
			}
		}
		core.Unique(list, key, chatName("PromptLibrary", opts.Label))
		return list
	}
	shown := ui.NewMemoFunc(func() []PromptTemplate {
		q, category := strings.ToLower(strings.TrimSpace(st.Query.Get())), st.Category.Get()
		var out []PromptTemplate
		for _, t := range all() {
			if (category == "" || t.Category == category) && (q == "" || strings.Contains(strings.ToLower(t.Title+"\n"+t.Body), q)) {
				out = append(out, t)
			}
		}
		return out
	}, slices.Equal[[]PromptTemplate])
	cats := ui.NewMemoFunc(func() []string {
		out := []string{}
		for _, t := range all() {
			if t.Category != "" && !slices.Contains(out, t.Category) {
				out = append(out, t.Category)
			}
		}
		return out
	}, slices.Equal[[]string])
	k := core.Tokens()
	d := core.Density()
	root := ui.Row().Style(s.Gap(d.Unit()*4), s.Align(s.Stretch)).Role(ui.RoleGroup).Label(opts.Label)
	pick := func(sig *ui.Signal[string], v, what string) {
		if sig.Peek() != v {
			sig.Set(v)
			slog.Debug("mujica: prompt_library "+what, "id", v)
			root.SetChanged()
		}
	}
	return root.Children(func() {
		ui.Column().Style(s.Width(150), s.NoShrink(true), s.Gap(2)).FocusGroup(ui.Vertical).Children(func() {
			category := func(cat, label string) {
				selectableRow(label, func() bool { return st.Category.Get() == cat }, func() { pick(st.Category, cat, "category") })
			}
			category("", core.Msg("prompt_library.all"))
			ui.For(cats, func(c string) string { return c }, func(c string) { category(c, c) })
		})
		ui.Column().Style(s.Width(240), s.NoShrink(true), s.Gap(d.Unit()*2)).Children(func() {
			search, _ := input.SearchInput(st.Query, input.SearchInputOptions{Placeholder: core.Msg("prompt_library.search")})
			search.OnChange(func() { root.SetChanged() })
			ui.ScrollView().Style(s.MaxHeight(320)).Children(func() {
				ui.Column().Style(s.Gap(2)).FocusGroup(ui.Vertical).Children(func() {
					ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
						ui.Text(core.Msg("prompt_library.no_results")).Style(s.TextColor(k.TextMuted), s.Padding(d.Unit()*2))
					})
					ui.For(shown, key, func(t PromptTemplate) {
						selectableRow(t.Title, func() bool { return st.Selected.Get() == t.ID }, func() { pick(st.Selected, t.ID, "select") })
					})
				})
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(d.Unit()*2)).Children(func() {
			chosen := ui.NewMemo(func() PromptTemplate {
				list := all()
				if i := slices.IndexFunc(list, func(t PromptTemplate) bool { return t.ID == st.Selected.Get() }); i >= 0 {
					return list[i]
				}
				return PromptTemplate{}
			})
			ui.DynamicOn(chosen.Get, func(t PromptTemplate) {
				if t.ID == "" {
					ui.Text(core.Msg("prompt_library.pick")).Style(s.TextColor(k.TextMuted))
					return
				}
				promptLibraryPreview(root, st, t, onInsert)
			})
		})
	})
}

// selectableRow is a focusable row marked chosen with a diamond.
func selectableRow(label string, chosen func() bool, onClick func()) {
	k := core.Tokens()
	d := core.Density()
	b := ui.ButtonBase().Label(label).Selected(chosen).OnClick(onClick)
	b.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Justify(s.Start), s.Radius(theme.ControlRadius),
		s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)),
		s.Checked(s.Background(k.Selection), s.TextColor(k.AccentText)))
	b.Children(func() {
		mark := ui.Box().Style(s.Size(8, 8), s.NoShrink(true))
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			if ui.Untrack(chosen) {
				p.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.AccentText)
			}
		})
		ui.Effect(func() {
			chosen()
			mark.Repaint()
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// promptLibraryPreview shows the body, variable fields and Insert.
func promptLibraryPreview(root ui.Element, st *PromptLibraryState, t PromptTemplate, onInsert func(string)) {
	k := core.Tokens()
	d := core.Density()
	vars := PromptLibraryVariables(t.Body)
	ui.Text(t.Title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
	missing := func() bool {
		values := st.Values.Get()
		return slices.ContainsFunc(vars, func(name string) bool { return values[name] == "" })
	}
	ui.Column().Style(s.Padding(d.Unit()*3), s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).
		Children(func() {
			ui.Dynamic(func() {
				values := st.Values.Get()
				ui.RichText(func() {
					at := 0
					for _, m := range promptLibraryVar.FindAllStringSubmatchIndex(t.Body, -1) {
						ui.Text(t.Body[at:m[0]])
						name := t.Body[m[2]:m[3]]
						if val := values[name]; val != "" {
							ui.Text(val).Style(s.FontWeight(600), s.TextColor(k.AccentText))
						} else {
							ui.Text("["+name+"]").Style(s.Background(k.Selection), s.TextColor(k.AccentText), s.Underline(true))
						}
						at = m[1]
					}
					ui.Text(t.Body[at:])
				}).Selectable()
			})
		})
	for _, name := range vars {
		val := ui.NewSignal(st.Values.Peek()[name])
		ui.Watch(func() string { return st.Values.Get()[name] }, func(v, _ string) { val.Set(v) })
		input.FormField(name, input.FormFieldOptions{Required: true}, func() ui.Element {
			field, _ := input.TextInput(val, input.TextInputOptions{Label: name})
			field.OnChange(func() {
				next := maps.Clone(st.Values.Peek())
				if next == nil {
					next = map[string]string{}
				}
				next[name] = val.Peek()
				st.Values.Set(next)
				root.SetChanged()
			})
			return field
		})
	}
	input.Button(core.Msg("prompt_library.insert"), func() {
		if ui.Untrack(missing) {
			return
		}
		slog.Debug("mujica: prompt_library insert", "id", t.ID)
		onInsert(PromptLibraryFill(t.Body, st.Values.Peek()))
	}, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("plus") }}).Disabled(missing)
}
