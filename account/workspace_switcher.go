package account

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Workspace is a place a user can switch to.
type Workspace struct {
	ID, Name string
	// Detail supplies the workspace summary.
	Detail string
}

// WorkspaceSwitcher filters workspaces and changes the current selection.
func WorkspaceSwitcher[V ui.ListValue[Workspace]](current *ui.Signal[string], spaces V) ui.Element {
	if current == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "WorkspaceSwitcher", "current signal"))
	}
	if core.IsNil(spaces) {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "WorkspaceSwitcher", "spaces"))
	}
	read := core.List[Workspace](spaces)
	id := func(w Workspace) string { return w.ID }
	items := ui.NewMemoFunc(func() []Workspace {
		all := read()
		for _, w := range all {
			if w.ID == "" || w.Name == "" {
				panic("mujica: Workspace needs an ID and a Name")
			}
		}
		core.Unique(all, id, "mujica: WorkspaceSwitcher")
		return all
	}, nil)
	cur := ui.NewMemo(func() Workspace {
		want := current.Get()
		for _, w := range items.Get() {
			if w.ID == want {
				return w
			}
		}
		panic(fmt.Sprintf("mujica: WorkspaceSwitcher current %q is not a workspace", want))
	})
	open := ui.NewSignal(false)
	b := accountTrigger(func() string { return cur.Get().Name }, func() string { return cur.Get().Detail }, func() *ui.Bitmap { return nil })
	show := func() { open.Set(true) }
	b.OnClick(show).OnShortcut(0, ui.KeyDown, show)
	choose := func(to string) {
		open.Set(false)
		if to != current.Peek() {
			current.Set(to)
			b.SetChanged()
			slog.Debug("mujica: workspace_switcher switched")
		}
	}
	core.CloseBlocked(b, open, nil, func() {
		overlay.Popover(b, open, overlay.PopoverOptions{Width: 300, Label: core.Msg("workspace_switcher.label")}, func() {
			workspaceSwitcherPanel(items.Get, current, choose)
		})
	})
	return b
}

func workspaceSwitcherPanel(items func() []Workspace, current *ui.Signal[string], choose func(id string)) {
	query, cursor := ui.NewSignal(""), ui.NewSignal(0)
	hits := ui.NewMemoFunc(func() []Workspace {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var out []Workspace
		for _, w := range items() {
			if q == "" || strings.Contains(strings.ToLower(w.Name+" "+w.Detail), q) {
				out = append(out, w)
			}
		}
		return out
	}, nil)
	at := func() int { return max(0, min(cursor.Get(), len(hits.Get())-1)) }
	var reveal func(int)
	search := core.Msg("workspace_switcher.search")
	_, in := input.SearchInput(query, input.SearchInputOptions{Placeholder: search, Label: search, OnSubmit: func() {
		if all := hits.Get(); len(all) > 0 {
			choose(all[at()].ID)
		}
	}})
	in.AutoFocus()
	in.OnChange(func() {
		cursor.Set(0)
		reveal(0)
	})
	move := func(by int) {
		if n := len(hits.Get()); n > 0 {
			cursor.Set((at() + by + n) % n)
			reveal(cursor.Peek())
		}
	}
	in.OnShortcut(0, ui.KeyDown, func() { move(1) })
	in.OnShortcut(0, ui.KeyUp, func() { move(-1) })
	ui.Show(func() bool { return len(hits.Get()) == 0 }, func() {
		ui.Text(core.Msg("workspace_switcher.none")).Role(ui.RoleStatus).
			Style(s.TextColor(core.Tokens().TextMuted), s.Padding(core.Density().Unit()*2))
	})
	_, reveal = accountRows(hits.Get, func(w Workspace) string { return w.ID }, func(w Workspace) {
		row := workspaceRow(w, func() bool { return current.Get() == w.ID }, func() bool {
			all, i := hits.Get(), at()
			return i < len(all) && all[i].ID == w.ID
		})
		row.OnClick(func() { choose(w.ID) })
	})
}

// workspaceRow displays a clickable workspace with a selection mark.
func workspaceRow(w Workspace, current, cursor func() bool) ui.Element {
	k, d := core.Tokens(), core.Density()
	b := ui.ButtonBase().Role(ui.RoleListItem).Label(w.Name).Checked(current).Style(s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.Start), s.MinHeight(d.ControlHeight()), s.Padding(d.Unit(), d.Unit()*2), s.Gap(d.Unit()*2), s.Radius(theme.ControlRadius),
		s.Hover(s.Background(k.SurfaceHover)), s.When(func() bool { return cursor() || current() }, s.Background(k.Selection)))
	return b.Children(func() {
		ui.Box().Style(s.Size(16, 16), s.NoShrink(true)).Children(func() {
			ui.Show(current, func() { ui.Icon(icons.Must("check")).Style(s.Size(16, 16), s.TextColor(k.AccentText)) })
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(w.Name).Style(s.SingleLine(true), s.Ellipsis("…"))
			if w.Detail != "" {
				ui.Text(w.Detail).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			}
		})
	})
}
