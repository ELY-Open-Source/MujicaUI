package main

const filesFileExplorerCode = `current, selection := ui.NewSignal(""), ui.NewSet[string]()
opts := files.FileExplorerOptions{
	Roots:   []string{"/court"},
	Folders: func(string) []string { return nil },
	Entries: func(string) []files.FileEntry {
		return []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go", Size: 1024}}
	},
}
view := func() {
	files.FileExplorer(current, selection, opts).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 600, 300, 1)`

const filesFileGridCode = `entries := []files.FileEntry{{Path: "/court/seal.go", Name: "seal.go"}}
selection := ui.NewSet[string]()
view := func() {
	files.FileGrid(entries, selection, files.FileGridOptions{}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`

const filesFileIconCode = `view := func() {
	files.FileIcon("seal.go", files.FileIconOptions{Size: 32})
}
ui.Render(func() { core.Use(nil, view) }, 100, 80, 1)`

const filesFilePreviewCode = `file := files.PreviewFile{Name: "seal.go", Text: "package court\nfunc Seal() {}"}
view := func() {
	files.FilePreview(func() files.PreviewFile { return file }, files.FilePreviewOptions{}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 500, 300, 1)`

const filesPathBarCode = `navigate := func(path string) {}
view := func() {
	files.PathBar("/court/chronicles/seals", navigate, files.PathBarOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 100, 1)`

const filesRenameInlineCode = `name, editing := ui.NewSignal("seal.txt"), ui.NewSignal(true)
view := func() {
	files.RenameInline(name, editing, files.RenameInlineOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 100, 1)`

const filesFileOperationProgressCode = `op := files.FileOperation{Kind: files.FileCopy, Done: 2, Total: 10, Current: "seal.go"}
view := func() {
	files.FileOperationProgress(func() files.FileOperation { return op }, files.FileOperationOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 500, 240, 1)`

const filesTransferQueueCode = `items := []files.QueuedTransfer{{ID: "a", Name: "ledger.zip", Upload: true, Status: files.TransferActive, Done: 25, Total: 100}}
view := func() {
	files.TransferQueue(items, files.TransferQueueOptions{}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 500, 300, 1)`

const filesStorageUsageCode = `segments := []files.StorageSegment{{Label: "Documents", Bytes: 24 << 30}, {Label: "Photos", Bytes: 40 << 30}}
view := func() {
	files.StorageUsage(segments, files.StorageUsageOptions{Capacity: 128 << 30, Label: "Court disk"})
}
ui.Render(func() { core.Use(nil, view) }, 500, 240, 1)`

const filesRecentFilesCode = `now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
recent := []files.RecentFile{{Path: "/court/seal.go", Opened: now}}
chosen := ui.NewSignal("")
view := func() {
	files.RecentFiles(recent, chosen, files.RecentFilesOptions{Now: func() time.Time { return now }}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 500, 300, 1)`

const filesArchiveViewerCode = `entries := []files.ArchiveEntry{{Path: "court/seal.go", Size: 4000, Packed: 1000}}
selected := ui.NewSignal("")
view := func() {
	files.ArchiveViewer(selected, entries, files.ArchiveViewerOptions{}).Style(s.Height(240))
}
ui.Render(func() { core.Use(nil, view) }, 600, 300, 1)`

const filesPresenceAvatarsCode = `people := []files.Collaborator{{ID: "ada", Name: "Ada Lovelace"}}
view := func() {
	files.PresenceAvatars(people, files.PresenceAvatarsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 300, 100, 1)`

const filesReactionsCode = `items := []files.Reaction{{Emoji: "\U0001f44d", Count: 3, Mine: true}}
toggle := func(emoji string) {}
add := func(emoji string) {}
view := func() {
	files.Reactions(items, toggle, add, files.ReactionsOptions{Choices: []string{"\U0001f44d", "\U0001f389"}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 100, 1)`

const filesShareDialogCode = `open := ui.NewSignal(false)
members := ui.NewSignalFunc([]files.ShareMember{{ID: "ada", Name: "Ada", Permission: files.PermissionEdit, Owner: true}}, nil)
view := func() {
	input.Button("Share", func() { open.Set(true) }, input.ButtonOptions{})
	files.ShareDialog(open, members, files.ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger"})
}
ui.Render(func() { core.Use(nil, view) }, 600, 400, 1)`

const filesPermissionSelectCode = `value := ui.NewSignal(files.PermissionView)
view := func() {
	files.PermissionSelect(value, files.PermissionSelectOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 300, 100, 1)`

const filesLiveIndicatorCode = `view := func() {
	files.LiveIndicator(func() files.LiveStatus { return files.LiveOffline }, files.LiveIndicatorOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 500, 100, 1)`

const filesRemoteCursorCode = `carets := []files.RemoteCaret{{ID: "ada", Name: "Ada", Offset: 4, Anchor: 4}}
view := func() {
	ui.Box().Style(s.Size(300, 100)).Children(func() {
		files.RemoteCursor(carets, files.RemoteCursorOptions{
			Caret: func(offset int) ui.Rect { return ui.Rect{X: float32(offset) * 8, Y: 20, H: 20} },
		})
	})
}
ui.Render(func() { core.Use(nil, view) }, 320, 120, 1)`
