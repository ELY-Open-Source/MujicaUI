package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFileMessageOpenDownloadAndSize(t *testing.T) {
	opened, downloaded, off := 0, 0, ui.NewSignal(false)
	tt := open(t, 400, 200, func() {
		ui.Column().Disabled(off).Children(func() {
			FileMessage(FileMessageOptions{Name: "treaty.pdf", Size: 2_621_440, OnOpen: func() { opened++ }, OnDownload: func() { downloaded++ }})
		})
	})
	if !tt.HasText("2.5 MB") || !tt.HasText("treaty.pdf") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("Open treaty.pdf, 2.5 MB")
	_ = tt.Click("Download treaty.pdf")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if opened != 2 || downloaded != 1 {
		t.Fatalf("opened %d downloaded %d", opened, downloaded)
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Open treaty.pdf, 2.5 MB")
	_ = tt.Click("Download treaty.pdf")
	if opened != 2 || downloaded != 1 {
		t.Fatalf("disabled file acted: opened %d downloaded %d", opened, downloaded)
	}
}

func TestFileMessageIconsAndSizes(t *testing.T) {
	for name, want := range map[string]string{"a.png": "image", "b.zip": "file-archive", "c.go": "file-code", "d.md": "file-text", "e.bin": "file", "f.c": "file-code", "g.s": "file"} {
		if got := fileMessageIcon(name, ""); got != want {
			t.Errorf("%s: icon %s, want %s", name, got, want)
		}
	}
	if fileMessageIcon("x", "image/heic") != "image" {
		t.Error("MIME type ignored")
	}
	tt := open(t, 200, 200, func() {
		for _, n := range []int64{0, 1023, 1024, 5 << 30} {
			ui.Text(fileMessageSize(n))
		}
	})
	for _, s := range []string{"0 B", "1023 B", "1.0 KB", "5.0 GB"} {
		if !tt.HasText(s) {
			t.Errorf("missing size %q in %q", s, tt.Texts())
		}
	}
}

func TestFileMessageNeedsName(t *testing.T) {
	mustPanic(t, "mujica: FileMessage needs a Name", func() {
		render(func() { FileMessage(FileMessageOptions{}) })
	})
}

func TestFileMessageSnapshot(t *testing.T) {
	snapshot(t, "file_message", 400, 160, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			FileMessage(FileMessageOptions{Name: "seating-plan.xlsx", Size: 48_213})
			FileMessage(FileMessageOptions{Name: "portrait.png", Size: 3_400_000})
		})
	})
}
