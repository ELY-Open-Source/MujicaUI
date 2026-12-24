package account

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ShortcutGroup is a titled group of bindings in a KeyboardShortcutsList.
type ShortcutGroup struct {
	ID       string
	Title    string
	Bindings []ShortcutBinding
}

// KeyboardShortcutsListOptions configure a KeyboardShortcutsList.
type KeyboardShortcutsListOptions struct {
	// Label names the search field; empty uses the built-in one.
	Label string
}

type shortcutsListKey struct {
	group, binding string
	header         bool
}

type shortcutsListRow struct {
	key     shortcutsListKey
	title   string
	binding ShortcutBinding
}

// KeyboardShortcutsList displays searchable, grouped shortcuts using visible rows.
func KeyboardShortcutsList[V ui.ListValue[ShortcutGroup]](query *ui.Signal[string], groups V, opts KeyboardShortcutsListOptions) ui.Element {
	label := opts.Label
	if label == "" {
		label = core.Msg("keyboard_shortcuts_list.search")
	}
	name := fmt.Sprintf("mujica: KeyboardShortcutsList %q", label)
	if query == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "KeyboardShortcutsList", "query signal"))
	}
	if core.IsNil(groups) {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "KeyboardShortcutsList", "groups"))
	}
	read, d, k := core.List[ShortcutGroup](groups), core.Density(), core.Tokens()
	rows := ui.NewMemoFunc(func() []shortcutsListRow {
		return shortcutsListPlan(read(), strings.ToLower(strings.TrimSpace(query.Get())), name)
	}, nil)
	root := ui.Column().Style(s.Gap(d.Unit()*4), s.MinWidth(320), s.Align(s.Stretch))
	return root.Children(func() {
		_, in := input.SearchInput(query, input.SearchInputOptions{Placeholder: label, Label: label})
		in.OnChange(func() { root.SetChanged() })
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			feedback.EmptyState(feedback.EmptyStateOptions{Kind: feedback.EmptyNoResults, Query: query.Get})
		}, func() {
			accountRows(rows.Get, func(r shortcutsListRow) shortcutsListKey { return r.key }, func(r shortcutsListRow) {
				if r.key.header {
					ui.Text(r.title).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.TextColor(k.Text), s.Padding(d.Unit()*2, 0)).
						Role(ui.RoleGroup).Label(r.title)
					return
				}
				b := r.binding
				ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Gap(d.Unit()*4),
					s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Role(ui.RoleRow).
					Label(b.Action + ", " + b.Shortcut.String()).Children(func() {
					ui.Text(b.Action).Style(s.Grow(1), s.MinWidth(0)).Role(ui.RoleNone)
					shortcutKbd(func() Shortcut { return b.Shortcut })
				})
			})
		})
	})
}

func shortcutsListPlan(groups []ShortcutGroup, q, name string) []shortcutsListRow {
	core.Unique(groups, func(g ShortcutGroup) string { return g.ID }, name)
	var rows []shortcutsListRow
	for _, g := range groups {
		core.Unique(g.Bindings, func(b ShortcutBinding) string { return b.ID }, name)
		header := false
		for _, b := range g.Bindings {
			if b.Action == "" {
				panic("mujica: KeyboardShortcutsList binding needs an Action")
			}
			if q != "" && !strings.Contains(strings.ToLower(b.Action), q) && !strings.Contains(strings.ToLower(b.Shortcut.String()), q) {
				continue
			}
			if !header && g.Title != "" {
				rows = append(rows, shortcutsListRow{key: shortcutsListKey{group: g.ID, header: true}, title: g.Title})
				header = true
			}
			rows = append(rows, shortcutsListRow{key: shortcutsListKey{group: g.ID, binding: b.ID}, binding: b})
		}
	}
	return rows
}
