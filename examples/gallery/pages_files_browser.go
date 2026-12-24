package main

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/files"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var filesFolders = map[string][]string{
	"/court":            {"chronicles/", "decrees/", "seal.go", "notes.md"},
	"/court/chronicles": {"first.md", "second.md"},
	"/court/decrees":    {"42.pdf", "crest.png"},
}

func filesEntries(dir string) []files.FileEntry {
	var entries []files.FileEntry
	for _, n := range filesFolders[dir] {
		name := strings.TrimSuffix(n, "/")
		entries = append(entries, files.FileEntry{Path: path.Join(dir, name), Name: name, Dir: name != n, Size: 2048})
	}
	return entries
}

// filesButton is a primary button.
func filesButton(label string, fn func()) ui.Element {
	return input.Button(label, fn, input.ButtonOptions{})
}

// filesSelected lists the chosen paths in order.
func filesSelected(selection *ui.Set[string]) []string {
	return slices.Sorted(slices.Values(selection.PeekKeys()))
}

func fileExplorerDemo(log func(string)) {
	current, selection := ui.NewSignal("/court"), ui.NewSet[string]()
	disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, empty, "Empty folder")
	last := current.Peek()
	r := files.FileExplorer(current, selection, files.FileExplorerOptions{
		Roots: []string{"/court"},
		Folders: func(dir string) []string {
			var dirs []string
			for _, e := range filesEntries(dir) {
				if e.Dir {
					dirs = append(dirs, e.Path)
				}
			}
			return dirs
		},
		Entries: func(dir string) []files.FileEntry {
			if empty.Get() {
				return nil
			}
			return filesEntries(dir)
		},
		OnOpen: func(e files.FileEntry) { log("Open: " + e.Path) },
	}).Style(s.Height(320), s.Width(s.Fill)).Disabled(disabled)
	r.OnChange(func() {
		if now := current.Peek(); now != last {
			last = now
			log("Navigate: " + now)
			return
		}
		log(fmt.Sprintf("Selected: %v", filesSelected(selection)))
	})
}

func fileGridDemo(log func(string)) {
	selection := ui.NewSet[string]()
	disabled, thumbs, empty := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	all := append(filesEntries("/court"), filesEntries("/court/decrees")...)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, thumbs, "Thumbnails")
	mediaCheck(log, empty, "Empty")
	entries := func() []files.FileEntry {
		if empty.Get() {
			return nil
		}
		return all
	}
	ui.DynamicOn(thumbs.Get, func(show bool) {
		files.FileGrid(entries, selection, files.FileGridOptions{
			Thumbnail: func(e files.FileEntry) bool {
				if !show || files.FileKindOf(e.Name) != files.FileImage {
					return false
				}
				display.Image(mediaBitmaps[0], display.ImageOptions{Alt: e.Name}).Style(s.Width(s.Fill), s.Height(s.Fill))
				return true
			},
			OnOpen: func(e files.FileEntry) { log("Open: " + e.Path) },
		}).Style(s.Height(320), s.Width(s.Fill)).Disabled(disabled).OnChange(func() {
			log(fmt.Sprintf("Selected: %v", filesSelected(selection)))
		})
	})
}

func fileIconDemo(log func(string)) {
	name := ui.NewSignal("seal.go")
	folder, open, size := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(32.0)
	field, _ := input.TextInput(name, input.TextInputOptions{Label: "File name"})
	field.OnChange(func() { log("File name changed") })
	mediaCheck(log, folder, "Folder")
	ui.Show(folder.Get, func() { mediaCheck(log, open, "Open folder") })
	number, _ := input.NumberInput(size, input.NumberInputOptions{Min: 20, Max: 64, Step: 4, Label: "Icon size"})
	number.OnChange(func() { log(fmt.Sprintf("Size: %.0f", size.Peek())) })
	type look struct {
		folder bool
		size   float32
	}
	ui.DynamicOn(func() look { return look{folder.Get(), float32(size.Get())} }, func(l look) {
		opts := files.FileIconOptions{Folder: l.folder, Size: l.size}
		if l.folder {
			opts.Open = open.Get
		}
		files.FileIcon(name, opts)
	})
	ui.Row().Style(s.Gap(12)).Children(func() {
		for _, name := range []string{"seal.go", "notes.md", "crest.png", "deed.pdf", "ledger.zip", "hymn.mp3", "rite.mov", "blob"} {
			files.FileIcon(name, files.FileIconOptions{Size: 32})
		}
	})
}

func filePreviewDemo(log func(string)) {
	kind, status, closed := ui.NewSignal(0), ui.NewSignal(data.DataReady), ui.NewSignal(false)
	kinds := []input.SelectOption[int]{{Value: 0, Label: "Code"}, {Value: 1, Label: "Text"}, {Value: 2, Label: "Image"}, {Value: 3, Label: "Unsupported"}}
	input.Select(kind, kinds, input.SelectOptions{Label: "Preview type"}).OnChange(func() {
		log("Preview type changed")
		closed.Set(false)
	})
	filesStatus(log, status)
	file := func() files.PreviewFile {
		return []files.PreviewFile{{Name: "seal.go", Text: "package court\n\nfunc Seal() {}"}, {Name: "notes.md", Text: "The seal of the court."}, {Name: "crest.png", Image: mediaBitmaps[0]}, {Name: "deed.pdf", Size: 4096}}[kind.Get()]
	}
	ui.Show(closed.Get, func() {
		filesButton("Show preview", func() {
			closed.Set(false)
			log("Preview reopened")
		})
	}, func() {
		files.FilePreview(file, files.FilePreviewOptions{Status: status.Get, Error: func() string { return "Reading failed" },
			OnClose: func() {
				closed.Set(true)
				log("Preview closed")
			},
			OnOpen: func() { log("Open: " + file().Name) },
			OnRetry: func() {
				status.Set(data.DataReady)
				log("Read retried")
			},
		}).Style(s.Height(280), s.Width(s.Fill))
	})
}

func filesStatus(log func(string), value *ui.Signal[data.DataStatus]) {
	states := []input.SelectOption[data.DataStatus]{{Value: data.DataReady, Label: "Ready"}, {Value: data.DataLoading, Label: "Loading"}, {Value: data.DataFailed, Label: "Failed"}}
	input.Select(value, states, input.SelectOptions{Label: "Load status"}).OnChange(func() { log(fmt.Sprintf("Status: %d", value.Peek())) })
}

func pathBarDemo(log func(string)) {
	at, disabled := ui.NewSignal("/court/chronicles/royal/archives/seals"), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	field, _ := input.TextInput(at, input.TextInputOptions{Label: "Path"})
	field.OnChange(func() { log("Path changed") })
	ui.Show(func() bool { return strings.Trim(at.Get(), "/") == "" }, func() { ui.Text("Enter a path") }, func() {
		files.PathBar(at, func(to string) {
			at.Set(to)
			log("Navigate: " + to)
		}, files.PathBarOptions{}).Disabled(disabled)
	})
}

func renameInlineDemo(log func(string)) {
	name := ui.NewSignal("seal.txt")
	editing, disabled, folder := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, folder, "Folder")
	filesButton("Rename", func() {
		editing.Set(true)
		log("Rename started")
	}).Disabled(disabled)
	ui.DynamicOn(folder.Get, func(dir bool) {
		files.RenameInline(name, editing, files.RenameInlineOptions{Folder: dir,
			Validate: func(name string) string {
				if strings.ContainsAny(name, "/\\") {
					return "Name contains a path separator"
				}
				return ""
			},
			OnCancel: func() { log("Rename canceled") },
		}).Disabled(disabled).OnChange(func() { log("Renamed: " + name.Peek()) })
	})
}

func fileOperationProgressDemo(log func(string)) {
	kind, done := ui.NewSignal(files.FileCopy), ui.NewSignal(0)
	disabled, conflict, canceled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, conflict, "Conflict")
	kinds := []input.SelectOption[files.FileOperationKind]{{Value: files.FileCopy, Label: "Copy"}, {Value: files.FileMove, Label: "Move"}, {Value: files.FileDelete, Label: "Delete"}}
	input.Select(kind, kinds, input.SelectOptions{Label: "Operation"}).OnChange(func() { log("Operation changed") })
	const total = 10
	filesButton("Advance", func() {
		done.Set(done.Peek() + 1)
		log(fmt.Sprintf("Done: %d", done.Peek()))
	}).Disabled(func() bool { return done.Get() == total })
	filesButton("Reset", func() {
		done.Set(0)
		canceled.Set(false)
		log("Operation reset")
	})
	op := func() files.FileOperation {
		o := files.FileOperation{Kind: kind.Get(), Done: done.Get(), Total: total, Current: "seal.go"}
		if conflict.Get() {
			o.Conflict = "seal.go"
		}
		return o
	}
	files.FileOperationProgress(op, files.FileOperationOptions{
		OnCancel: func() {
			canceled.Set(true)
			log("Operation canceled")
		},
		OnResolve: func(choice files.ConflictChoice, applyAll bool) {
			conflict.Set(false)
			log(fmt.Sprintf("Conflict: %d; apply all: %v", choice, applyAll))
		},
	}).Disabled(func() bool { return disabled.Get() || canceled.Get() })
}

func filesTransfers() []files.QueuedTransfer {
	return []files.QueuedTransfer{
		{ID: "a", Name: "ledger.zip", Upload: true, Status: files.TransferActive, Done: 30, Total: 120},
		{ID: "b", Name: "crest.png", Status: files.TransferPaused, Done: 1, Total: 4},
		{ID: "c", Name: "deed.pdf", Upload: true, Status: files.TransferFailed, Total: 2, Error: "Network lost"},
	}
}

func transferQueueDemo(log func(string)) {
	items := ui.NewSignalFunc(filesTransfers(), nil)
	disabled := ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	filesButton("Reset", func() {
		items.Set(filesTransfers())
		log("Queue reset")
	})
	files.TransferQueue(items, files.TransferQueueOptions{OnAction: func(action files.TransferAction, id string) {
		all := slices.Clone(items.Peek())
		if i := slices.IndexFunc(all, func(t files.QueuedTransfer) bool { return t.ID == id }); i >= 0 {
			switch action {
			case files.TransferPause:
				all[i].Status = files.TransferPaused
			case files.TransferResume, files.TransferRetry:
				all[i].Status = files.TransferActive
			case files.TransferRemove:
				all = slices.Delete(all, i, i+1)
			}
		}
		items.Set(all)
		log(fmt.Sprintf("Transfer %s: %d", id, action))
	}}).Style(s.Height(260), s.Width(s.Fill)).Disabled(disabled)
}

func storageUsageDemo(log func(string)) {
	photos := ui.NewSignal(40.0)
	number, _ := input.NumberInput(photos, input.NumberInputOptions{Min: 0, Max: 92, Step: 1, Label: "Photos (GB)"})
	number.OnChange(func() { log(fmt.Sprintf("Photos: %.0f GB", photos.Peek())) })
	segments := func() []files.StorageSegment {
		return []files.StorageSegment{{Label: "Documents", Bytes: 24 << 30}, {Label: "Photos", Bytes: int64(photos.Get()) * (1 << 30)}, {Label: "Apps", Bytes: 12 << 30}}
	}
	files.StorageUsage(segments, files.StorageUsageOptions{Capacity: 128 << 30, Label: "Court disk"}).Style(s.Width(s.Fill))
}

func filesRecent() []files.RecentFile {
	now := time.Date(2026, 10, 5, 15, 0, 0, 0, time.UTC)
	return []files.RecentFile{{Path: "/court/seal.go", Opened: now}, {Path: "/court/notes.md", Opened: now.AddDate(0, 0, -1)}, {Path: "/court/crest.png", Opened: now.AddDate(0, 0, -4)}, {Path: "/court/charter.pdf", Opened: now.AddDate(0, -1, 0)}}
}

func recentFilesDemo(log func(string)) {
	recent := ui.NewSignalFunc(filesRecent(), nil)
	chosen, disabled := ui.NewSignal(""), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	filesButton("Reset", func() {
		recent.Set(filesRecent())
		log("Recent files reset")
	})
	files.RecentFiles(recent, chosen, files.RecentFilesOptions{
		Now:    func() time.Time { return time.Date(2026, 10, 5, 15, 0, 0, 0, time.UTC) },
		OnOpen: func(f files.RecentFile) { log("Open: " + f.Path) },
		OnClear: func() {
			recent.Set(nil)
			log("Recent files cleared")
		},
		OnRemove: func(p string) {
			recent.Set(slices.DeleteFunc(slices.Clone(recent.Peek()), func(f files.RecentFile) bool { return f.Path == p }))
			log("Removed: " + p)
		},
	}).Style(s.Height(320), s.Width(s.Fill)).Disabled(disabled)
}

func archiveViewerDemo(log func(string)) {
	selected, status, empty := ui.NewSignal(""), ui.NewSignal(data.DataReady), ui.NewSignal(false)
	all := []files.ArchiveEntry{{Path: "court/seal.go", Size: 4000, Packed: 1000}, {Path: "court/decrees/42.pdf", Size: 6000, Packed: 5000}, {Path: "README.md", Size: 1000, Packed: 400}}
	filesStatus(log, status)
	mediaCheck(log, empty, "Empty")
	entries := func() []files.ArchiveEntry {
		if empty.Get() {
			return nil
		}
		return all
	}
	files.ArchiveViewer(selected, entries, files.ArchiveViewerOptions{Status: status.Get, Error: func() string { return "Invalid archive" },
		OnOpen: func(e files.ArchiveEntry) { log("Open archive entry: " + e.Path) },
		OnRetry: func() {
			status.Set(data.DataReady)
			log("Archive read retried")
		},
	}).Style(s.Height(280), s.Width(s.Fill))
}
