package files

import (
	"cmp"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RecentFile is a file the user opened.
type RecentFile struct {
	Path   string
	Opened time.Time
}

// RecentFilesOptions configure a RecentFiles.
type RecentFilesOptions struct {
	// Now follows and dates the groups; nil or zero uses the frame's time.
	Now func() time.Time
	// OnOpen gets the file the user opened.
	OnOpen func(f RecentFile)
	// OnRemove asks to drop one file; OnClear all of them.
	OnRemove func(path string)
	OnClear  func()
}

// recentRow holds a group header or file index.
type recentRow struct{ group, file int }

// recentItem is a row of the list: a group's header or a file.
type recentItem struct {
	key    string
	group  int
	header bool
	file   RecentFile
}

// RecentFiles groups recent files by time and supports clearing; chosen holds the chosen file's path.
func RecentFiles[V ui.ListValue[RecentFile]](files V, chosen *ui.Signal[string], opts RecentFilesOptions) ui.Element {
	if chosen == nil {
		panic("mujica: RecentFiles needs a state")
	}
	read := core.List[RecentFile](files)
	if read == nil {
		panic("mujica: RecentFiles requires non-nil files")
	}
	today := recentToday(opts.Now)
	rows := ui.NewMemoFunc(func() []recentItem { return recentItems(read(), today.Get()) }, nil)
	ui.Effect(func() { rows.Get() })
	d := core.Density()
	title, clear, empty := core.Msg("recent_files.title"), core.Msg("recent_files.clear"), core.Msg("recent_files.empty")
	root := code.CodePanel()
	some := func() bool { return len(rows.Get()) > 0 }
	return root.Children(func() {
		code.CodeHeader(func() {
			ui.Text(title).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.Grow(1))
			ui.Show(some, func() {
				input.Button(clear, func() {
					slog.Debug("mujica: recent_files clear")
					if opts.OnClear != nil {
						opts.OnClear()
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }}).Style(s.MinHeight(theme.MinHitSize))
			})
		})
		ui.Show(some, func() { recentList(rows, chosen, root, opts) }, func() {
			code.CodeCaption(empty).Style(s.Padding(d.Unit() * 4))
		})
	})
}

// recentToday follows the day that the groups count from, looking again after each frame.
func recentToday(now func() time.Time) *ui.Signal[time.Time] {
	c := ui.Current()
	day := func() time.Time {
		var at time.Time
		if now != nil {
			at = now()
		}
		if at.IsZero() {
			at = c.Now()
		}
		return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, at.Location())
	}
	out := ui.NewSignalFunc(ui.Untrack(day), time.Time.Equal)
	ui.AfterFrame(func() { out.Set(ui.Untrack(day)) })
	return out
}

func recentList(rows *ui.Memo[[]recentItem], chosen *ui.Signal[string], root ui.Element, opts RecentFilesOptions) {
	k := core.Tokens()
	names := recentGroupNames()
	remove := core.Msg("recent_files.remove")
	heading := ui.NewMemo(func() s.Color {
		r := core.Resolved()
		return r.Ornament.Mix(r.Text, 0.2)
	})
	list := code.CodeRows(rows, func(it recentItem) string { return it.key }, chosen, func(it recentItem) {
		if it.header {
			ui.Text(names[it.group]).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.Dynamic(func() s.Attr { return s.TextColor(heading.Get()) }), s.Grow(1))
			return
		}
		f := it.file
		FileIcon(f.Path, FileIconOptions{})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(path.Base(f.Path)).Style(s.SingleLine(true))
			code.CodeCaption(path.Dir(f.Path))
		})
		when := f.Opened.Format("15:04")
		if it.group >= 2 {
			when = f.Opened.Format("Jan 2")
		}
		code.CodeCaption(when).Style(s.NoShrink(true))
		core.IconAction(icons.Must("x"), fmt.Sprintf(remove, path.Base(f.Path)), func() {
			slog.Debug("mujica: recent_files remove")
			if opts.OnRemove != nil {
				opts.OnRemove(f.Path)
			}
		})
	})
	list.Header(func(it recentItem) bool { return it.header }).RowLabel(func(it recentItem) string {
		if it.header {
			return names[it.group]
		}
		return path.Base(it.file.Path)
	}).OnActivate(func(it recentItem) {
		if !it.header {
			slog.Debug("mujica: recent_files open")
			if opts.OnOpen != nil {
				opts.OnOpen(it.file)
			}
		}
	}).Style(s.Background(k.Surface)).OnChange(func() { root.SetChanged() })
}

func recentGroupNames() [4]string {
	return [4]string{core.Msg("recent_files.today"), core.Msg("recent_files.yesterday"), core.Msg("recent_files.week"), core.Msg("recent_files.earlier")}
}

// recentItems are the rows of files, grouped before today.
func recentItems(files []RecentFile, today time.Time) []recentItem {
	core.Unique(files, func(f RecentFile) string { return f.Path }, "mujica: RecentFiles")
	var out []recentItem
	for _, r := range recentGroup(files, today) {
		if r.file < 0 {
			// No path holds a NUL, so a header's key is its own.
			out = append(out, recentItem{key: "\x00" + strconv.Itoa(r.group), group: r.group, header: true})
			continue
		}
		out = append(out, recentItem{key: files[r.file].Path, group: r.group, file: files[r.file]})
	}
	return out
}

// recentGroup sorts files into relative-day groups.
func recentGroup(files []RecentFile, now time.Time) []recentRow {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	idx := make([]int, len(files))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int { return cmp.Compare(files[b].Opened.UnixNano(), files[a].Opened.UnixNano()) })
	group := func(t time.Time) int {
		switch {
		case !t.Before(today):
			return 0
		case !t.Before(today.AddDate(0, 0, -1)):
			return 1
		case !t.Before(today.AddDate(0, 0, -6)):
			return 2
		}
		return 3
	}
	var flat []recentRow
	last := -1
	for _, i := range idx {
		g := group(files[i].Opened)
		if g != last {
			flat = append(flat, recentRow{g, -1})
			last = g
		}
		flat = append(flat, recentRow{g, i})
	}
	return flat
}
