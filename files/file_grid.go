package files

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileGridOptions configure a FileGrid.
type FileGridOptions struct {
	// Thumbnail builds a preview; nil or false shows FileIcon.
	Thumbnail func(e FileEntry) bool
	// ItemWidth defaults to 128 DIP, minimum 28.
	ItemWidth float32
	// OnOpen gets the entry the user opened.
	OnOpen func(e FileEntry)
}

// FileGrid virtualizes thumbnails, file selection and opening; selection holds the chosen paths.
func FileGrid[V ui.ListValue[FileEntry]](entries V, selection *ui.Set[string], opts FileGridOptions) ui.Element {
	if selection == nil {
		panic("mujica: FileGrid needs a state")
	}
	read := core.List[FileEntry](entries)
	if read == nil {
		panic("mujica: FileGrid requires non-nil entries")
	}
	if opts.ItemWidth < 0 {
		panic("mujica: FileGrid ItemWidth is negative")
	}
	w := opts.ItemWidth
	if w == 0 {
		w = 128
	}
	if w < theme.MinHitSize {
		panic("mujica: FileGrid ItemWidth is below the minimum hit size")
	}
	k := core.Tokens()
	thumb := max(0, w-4*core.Density().Unit())
	all := ui.NewMemoFunc(func() []FileEntry { return filesUnique(read(), "mujica: FileGrid needs unique entry paths") }, nil)
	filesPrune(all, selection)
	last := ui.NewSignal("")
	root := ui.Column().Style(s.MinHeight(0))
	return root.Children(func() {
		data.List(last, all, data.ListOptions[FileEntry, string]{
			Key: fileEntryKey, Label: func(e FileEntry) string { return e.Name }, Selection: selection,
			Grid: true, ItemWidth: w, ItemHeight: thumb*0.75 + 56,
			Empty: filesText(core.Msg("file_grid.empty")),
			OnSubmit: func(e FileEntry) {
				slog.Debug("mujica: file_grid open", "dir", e.Dir)
				if opts.OnOpen != nil {
					opts.OnOpen(e)
				}
			},
		}, func(e FileEntry) {
			ui.Box().Style(s.Height(s.Length(thumb*0.75)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
				s.Radius(theme.ControlRadius), s.Background(k.Background)).Children(func() {
				if opts.Thumbnail == nil || !opts.Thumbnail(e) {
					FileIcon(e.Name, FileIconOptions{Folder: e.Dir, Size: 40})
				}
			})
			ui.Text(e.Name).Style(s.SingleLine(true), s.TextAlign(s.Center), s.FontSize(core.FontSize(theme.CaptionSize)))
		}).Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}

func fileEntryKey(e FileEntry) string { return e.Path }

func filesText(text string) func() string { return func() string { return text } }

// filesUnique panics with message unless every entry has a path of its own.
func filesUnique(entries []FileEntry, message string) []FileEntry {
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		if e.Path == "" || seen[e.Path] {
			panic(message)
		}
		seen[e.Path] = true
	}
	return entries
}

// filesPrune drops chosen paths that no entry has, as the entries change.
func filesPrune(all *ui.Memo[[]FileEntry], selection *ui.Set[string]) {
	ui.WatchFunc(all.Get, func(entries, _ []FileEntry) {
		valid := map[string]bool{}
		for _, e := range entries {
			valid[e.Path] = true
		}
		for _, p := range slices.Clone(selection.PeekKeys()) {
			if !valid[p] {
				selection.Delete(p)
			}
		}
	}, nil)
}
