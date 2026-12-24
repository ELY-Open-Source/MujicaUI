package git

import (
	"fmt"
	"log/slog"
	"path"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChangedFile is a changed file in the tree or index.
type ChangedFile struct {
	Path   string
	Status GitStatus
	// Staged puts the file in the index group.
	Staged bool
}

// changesKey identifies a row: a group header, or a file in the tree or index.
type changesKey struct {
	header int
	staged bool
	path   string
}

// changesRow is a header, with its count, or a file.
type changesRow struct {
	header, count int
	file          ChangedFile
}

// ChangesListState is a ChangesList's selection; the zero chooses nothing.
type ChangesListState struct {
	selected ui.Signal[changesKey]
	// at maps a file's row to its place in the files.
	at map[changesKey]int
}

// Selected returns the chosen file's index, or -1.
func (st *ChangesListState) Selected() int {
	if i, ok := st.at[st.selected.Get()]; ok {
		return i
	}
	return -1
}

// ChangesListOptions configure a ChangesList.
type ChangesListOptions struct {
	// OnAction runs on "stage" or "unstage" with a path, or "stage_all" or "unstage_all".
	OnAction func(action, path string)
	// OnSubmit runs on Enter or a double click on a file.
	OnSubmit func(ChangedFile)
}

func changesListKey(r changesRow) changesKey {
	return changesKey{r.header, r.file.Staged, r.file.Path}
}

// ChangesList groups staged and unstaged files; give it a height.
func ChangesList[V ui.ListValue[ChangedFile]](state *ChangesListState, files V, opts ChangesListOptions) ui.Element {
	if state == nil {
		panic("mujica: ChangesList requires non-nil state")
	}
	if core.IsNil(files) {
		panic("mujica: ChangesList requires non-nil files")
	}
	read := core.List[ChangedFile](files)
	rows := ui.NewMemoFunc(func() []changesRow {
		all := read()
		order, staged := changesListRows(all)
		out := make([]changesRow, len(order))
		at := map[changesKey]int{}
		for i, f := range order {
			switch f {
			case -1:
				out[i] = changesRow{header: f, count: staged}
			case -2:
				out[i] = changesRow{header: f, count: len(all) - staged}
			default:
				out[i] = changesRow{file: all[f]}
				at[changesListKey(out[i])] = f
			}
		}
		core.Unique(out, changesListKey, "mujica: ChangesList")
		state.at = at
		slog.Debug("mujica: changes list regroup", "files", len(all), "staged", staged)
		return out
	}, nil)
	k := core.Tokens()
	act := func(action, file string) {
		slog.Debug("mujica: changes list action", "action", action, "path", file)
		if opts.OnAction != nil {
			opts.OnAction(action, file)
		}
	}
	outer := ui.Column().Style(s.Align(s.Stretch))
	return outer.Children(func() {
		l := ui.List(rows, changesListKey, func(r changesRow, lr ui.ListRow) { changesListRow(r, lr, act) }).
			Select(&state.selected).SelectionColor(k.Selection).
			Header(func(r changesRow) bool { return r.header < 0 }).
			RowLabel(func(r changesRow) string { return r.file.Path })
		if opts.OnSubmit != nil {
			l.OnActivate(func(r changesRow) { opts.OnSubmit(r.file) })
		}
		l.Style(s.Grow(1), s.MinHeight(0), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).
			OnChange(func() { outer.SetChanged() })
	})
}

// changesListRow builds a header or a file row.
func changesListRow(r changesRow, lr ui.ListRow, act func(action, file string)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	row := ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.MinHeight(d.ControlHeight()), s.Padding(0, u*2, 0, u*3), s.Grow(1))
	if r.header < 0 {
		key, all, icon := "changes_list.staged", "unstage_all", "minus"
		if r.header == -2 {
			key, all, icon = "changes_list.unstaged", "stage_all", "plus"
		}
		row.Style(s.Background(k.Background)).Children(func() {
			ui.Text(fmt.Sprintf(core.Msg(key), r.count)).Style(s.Font(theme.SerifFont), s.FontWeight(600),
				s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(gitOrnamentText), s.Grow(1))
			name := core.Msg("changes_list." + all)
			core.IconAction(icons.Must(icon), name, func() { act(all, "") }).Tooltip(name).Disabled(r.count == 0)
		})
		return
	}
	cf := r.file
	row.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(4), s.Bottom(4), s.Width(3), s.Radius(1.5), s.Background(k.AccentText)).
			Role(ui.RoleNone).Hidden(func() bool { return !lr.Selected() })
		GitStatusBadge(cf.Status, GitStatusBadgeOptions{})
		dir := path.Dir(cf.Path)
		ui.Text(path.Base(cf.Path)).Style(s.SingleLine(true), s.NoShrink(true), s.MaxWidth(240))
		if dir != "." {
			ui.Text(dir).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true), s.MinWidth(0))
		}
		ui.Spacer()
		id, icon := "stage", "plus"
		if cf.Staged {
			id, icon = "unstage", "minus"
		}
		core.IconAction(icons.Must(icon), core.Msg("changes_list."+id)+" "+cf.Path, func() { act(id, cf.Path) }).Tooltip(core.Msg("changes_list." + id))
	})
}

// changesListRows orders staged files, then unstaged, each under a header.
func changesListRows(files []ChangedFile) ([]int, int) {
	rows := []int{-1}
	for i, f := range files {
		if f.Path == "" {
			panic("mujica: ChangedFile needs a Path")
		}
		gitStatusIndex(f.Status)
		if f.Staged {
			rows = append(rows, i)
		}
	}
	staged := len(rows) - 1
	rows = append(rows, -2)
	for i, f := range files {
		if !f.Staged {
			rows = append(rows, i)
		}
	}
	return rows, staged
}
