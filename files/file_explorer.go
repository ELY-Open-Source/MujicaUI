package files

import (
	"log/slog"
	"path"
	"runtime"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileEntry identifies a file or folder by slash-separated Path.
type FileEntry struct {
	Path, Name string
	Dir        bool
	Size       int64
	Modified   time.Time
}

// FileExplorerOptions configure a FileExplorer.
type FileExplorerOptions struct {
	// Roots are the top folders of the tree.
	Roots []string
	// Folders returns subfolders; required, nil means a leaf. It follows the signals it reads.
	Folders func(dir string) []string
	// Entries returns a folder's files and folders; required. It follows the signals it reads.
	Entries func(dir string) []FileEntry
	// OnOpen gets a file the user opened.
	OnOpen func(e FileEntry)
}

// fileHistory is the folders gone through, to step back and forward.
type fileHistory struct {
	back, forward *ui.Signal[[]string]
	// at is the folder shown before the current one changed.
	at string
}

// follow records the folder left as dir shows.
func (h *fileHistory) follow(dir string) {
	if dir == h.at {
		return
	}
	if h.at != "" {
		h.back.Set(append(slices.Clone(h.back.Peek()), h.at))
	}
	h.forward.Set(nil)
	h.at = dir
}

// FileExplorer combines folder navigation, history and file selection; current defaults to the first root, selection holds the chosen paths.
func FileExplorer(current *ui.Signal[string], selection *ui.Set[string], opts FileExplorerOptions) ui.Element {
	if current == nil || selection == nil || opts.Folders == nil || opts.Entries == nil || len(opts.Roots) == 0 {
		panic("mujica: FileExplorer needs a state, Roots, Folders and Entries")
	}
	u := core.Density().Unit()
	h := &fileHistory{back: ui.NewSignalFunc[[]string](nil, slices.Equal), forward: ui.NewSignalFunc[[]string](nil, slices.Equal), at: current.Peek()}
	open := ui.NewSet(opts.Roots...)
	reveal := func(dir string) {
		for _, a := range fileExplorerAncestors(dir, opts.Roots) {
			open.Add(a)
		}
	}
	c := ui.Current()
	var backButton, forwardButton, upButton ui.Element
	// A button that turns off drops the focus, so another takes it and the shortcuts stay.
	keep := func(used, next ui.Element, off bool) {
		if off && used.Valid() && used.Focused() {
			c.Post(func() { next.Focus() })
		}
	}
	ui.Watch(current.Get, func(dir, _ string) {
		if dir == "" {
			current.Set(opts.Roots[0])
			return
		}
		if dir != h.at {
			if h.at != "" {
				selection.Clear()
				slog.Debug("mujica: file_explorer navigate", "depth", strings.Count(dir, "/"))
			}
			// Forward turns off as a new folder shows.
			keep(forwardButton, backButton, true)
			h.follow(dir)
		}
		reveal(dir)
	})
	all := ui.NewMemoFunc(func() []FileEntry {
		return filesUnique(opts.Entries(current.Get()), "mujica: FileExplorer needs unique entry paths")
	}, nil)
	filesPrune(all, selection)
	root := ui.Column().Style(s.MinHeight(0), s.Gap(u*2))
	navigate := func(dir string) {
		if dir != current.Peek() {
			current.Set(dir)
			root.SetChanged()
		}
	}
	step := func(from, to *ui.Signal[[]string]) {
		list := from.Peek()
		if len(list) == 0 {
			return
		}
		dir := list[len(list)-1]
		to.Set(append(slices.Clone(to.Peek()), current.Peek()))
		from.Set(slices.Clone(list[:len(list)-1]))
		h.at = dir
		selection.Clear()
		reveal(dir)
		navigate(dir)
	}
	back := func() {
		keep(backButton, forwardButton, len(h.back.Peek()) == 1)
		step(h.back, h.forward)
	}
	forward := func() {
		keep(forwardButton, backButton, len(h.forward.Peek()) == 1)
		step(h.forward, h.back)
	}
	up := func() {
		parent := fileExplorerParent(current.Peek(), opts.Roots)
		keep(upButton, backButton, fileExplorerParent(parent, opts.Roots) == parent)
		navigate(parent)
	}
	if runtime.GOOS == "darwin" {
		root.OnShortcut(ui.Super, ui.KeyBracketLeft, back).OnShortcut(ui.Super, ui.KeyBracketRight, forward).OnShortcut(ui.Super, ui.KeyUp, up)
	} else {
		root.OnShortcut(ui.Alt, ui.KeyLeft, back).OnShortcut(ui.Alt, ui.KeyRight, forward).OnShortcut(ui.Alt, ui.KeyUp, up)
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			backButton = core.IconAction(icons.Must("chevron-left"), core.Msg("file_explorer.back"), back).
				Disabled(func() bool { return len(h.back.Get()) == 0 })
			forwardButton = core.IconAction(icons.Must("chevron-right"), core.Msg("file_explorer.forward"), forward).
				Disabled(func() bool { return len(h.forward.Get()) == 0 })
			upButton = core.IconAction(icons.Must("arrow-up"), core.Msg("file_explorer.up"), up).
				Disabled(func() bool { return fileExplorerParent(current.Get(), opts.Roots) == current.Get() })
			PathBar(current, navigate, PathBarOptions{})
		})
		ui.Row().Style(s.Grow(1), s.MinHeight(core.Density().ControlHeight()*4), s.Gap(u*2), s.Align(s.Stretch)).Children(func() {
			data.Tree(current, data.TreeOptions[string]{Roots: func() []string { return opts.Roots }, Children: opts.Folders,
				Label: path.Base, Open: open}).Style(s.Width(220), s.NoShrink(true)).OnChange(func() { root.SetChanged() })
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				fileExplorerList(all, selection, root, navigate, opts.OnOpen)
			})
		})
	})
}

// fileExplorerList shows the current folder's entries.
func fileExplorerList(all *ui.Memo[[]FileEntry], selection *ui.Set[string], root ui.Element, navigate func(string), onOpen func(FileEntry)) {
	data.List(ui.NewSignal(""), all, data.ListOptions[FileEntry, string]{
		Key: fileEntryKey, Label: func(e FileEntry) string { return e.Name }, Selection: selection,
		Empty: filesText(core.Msg("file_explorer.empty")),
		OnSubmit: func(e FileEntry) {
			if e.Dir {
				navigate(e.Path)
				return
			}
			slog.Debug("mujica: file_explorer open")
			if onOpen != nil {
				onOpen(e)
			}
		},
	}, fileExplorerRow).Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
}

// fileExplorerAncestors lists the folders above dir, inside its root.
func fileExplorerAncestors(dir string, roots []string) []string {
	var out []string
	for p := dir; ; {
		parent := fileExplorerParent(p, roots)
		if parent == p {
			return out
		}
		out = append(out, parent)
		p = parent
	}
}

// fileExplorerParent is dir's parent, or dir itself at a root.
func fileExplorerParent(dir string, roots []string) string {
	for _, r := range roots {
		if dir == r {
			return dir
		}
	}
	p := path.Dir(dir)
	if p == "." || p == dir {
		return dir
	}
	return p
}

func fileExplorerRow(e FileEntry) {
	muted := s.Of(s.TextColor(core.Tokens().TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.NoShrink(true))
	FileIcon(e.Name, FileIconOptions{Folder: e.Dir})
	ui.Text(e.Name).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	if !e.Dir {
		ui.Text(code.ProcessListBytes(uint64(max(e.Size, 0)))).Style(muted)
	}
	if !e.Modified.IsZero() {
		ui.Text(e.Modified.Format("2006-01-02 15:04")).Style(muted)
	}
}
