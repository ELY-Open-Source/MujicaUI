package code

import (
	"fmt"
	"log/slog"
	"regexp"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// FindState is a FindWidget's query, options and current match.
type FindState struct {
	Query, Replacement string
	// MatchCase, WholeWord and Regex refine the query.
	MatchCase, WholeWord, Regex bool
	// ShowReplace opens the replace row.
	ShowReplace bool
	// Current is the chosen match, from 0.
	Current int
}

// Matches returns the byte ranges of the matches in text.
func (st FindState) Matches(text string) [][2]int {
	found, _ := findRun(text, st)
	out := make([][2]int, len(found))
	for i, m := range found {
		out[i] = [2]int{m[0], m[1]}
	}
	return out
}

// FindWidgetOptions configure a FindWidget.
type FindWidgetOptions struct {
	// ReadOnly follows and hides replacing.
	ReadOnly func() bool
	// OnMove runs after the user searched or went to another match.
	OnMove func()
	// OnReplace runs after the user replaced n matches.
	OnReplace func(n int)
}

// findFound is what a query finds.
type findFound struct {
	matches [][]int
	err     string
}

// findWidget holds what the parts of a FindWidget share.
type findWidget struct {
	text  *ui.Signal[string]
	state *ui.Signal[FindState]
	found *ui.Memo[findFound]
	opts  FindWidgetOptions
	root  ui.Element
}

// FindWidget finds and replaces in text.
func FindWidget(text *ui.Signal[string], state *ui.Signal[FindState], opts FindWidgetOptions) ui.Element {
	if text == nil || state == nil {
		panic("mujica: FindWidget needs text and a state")
	}
	f := &findWidget{text: text, state: state, opts: opts}
	f.found = ui.NewMemoFunc(func() findFound {
		m, err := findRun(text.Get(), state.Get())
		return findFound{m, err}
	}, nil)
	fit := func(n, current int) {
		if to := findFit(current, n); to != current {
			st := state.Peek()
			st.Current = to
			state.Set(st)
		}
	}
	count := func() [2]int { return [2]int{len(f.found.Get().matches), state.Get().Current} }
	ui.Watch(count, func(now, _ [2]int) { fit(now[0], now[1]) })
	// A body writes no signal.
	if start := ui.Untrack(count); findFit(start[1], start[0]) != start[1] {
		ui.Current().Post(func() { fit(start[0], start[1]) })
	}
	k, u := core.Tokens(), core.Density().Unit()
	readOnly := func() bool { return opts.ReadOnly != nil && opts.ReadOnly() }
	f.root = CodePanel().Style(s.Padding(u*2), s.Gap(u*2))
	return f.root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(f.bar(readOnly))
		invalid := core.Msg("find_widget.invalid")
		ui.Text(func() string {
			if err := f.found.Get().err; err != "" {
				return fmt.Sprintf(invalid, err)
			}
			return ""
		}).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(12))).Role(ui.RoleStatus).
			Hidden(func() bool { return f.found.Get().err == "" })
		ui.Show(func() bool { return state.Get().ShowReplace && !readOnly() }, f.replaceRow)
	})
}

// bar is the chevron, the search field and the three refinements.
func (f *findWidget) bar(readOnly func() bool) func() {
	return func() {
		ui.Show(func() bool { return !readOnly() }, func() {
			core.IconAction(func() *ui.SVG {
				if f.state.Get().ShowReplace {
					return icons.Must("chevron-down")
				}
				return icons.Must("chevron-right")
			}, core.Msg("find_widget.toggleReplace"), func() {
				f.edit(func(st *FindState) { st.ShowReplace = !st.ShowReplace })
			})
		})
		query := codeField(f.state, func(st FindState) string { return st.Query })
		current := codeField(f.state, func(st FindState) int { return st.Current })
		move := func(set func(*FindState)) {
			f.edit(set)
			slog.Debug("mujica: find_widget move", "matches", len(f.found.Peek().matches), "current", f.state.Peek().Current)
			if f.opts.OnMove != nil {
				f.opts.OnMove()
			}
		}
		in, _ := input.SearchInput(query, input.SearchInputOptions{Find: true, Current: current,
			Matches: func() int { return len(f.found.Get().matches) },
			OnMove:  func() { move(func(st *FindState) { st.Current = current.Peek() }) }})
		in.Style(s.Grow(1), s.MinWidth(0)).OnChange(func() { move(func(st *FindState) { st.Query = query.Peek() }) })
		for _, o := range []struct {
			get   func(FindState) bool
			set   func(*FindState, bool)
			short string
			key   string
		}{
			{func(st FindState) bool { return st.MatchCase }, func(st *FindState, v bool) { st.MatchCase = v }, "Aa", "find_widget.case"},
			{func(st FindState) bool { return st.WholeWord }, func(st *FindState, v bool) { st.WholeWord = v }, "ab", "find_widget.word"},
			{func(st FindState) bool { return st.Regex }, func(st *FindState, v bool) { st.Regex = v }, ".*", "find_widget.regex"},
		} {
			on := codeField(f.state, o.get)
			input.Toggle(on, o.short, input.ToggleOptions{Label: core.Msg(o.key)}).Tooltip(core.Msg(o.key)).
				OnChange(func() { move(func(st *FindState) { o.set(st, on.Peek()) }) })
		}
	}
}

func (f *findWidget) replaceRow() {
	u := core.Density().Unit()
	none := func() bool { return len(f.found.Get().matches) == 0 }
	ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Padding(0, 0, 0, 28+u*2)).Children(func() {
		with := codeField(f.state, func(st FindState) string { return st.Replacement })
		var field ui.Element
		replace := func(all bool) { f.replace(all, field) }
		label := core.Msg("find_widget.replace")
		box, in := input.TextInput(with, input.TextInputOptions{Placeholder: label, Label: label, OnSubmit: func() { replace(false) }})
		field = in
		box.Style(s.Grow(1), s.MinWidth(0)).OnChange(func() {
			f.edit(func(st *FindState) { st.Replacement = with.Peek() })
		})
		secondary := input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}
		input.Button(core.Msg("find_widget.replaceOne"), func() { replace(false) }, secondary).Disabled(none)
		input.Button(core.Msg("find_widget.replaceAll"), func() { replace(true) }, secondary).Disabled(none)
	})
}

// edit sets the state as the user changed it, its match kept inside the matches.
func (f *findWidget) edit(set func(*FindState)) {
	st := f.state.Peek()
	set(&st)
	found, _ := findRun(f.text.Peek(), st)
	st.Current = findFit(st.Current, len(found))
	f.state.Set(st)
	f.root.SetChanged()
}

// replace replaces the current match or all of them; field takes the focus once none is left.
func (f *findWidget) replace(all bool, field ui.Element) {
	if len(f.found.Peek().matches) == 0 {
		return
	}
	st, text := f.state.Peek(), f.text.Peek()
	re, err := findPattern(st)
	if err != nil {
		panic("mujica: FindWidget replaced with an invalid pattern")
	}
	targets, _ := findRun(text, st)
	if !all {
		at := findFit(st.Current, len(targets))
		targets = targets[at : at+1]
	}
	out := []byte{}
	last := 0
	for _, m := range targets {
		out = append(out, text[last:m[0]]...)
		if st.Regex {
			out = re.ExpandString(out, st.Replacement, text, m)
		} else {
			out = append(out, st.Replacement...)
		}
		last = m[1]
	}
	next := string(append(out, text[last:]...))
	f.text.Set(next)
	found, _ := findRun(next, st)
	if fit := findFit(st.Current, len(found)); fit != st.Current {
		st.Current = fit
		f.state.Set(st)
	}
	slog.Debug("mujica: find_widget replace", "count", len(targets))
	// The buttons turn off with no match left, which would drop the focus.
	if len(found) == 0 {
		field.Focus()
	}
	f.root.SetChanged()
	if f.opts.OnReplace != nil {
		f.opts.OnReplace(len(targets))
	}
}

// findFit keeps the current match inside n matches.
func findFit(current, n int) int {
	return max(0, min(current, n-1))
}

// findPattern compiles the query with its options.
func findPattern(st FindState) (*regexp.Regexp, error) {
	q := st.Query
	if !st.Regex {
		q = regexp.QuoteMeta(q)
	}
	if st.WholeWord {
		q = `\b(?:` + q + `)\b`
	}
	if !st.MatchCase {
		q = "(?i)" + q
	}
	return regexp.Compile(q)
}

// findRun finds the non-empty matches, or says why the pattern is invalid.
func findRun(text string, st FindState) (matches [][]int, invalid string) {
	if st.Query == "" {
		return nil, ""
	}
	re, err := findPattern(st)
	if err != nil {
		return nil, err.Error()
	}
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		if m[1] > m[0] {
			matches = append(matches, m)
		}
	}
	return matches, ""
}

// codeField mirrors one field of state for a widget that edits a signal of its own.
func codeField[S any, T comparable](state *ui.Signal[S], get func(S) T) *ui.Signal[T] {
	field := ui.NewSignal(get(state.Peek()))
	ui.Watch(func() T { return get(state.Get()) }, func(now, _ T) { field.Set(now) })
	return field
}
