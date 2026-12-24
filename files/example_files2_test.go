//go:build mujica_old

package files_test

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/files"
)

func ExampleFileExplorer() {
	var state files.FileExplorerState
	opts := files.FileExplorerOptions{
		Roots:   []string{"/court"},
		Folders: func(string) []string { return nil },
		Entries: func(string) []files.FileEntry {
			return []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go", Size: 1024}}
		},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.FileExplorer(c, &state, opts).Element.Height(240)
	}
	ui.Render(view, 600, 300, 1)
}

func ExampleFileGrid() {
	entries := []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go"}}
	var state files.FileGridState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.FileGrid(c, entries, &state, files.FileGridOptions{}).Element.Height(240)
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePathBar() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.PathBar(c, "/court/chronicles/seals", files.PathBarOptions{})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleFileOperationProgress() {
	op := files.FileOperation{Kind: files.FileCopy, Done: 2, Total: 10, Current: "seal.go"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.FileOperationProgress(c, op, files.FileOperationOptions{})
	}
	ui.Render(view, 500, 240, 1)
}

func ExampleStorageUsage() {
	segments := []files.StorageSegment{{Label: "Documents", Bytes: 24 << 30}, {Label: "Photos", Bytes: 40 << 30}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.StorageUsage(c, segments, files.StorageUsageOptions{Capacity: 128 << 30, Label: "Court disk"})
	}
	ui.Render(view, 500, 240, 1)
}

func ExampleArchiveViewer() {
	entries := []files.ArchiveEntry{{Path: "court/seal.go", Size: 4000, Packed: 1000}}
	var state files.ArchiveViewerState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.ArchiveViewer(c, entries, &state, files.ArchiveViewerOptions{}).Element.Height(240)
	}
	ui.Render(view, 600, 300, 1)
}

func ExamplePresenceAvatars() {
	people := []files.Collaborator{{ID: "ada", Name: "Ada Lovelace"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.PresenceAvatars(c, people, files.PresenceAvatarsOptions{})
	}
	ui.Render(view, 300, 100, 1)
}

func ExampleRemoteCursor() {
	carets := []files.RemoteCaret{{ID: "ada", Name: "Ada", Offset: 4, Anchor: 4}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		ui.Box(c).Size(300, 100).Children(func() {
			files.RemoteCursor(c, carets, files.RemoteCursorOptions{
				Caret: func(offset int) ui.Rect { return ui.Rect{X: float32(offset) * 8, Y: 20, H: 20} },
			})
		})
	}
	ui.Render(view, 320, 120, 1)
}
