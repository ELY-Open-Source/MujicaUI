package files

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

// ArchiveEntry describes an archive member with a slash-separated Path.
type ArchiveEntry struct {
	Path string
	Dir  bool
	// Size is the unpacked size; Packed the compressed size.
	Size, Packed int64
}

// archiveIndex is the tree built from the entries.
type archiveIndex struct {
	byPath map[string]*ArchiveEntry
	kids   map[string][]string
	roots  []string
	// sums totals a folder's files.
	sums       map[string][2]int64
	files      int
	size, pack int64
}

// ArchiveViewerOptions configure an ArchiveViewer.
type ArchiveViewerOptions struct {
	// Open holds the folders that show their members; nil keeps them in the viewer.
	Open *ui.Set[string]
	// Status follows and shows the caller's listing in progress or failed.
	Status func() data.DataStatus
	Error  func() string
	// OnOpen gets the file the user opened.
	OnOpen func(e ArchiveEntry)
	// OnRetry runs on a click on a failed listing's retry.
	OnRetry func()
}

// ArchiveViewer virtualizes archive entries with sizes and compression ratios; selected is the chosen path.
func ArchiveViewer[V ui.ListValue[ArchiveEntry]](selected *ui.Signal[string], entries V, opts ArchiveViewerOptions) ui.Element {
	if selected == nil {
		panic("mujica: ArchiveViewer needs a state")
	}
	read := core.List[ArchiveEntry](entries)
	if read == nil {
		panic("mujica: ArchiveViewer requires non-nil entries")
	}
	index := ui.NewMemoFunc(func() archiveIndex { return archiveBuild(read()) }, nil)
	ui.Effect(func() { index.Get() })
	u := core.Density().Unit()
	summary := core.Msg("archive_viewer.summary")
	root := ui.Column().Style(s.MinHeight(0), s.Gap(u*2))
	return root.Children(func() {
		code.CodeCaption(func() string {
			ix := index.Get()
			return fmt.Sprintf(summary, ix.files, code.ProcessListBytes(uint64(ix.size)), code.ProcessListBytes(uint64(ix.pack)), archiveRatio(ix.size, ix.pack))
		})
		data.TreeTable(selected, data.TreeTableOptions[string]{
			Roots: func() []string { return index.Get().roots }, Children: func(p string) []string { return index.Get().kids[p] },
			Label: path.Base, Status: opts.Status, Error: opts.Error, Open: opts.Open, OnRetry: opts.OnRetry,
			Empty:   filesText(core.Msg("archive_viewer.empty")),
			Columns: archiveColumns(index),
			OnSubmit: func(p string) {
				if e := index.Peek().byPath[p]; e != nil && !e.Dir {
					slog.Debug("mujica: archive_viewer open")
					if opts.OnOpen != nil {
						opts.OnOpen(*e)
					}
				}
			},
		}).Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}

// sizes are the unpacked and packed bytes of p.
func (ix archiveIndex) sizes(p string) (int64, int64) {
	if e := ix.byPath[p]; e != nil && !e.Dir {
		return e.Size, e.Packed
	}
	t := ix.sums[p]
	return t[0], t[1]
}

func archiveColumns(index *ui.Memo[archiveIndex]) []data.TreeColumn[string] {
	muted := core.Tokens().TextMuted
	cell := func(p string, text func(size, packed int64) string) {
		code.CodeMono(func() string { return text(index.Get().sizes(p)) }).Style(s.TextColor(muted))
	}
	size := func(p string) int64 { n, _ := index.Get().sizes(p); return n }
	gap := core.Density().Unit() * 2
	return []data.TreeColumn[string]{
		{ID: "name", Title: core.Msg("archive_viewer.name"), Compare: strings.Compare, Cell: func(p string) {
			ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() bool { return index.Get().kids[p] != nil }, func(folder bool) {
					FileIcon(p, FileIconOptions{Folder: folder})
				})
				ui.Text(path.Base(p)).Style(s.SingleLine(true))
			})
		}},
		{ID: "size", Title: core.Msg("archive_viewer.size"), Width: 96, Align: s.End,
			Compare: func(a, b string) int { return cmp.Compare(size(a), size(b)) },
			Cell:    func(p string) { cell(p, func(n, _ int64) string { return code.ProcessListBytes(uint64(n)) }) }},
		{ID: "packed", Title: core.Msg("archive_viewer.packed"), Width: 96, Align: s.End,
			Cell: func(p string) { cell(p, func(_, n int64) string { return code.ProcessListBytes(uint64(n)) }) }},
		{ID: "ratio", Title: core.Msg("archive_viewer.ratio"), Width: 72, Align: s.End,
			Cell: func(p string) { cell(p, archiveRatio) }},
	}
}

// archiveRatio formats the saved-size percentage.
func archiveRatio(size, packed int64) string {
	if size <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f%%", 100*(1-float64(packed)/float64(size)))
}

// archiveBuild indexes entries and implied parent directories.
func archiveBuild(entries []ArchiveEntry) archiveIndex {
	ix := archiveIndex{byPath: map[string]*ArchiveEntry{}, kids: map[string][]string{}, sums: map[string][2]int64{}}
	var addDir func(p string)
	link := func(p string) {
		parent := path.Dir(p)
		if parent == "." {
			ix.roots = append(ix.roots, p)
			return
		}
		addDir(parent)
		ix.kids[parent] = append(ix.kids[parent], p)
	}
	addDir = func(p string) {
		if e := ix.byPath[p]; e != nil && !e.Dir {
			panic("mujica: ArchiveEntry file used as a folder: " + p)
		}
		if _, ok := ix.kids[p]; ok {
			return
		}
		ix.kids[p] = []string{}
		link(p)
	}
	for i := range entries {
		e := &entries[i]
		p := strings.Trim(e.Path, "/")
		if p == "" || e.Size < 0 || e.Packed < 0 {
			panic("mujica: ArchiveEntry needs a Path and sizes not negative")
		}
		if _, dup := ix.byPath[p]; dup {
			panic("mujica: duplicate ArchiveEntry " + p)
		}
		if !e.Dir && ix.kids[p] != nil {
			panic("mujica: ArchiveEntry folder used as a file: " + p)
		}
		ix.byPath[p] = e
		if e.Dir {
			addDir(p)
			continue
		}
		link(p)
		ix.files++
		if e.Size > math.MaxInt64-ix.size || e.Packed > math.MaxInt64-ix.pack {
			panic("mujica: ArchiveEntry totals overflow")
		}
		ix.size += e.Size
		ix.pack += e.Packed
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			t := ix.sums[d]
			ix.sums[d] = [2]int64{t[0] + e.Size, t[1] + e.Packed}
		}
	}
	slog.Debug("mujica: archive_viewer index", "files", ix.files)
	return ix
}
