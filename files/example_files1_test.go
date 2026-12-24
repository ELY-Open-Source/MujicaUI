//go:build mujica_old

package files_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/files"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleFileIcon() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.FileIcon(c, "seal.go", files.FileIconOptions{Size: 32})
	}
	ui.Render(view, 100, 80, 1)
}

func ExampleFilePreview() {
	file := files.PreviewFile{Name: "seal.go", Text: "package court\nfunc Seal() {}"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.FilePreview(c, file, files.FilePreviewOptions{}).Element.Height(240)
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleRenameInline() {
	name, editing := "seal.txt", true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.RenameInline(c, &name, &editing, files.RenameInlineOptions{})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleTransferQueue() {
	items := []files.QueuedTransfer{{ID: "a", Name: "ledger.zip", Upload: true, Status: files.TransferActive, Done: 25, Total: 100}}
	var state files.TransferQueueState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.TransferQueue(c, items, &state, files.TransferQueueOptions{}).Element.Height(240)
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleRecentFiles() {
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	recent := []files.RecentFile{{Path: "/court/seal.go", Opened: now}}
	var state files.RecentFilesState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.RecentFiles(c, recent, &state, files.RecentFilesOptions{Now: now}).Element.Height(240)
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleReactions() {
	items := []files.Reaction{{Emoji: "\U0001f44d", Count: 3, Mine: true}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.Reactions(c, items, files.ReactionsOptions{Choices: []string{"\U0001f44d", "\U0001f389"}})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleShareDialog() {
	open := false
	members := []files.ShareMember{{ID: "ada", Name: "Ada", Permission: files.PermissionEdit, Owner: true}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if input.Button(c, "Share", input.ButtonOptions{}).Clicked() {
			open = true
		}
		files.ShareDialog(c, &open, &members, files.ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger"})
	}
	ui.Render(view, 600, 400, 1)
}

func ExamplePermissionSelect() {
	value := files.PermissionView
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.PermissionSelect(c, &value, files.PermissionSelectOptions{})
	}
	ui.Render(view, 300, 100, 1)
}

func ExampleLiveIndicator() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		files.LiveIndicator(c, files.LiveOffline, files.LiveIndicatorOptions{})
	}
	ui.Render(view, 500, 100, 1)
}
