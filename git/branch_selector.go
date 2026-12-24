package git

import (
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

// BranchSelectorOptions configure a BranchSelector.
type BranchSelectorOptions struct {
	// AllowCreate offers to create a branch named by the search.
	AllowCreate bool
	// OnCreate runs with the name of a branch to create.
	OnCreate func(name string)
}

// branchSelectorRowData is a group header, a branch or the create row; at is its place among those to pick.
type branchSelectorRowData struct {
	header, create bool
	name           string
	group, at      int
}

// BranchSelector chooses a branch from a searchable popup.
func BranchSelector[V ui.ListValue[Branch]](selected *ui.Signal[string], branches V, opts BranchSelectorOptions) ui.Element {
	if selected == nil {
		panic("mujica: BranchSelector requires non-nil selected")
	}
	if core.IsNil(branches) {
		panic("mujica: BranchSelector requires non-nil branches")
	}
	list := core.List[Branch](branches)
	all := ui.NewMemoFunc(func() []Branch {
		b := list()
		core.Unique(b, branchKey, "mujica: BranchSelector")
		return b
	}, nil)
	ui.Untrack(all.Get)
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	open := ui.NewSignal(false)
	label := core.Msg("branch_selector.label")
	tr := ui.ButtonBase().OnClick(func() { open.Set(!open.Peek()) }).Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*3), s.Gap(u*2),
		s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
		s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).
		Label(func() string { return label + ": " + selected.Get() })
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			slog.Debug("mujica: branch selector open")
		}
	})
	tr.Children(func() {
		ui.Icon(icons.Must("git-branch")).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
		ui.Text(selected.Get).Style(s.SingleLine(true), s.MaxWidth(220))
		ui.Icon(icons.Must("chevrons-up-down")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
	})
	core.CloseBlocked(tr, open, nil, func() {
		ui.PopoverBase(tr, open, func(panel ui.Element) {
			room := overlay.PopoverRoom(tr)
			panel.Style(core.OverlayStyle(), s.Padding(u*2), s.Gap(u*2), s.Width(300),
				s.MaxHeight(func() s.Length { return s.Length(room()) }), s.Align(s.Stretch))
			branchSelectorPopup(tr, open, selected, all, opts)
		}, ui.Placement{Offset: 6})
	})
	return tr
}

// branchSelectorPopup is made anew on each opening, and its query with it.
func branchSelectorPopup(root ui.Element, open *ui.Signal[bool], selected *ui.Signal[string], all *ui.Memo[[]Branch], opts BranchSelectorOptions) {
	k := core.Tokens()
	u := core.Density().Unit()
	query := ui.NewSignal("")
	hl := ui.NewSignal(0)
	rows := ui.NewMemoFunc(func() []branchSelectorRowData {
		q := query.Get()
		var out []branchSelectorRowData
		group, at := -1, 0
		for _, br := range branchSelectorFilter(all.Get(), q) {
			if g := branchSelectorGroup(br); g != group {
				group = g
				out = append(out, branchSelectorRowData{header: true, group: g})
			}
			out = append(out, branchSelectorRowData{name: br.Name, at: at})
			at++
		}
		if name := strings.TrimSpace(q); opts.AllowCreate && name != "" && !branchSelectorHas(all.Get(), name) {
			out = append(out, branchSelectorRowData{create: true, name: name, at: at})
		}
		return out
	}, nil)
	count := func() int {
		n := 0
		for _, r := range rows.Get() {
			if !r.header {
				n++
			}
		}
		return n
	}
	current := func() int { return max(0, min(hl.Get(), count()-1)) }
	pick := func(at int) {
		for _, r := range rows.Peek() {
			if r.header || r.at != at {
				continue
			}
			open.Set(false)
			switch {
			case r.create:
				slog.Debug("mujica: branch selector create", "name", r.name)
				if opts.OnCreate != nil {
					opts.OnCreate(r.name)
				}
			case r.name != selected.Peek():
				selected.Set(r.name)
				slog.Debug("mujica: branch selector choose", "branch", r.name)
				root.SetChanged()
			}
			return
		}
	}
	search := core.Msg("branch_selector.search")
	field, in := input.TextInput(query, input.TextInputOptions{Placeholder: search, Label: search,
		Leading:  func() { ui.Icon(icons.Must("search")).Style(s.Size(14, 14), s.TextColor(k.TextMuted)) },
		OnSubmit: func() { pick(current()) }})
	field.OnChange(func() { hl.Set(0) })
	in.AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
		n := count()
		if ev.Mods != 0 || n == 0 || ev.Key != ui.KeyDown && ev.Key != ui.KeyUp {
			return false
		}
		step := 1
		if ev.Key == ui.KeyUp {
			step = n - 1
		}
		hl.Set((current() + step) % n)
		return true
	})
	ui.ScrollView().Style(s.Shrink(1), s.MinHeight(0), s.Gap(2)).Role(ui.RoleList).Children(func() {
		ui.Show(func() bool { return count() == 0 }, func() {
			ui.Text(core.Msg("branch_selector.empty")).Style(s.TextColor(k.TextMuted), s.Padding(u*3))
		})
		ui.For(rows.Get, func(r branchSelectorRowData) branchSelectorRowData { return r }, func(r branchSelectorRowData) {
			switch {
			case r.header:
				ui.Text(core.Msg([]string{"branch_selector.local", "branch_selector.remote"}[r.group])).Style(s.Font(theme.SerifFont),
					s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(gitOrnamentText), s.Padding(u*2, u*2, u, u*2))
			case r.create:
				name := core.Msg("branch_selector.create") + " “" + r.name + "”"
				branchSelectorRow(name, "plus", func() bool { return false }, func() bool { return current() == r.at }, func() { pick(r.at) })
			default:
				branchSelectorRow(r.name, "git-branch", func() bool { return r.name == selected.Get() },
					func() bool { return current() == r.at }, func() { pick(r.at) })
			}
		})
	})
}

// branchSelectorRow builds one row to pick.
func branchSelectorRow(label, icon string, chosen, lit func() bool, click func()) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	row := ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.MinHeight(d.ControlHeight()), s.Padding(0, u*2), s.Radius(theme.ControlRadius),
		s.NoShrink(true), s.Cursor(s.CursorPointer), s.Hover(s.Background(k.SurfaceHover)), s.When(lit, s.Background(k.Selection)), core.ColorFade).
		Role(ui.RoleListItem).Label(label).OnClick(click)
	ui.Watch(lit, func(on, _ bool) {
		if on {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	row.Children(func() {
		ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.When(chosen, s.FontWeight(600)))
		ui.Show(chosen, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText)) })
	})
}

func branchSelectorGroup(b Branch) int {
	if b.Remote {
		return 1
	}
	return 0
}

// branchSelectorFilter keeps branches whose name holds the query, locals first.
func branchSelectorFilter(branches []Branch, query string) []Branch {
	q := strings.ToLower(strings.TrimSpace(query))
	var local, remote []Branch
	for _, b := range branches {
		if !strings.Contains(strings.ToLower(b.Name), q) {
			continue
		}
		if b.Remote {
			remote = append(remote, b)
		} else {
			local = append(local, b)
		}
	}
	return append(append(make([]Branch, 0, len(local)+len(remote)), local...), remote...)
}

func branchSelectorHas(branches []Branch, name string) bool {
	for _, b := range branches {
		if b.Name == name {
			return true
		}
	}
	return false
}
