package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MultiSelectOptions configure a MultiSelect.
type MultiSelectOptions struct {
	// Placeholder shows while nothing is chosen; empty uses "Select…".
	Placeholder string
	// Max limits how many values may be chosen; zero is no limit. It is read once.
	Max int
	// MaxTags is how many chosen values show as tags before "+N"; zero is 3. It is read once.
	MaxTags int
	// Label names the field for assistive technology.
	Label string
}

// MultiSelect chooses several values from options in a popup with search and "Select all"; values keeps the order of choice.
func MultiSelect[T comparable, V ui.ListValue[SelectOption[T]]](values *ui.Signal[[]T], options V, opts MultiSelectOptions) ui.Element {
	name := titled("MultiSelect", opts.Label)
	if values == nil {
		panic(name + " requires non-nil value signal")
	}
	list := selectList[T](options, name)
	open, byValue := ui.NewSignal(false), choicesByValue(list, func(o SelectOption[T]) T { return o.Value }, name)
	// Checks the options while the popup is closed too.
	ui.Effect(func() { byValue.Get() })
	root := ui.ButtonBase().Role(ui.RolePopUpButton).OnClick(func() { open.Set(!open.Peek()) })
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	report := func() {
		slog.Debug("mujica: multi select changed", "label", opts.Label, "count", len(values.Peek()))
		root.SetChanged()
	}
	edit := func(v []T) {
		if !slices.Equal(v, values.Peek()) {
			values.Set(v)
			report()
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		chosen := values.Peek()
		switch {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyDown && !open.Peek():
			open.Set(true)
		case k.Key == ui.KeyBackspace && len(chosen) > 0:
			edit(slices.Clone(chosen[:len(chosen)-1]))
		default:
			return false
		}
		return true
	})
	SelectField(root, open.Get, func() { MultiSelectTags(values, list, opts).OnChange(report) })
	size := root.Size()
	width := func() float32 { return size.Get().Width }
	core.CloseBlocked(root, open, nil, func() {
		ui.PopoverBase(root, open, func(panel ui.Element) {
			SelectPanel(panel, cmp.Or(opts.Label, opts.Placeholder, core.Msg("select.placeholder"))).
				Style(s.MinWidth(width), s.MaxWidth(func() float32 { return max(width(), 320) }))
			multiSelectPopup(panel, values, list, byValue, opts, edit)
		}, ui.Placement{Offset: 4})
	})
	return root
}

// MultiSelectTags shows the chosen values as removable tags, collapsing the rest into "+N"; its OnChange hears a removal.
func MultiSelectTags[T comparable, V ui.ListValue[SelectOption[T]]](values *ui.Signal[[]T], options V, opts MultiSelectOptions) ui.Element {
	name := titled("MultiSelectTags", opts.Label)
	if values == nil {
		panic(name + " requires non-nil value signal")
	}
	list := selectList[T](options, name)
	if opts.Max < 0 || opts.MaxTags < 0 {
		panic("mujica: MultiSelect Max and MaxTags must not be negative")
	}
	self, limit := func(v T) T { return v }, cmp.Or(opts.MaxTags, 3)
	muted := s.Of(s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
	rest := func() int { return len(values.Get()) - limit }
	root := ui.Row().Style(s.Gap(4), s.Grow(1), s.Shrink(1), s.Overflow(s.ClipX))
	return root.Children(func() {
		ui.Show(func() bool { return len(values.Get()) == 0 }, func() {
			ui.Text(cmp.Or(opts.Placeholder, core.Msg("select.placeholder"))).Style(muted, s.Grow(1), s.Shrink(1))
		})
		ui.For(func() []T {
			chosen := values.Get()
			core.Unique(chosen, self, name)
			return chosen[:min(limit, len(chosen))]
		}, self, func(v T) {
			label := func() string {
				text, _ := SelectLabel(list(), v)
				return text
			}
			multiSelectTag(label, func() {
				values.Set(MultiSelectSet(values.Peek(), v, false))
				root.SetChanged()
			})
		})
		ui.Show(func() bool { return rest() > 0 }, func() {
			ui.Text(func() string { return fmt.Sprintf(core.Msg("multi_select.more"), rest()) }).Style(muted, s.NoShrink(true))
		})
	})
}

// multiSelectTag is a chosen value with a remove cross outside the Tab order.
func multiSelectTag(label func() string, remove func()) {
	ui.Row().Style(s.Gap(2), s.Padding(1, 2, 1, 6), s.Radius(theme.ControlRadius), s.Background(s.Palette.Selection),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(core.Tokens().Border), s.NoShrink(true)).Children(func() {
		ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Palette.Text), s.SingleLine(true))
		selectClear(func() string { return fmt.Sprintf(core.Msg("multi_select.remove"), label()) }, remove)
	})
}

// multiSelectPopup is made anew on each opening, and its query with it.
func multiSelectPopup[T comparable](panel ui.Element, values *ui.Signal[[]T], list func() []SelectOption[T], byValue *ui.Memo[map[T]SelectOption[T]], opts MultiSelectOptions, edit func([]T)) {
	query := ui.NewSignal("")
	shown := ui.NewMemoFunc(func() []SelectOption[T] {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		return slices.DeleteFunc(slices.Clone(list()), func(o SelectOption[T]) bool { return !strings.Contains(strings.ToLower(o.Label), q) })
	}, nil)
	none := func() bool { return len(shown.Get()) == 0 }
	has := func(v T) bool { return slices.Contains(values.Get(), v) }
	full := func() bool { return opts.Max > 0 && len(values.Get()) >= opts.Max }
	state := ui.NewMemo(func() internal.CheckState { return multiSelectState(shown.Get(), has) })
	allOff := func() bool { return full() && state.Get() == internal.Unchecked }
	rowOff := func(o SelectOption[T]) bool { return o.Disabled || full() && !has(o.Value) }
	var all ui.Element
	ui.Column().Style(s.Gap(4)).Children(func() {
		SelectSearch(query, core.Msg("multi_select.search")).OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyDown || k.Mods != 0 || none() || allOff() {
				return false
			}
			all.Focus()
			return true
		})
		ui.Show(none, func() { SelectNote(core.Msg("multi_select.no_results")) }, func() {
			ui.Column().FocusGroup(ui.Vertical).Children(func() {
				ui.Column().Style(s.PaddingX(4)).Children(func() {
					all = MultiSelectCheck(state.Get, core.Msg("multi_select.all"), func(on bool) {
						edit(MultiSelectAll(values.Peek(), shown.Peek(), on, opts.Max))
					}).Disabled(allOff)
				})
				ui.Box().Style(s.Height(1), s.Background(core.Tokens().Border), s.MarginY(2))
				rows := ui.ScrollView().Style(s.MaxHeight(240), s.Padding(4))
				selectScrollKeys(panel, rows, func() bool {
					return !slices.ContainsFunc(shown.Get(), func(o SelectOption[T]) bool { return !rowOff(o) })
				})
				rows.Children(func() {
					// By value, so that a changed label keeps the focus.
					ui.For(func() []T { return selectValues(shown.Get()) }, func(v T) T { return v }, func(v T) {
						MultiSelectCheck(func() internal.CheckState {
							if has(v) {
								return internal.Checked
							}
							return internal.Unchecked
						}, func() string { return byValue.Get()[v].Label }, func(on bool) {
							edit(MultiSelectSet(values.Peek(), v, on))
						}).Disabled(func() bool { return rowOff(byValue.Get()[v]) })
					})
				})
			})
			if opts.Max > 0 {
				ui.Text(func() string { return fmt.Sprintf(core.Msg("multi_select.limit"), len(values.Get()), opts.Max) }).
					Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(s.Palette.TextMuted), s.Padding(2, core.Density().Unit()*2))
			}
		})
	})
}

// multiSelectState is what "Select all" shows: Checked once every enabled option of shown is chosen.
func multiSelectState[T comparable](shown []SelectOption[T], has func(T) bool) internal.CheckState {
	all, some := true, false
	for _, o := range shown {
		on := has(o.Value)
		all = all && (on || o.Disabled)
		some = some || on
	}
	switch {
	case all && some:
		return internal.Checked
	case some:
		return internal.Mixed
	}
	return internal.Unchecked
}

// MultiSelectCheck is a check box row for a state derived from other signals; onClick gets what the click asks for.
func MultiSelectCheck[L ui.StringValue](state func() internal.CheckState, label L, onClick func(on bool)) ui.Element {
	if state == nil {
		panic("mujica: MultiSelectCheck requires non-nil state")
	}
	if core.IsNil(label) {
		panic("mujica: MultiSelectCheck requires non-nil label")
	}
	if onClick == nil {
		panic("mujica: MultiSelectCheck requires non-nil onClick")
	}
	k, d, at := core.Tokens(), core.Density(), ui.NewMemo(state)
	return ui.ButtonBase().Role(ui.RoleCheckBox).Checked(func() bool { return at.Get() == internal.Checked }).
		AccessMixed(func() bool { return at.Get() == internal.Mixed }).
		OnClick(func() { onClick(at.Peek() != internal.Checked) }).
		Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Justify(s.Start), s.Grow(1),
			s.Radius(theme.ControlRadius), s.Hover(s.Background(s.Palette.SurfaceHover))).
		Children(func() {
			box := ui.Box().Style(s.Size(16, 16), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				internal.CheckBox(p, r, at.Peek(), k, false)
			})
			ui.Effect(func() {
				at.Get()
				box.Repaint()
			})
			ui.Text(label).Style(s.SingleLine(true))
		})
}

// MultiSelectSet adds or removes v.
func MultiSelectSet[T comparable](values []T, v T, on bool) []T {
	if on {
		return append(slices.Clone(values), v)
	}
	return slices.DeleteFunc(slices.Clone(values), func(x T) bool { return x == v })
}

// MultiSelectAll checks every enabled shown option up to limit, or unchecks them all.
func MultiSelectAll[T comparable](values []T, shown []SelectOption[T], on bool, limit int) []T {
	for _, o := range shown {
		if o.Disabled || slices.Contains(values, o.Value) == on {
			continue
		}
		if on && limit > 0 && len(values) >= limit {
			break
		}
		values = MultiSelectSet(values, o.Value, on)
	}
	return values
}

// SelectSearch is the search field at the top of a popup; it takes the focus as the popup opens. It returns its input, for keys.
func SelectSearch(query *ui.Signal[string], placeholder string) ui.Element {
	if query == nil {
		panic("mujica: SelectSearch requires non-nil query")
	}
	d := core.Density()
	var in ui.Element
	ui.Row().Style(s.Gap(d.Unit()*2), s.Padding(0, d.Unit()*2), s.MinHeight(d.ControlHeight()-4), s.Radius(theme.ControlRadius),
		s.Background(s.Palette.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(core.Tokens().AccentText))).Children(func() {
		ui.Icon(icons.Must("search")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		in = ui.TextInputBase(query).Placeholder(placeholder).Label(placeholder).Style(s.Grow(1)).AutoFocus()
	})
	return in
}
