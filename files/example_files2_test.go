package files_test

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/files"
)

func ExampleFileExplorer() {
	current, selection := ui.NewSignal(""), ui.NewSet[string]()
	opts := files.FileExplorerOptions{
		Roots:   []string{"/court"},
		Folders: func(string) []string { return nil },
		Entries: func(string) []files.FileEntry {
			return []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go", Size: 1024}}
		},
	}
	view := func() {
		core.Use(nil, func() {
			files.FileExplorer(current, selection, opts).Style(s.Height(240))
		})
	}
	ui.Render(view, 600, 300, 1)
}

func ExampleFileGrid() {
	entries := []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go"}}
	selection := ui.NewSet[string]()
	view := func() {
		core.Use(nil, func() {
			files.FileGrid(entries, selection, files.FileGridOptions{}).Style(s.Height(240))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePathBar() {
	navigate := func(path string) {}
	view := func() {
		core.Use(nil, func() {
			files.PathBar("/court/chronicles/seals", navigate, files.PathBarOptions{})
		})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleFileOperationProgress() {
	op := files.FileOperation{Kind: files.FileCopy, Done: 2, Total: 10, Current: "seal.go"}
	view := func() {
		core.Use(nil, func() {
			files.FileOperationProgress(func() files.FileOperation { return op }, files.FileOperationOptions{})
		})
	}
	ui.Render(view, 500, 240, 1)
}

func ExampleStorageUsage() {
	segments := []files.StorageSegment{{Label: "Documents", Bytes: 24 << 30}, {Label: "Photos", Bytes: 40 << 30}}
	view := func() {
		core.Use(nil, func() {
			files.StorageUsage(segments, files.StorageUsageOptions{Capacity: 128 << 30, Label: "Court disk"})
		})
	}
	ui.Render(view, 500, 240, 1)
}

func ExampleArchiveViewer() {
	entries := []files.ArchiveEntry{{Path: "court/seal.go", Size: 4000, Packed: 1000}}
	selected := ui.NewSignal("")
	view := func() {
		core.Use(nil, func() {
			files.ArchiveViewer(selected, entries, files.ArchiveViewerOptions{}).Style(s.Height(240))
		})
	}
	ui.Render(view, 600, 300, 1)
}

func ExamplePresenceAvatars() {
	people := []files.Collaborator{{ID: "ada", Name: "Ada Lovelace"}}
	view := func() {
		core.Use(nil, func() {
			files.PresenceAvatars(people, files.PresenceAvatarsOptions{})
		})
	}
	ui.Render(view, 300, 100, 1)
}

func ExampleRemoteCursor() {
	carets := []files.RemoteCaret{{ID: "ada", Name: "Ada", Offset: 4, Anchor: 4}}
	view := func() {
		core.Use(nil, func() {
			ui.Box().Style(s.Size(300, 100)).Children(func() {
				files.RemoteCursor(carets, files.RemoteCursorOptions{
					Caret: func(offset int) ui.Rect { return ui.Rect{X: float32(offset) * 8, Y: 20, H: 20} },
				})
			})
		})
	}
	ui.Render(view, 320, 120, 1)
}
