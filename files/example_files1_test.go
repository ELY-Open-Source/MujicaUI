package files_test

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/files"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleFileIcon() {
	view := func() {
		core.Use(nil, func() {
			files.FileIcon("seal.go", files.FileIconOptions{Size: 32})
		})
	}
	ui.Render(view, 100, 80, 1)
}

func ExampleFilePreview() {
	file := files.PreviewFile{Name: "seal.go", Text: "package court\nfunc Seal() {}"}
	view := func() {
		core.Use(nil, func() {
			files.FilePreview(func() files.PreviewFile { return file }, files.FilePreviewOptions{}).Style(s.Height(240))
		})
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleRenameInline() {
	name, editing := ui.NewSignal("seal.txt"), ui.NewSignal(true)
	view := func() {
		core.Use(nil, func() {
			files.RenameInline(name, editing, files.RenameInlineOptions{})
		})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleTransferQueue() {
	items := []files.QueuedTransfer{{ID: "a", Name: "ledger.zip", Upload: true, Status: files.TransferActive, Done: 25, Total: 100}}
	view := func() {
		core.Use(nil, func() {
			files.TransferQueue(items, files.TransferQueueOptions{}).Style(s.Height(240))
		})
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleRecentFiles() {
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	recent := []files.RecentFile{{Path: "/court/seal.go", Opened: now}}
	chosen := ui.NewSignal("")
	view := func() {
		core.Use(nil, func() {
			files.RecentFiles(recent, chosen, files.RecentFilesOptions{Now: func() time.Time { return now }}).Style(s.Height(240))
		})
	}
	ui.Render(view, 500, 300, 1)
}

func ExampleReactions() {
	items := []files.Reaction{{Emoji: "\U0001f44d", Count: 3, Mine: true}}
	toggle := func(emoji string) {}
	add := func(emoji string) {}
	view := func() {
		core.Use(nil, func() {
			files.Reactions(items, toggle, add, files.ReactionsOptions{Choices: []string{"\U0001f44d", "\U0001f389"}})
		})
	}
	ui.Render(view, 400, 100, 1)
}

func ExampleShareDialog() {
	open := ui.NewSignal(false)
	members := ui.NewSignalFunc([]files.ShareMember{{ID: "ada", Name: "Ada", Permission: files.PermissionEdit, Owner: true}}, nil)
	view := func() {
		core.Use(nil, func() {
			input.Button("Share", func() { open.Set(true) }, input.ButtonOptions{})
			files.ShareDialog(open, members, files.ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger"})
		})
	}
	ui.Render(view, 600, 400, 1)
}

func ExamplePermissionSelect() {
	value := ui.NewSignal(files.PermissionView)
	view := func() {
		core.Use(nil, func() {
			files.PermissionSelect(value, files.PermissionSelectOptions{})
		})
	}
	ui.Render(view, 300, 100, 1)
}

func ExampleLiveIndicator() {
	view := func() {
		core.Use(nil, func() {
			files.LiveIndicator(func() files.LiveStatus { return files.LiveOffline }, files.LiveIndicatorOptions{})
		})
	}
	ui.Render(view, 500, 100, 1)
}
