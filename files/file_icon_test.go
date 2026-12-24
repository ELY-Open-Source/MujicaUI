package files

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestFileKindOf(t *testing.T) {
	for name, want := range map[string]FileKind{"a.PNG": FileImage, "main.go": FileCode, "notes.md": FileText, "x.tar.gz": FileArchive,
		"song.flac": FileAudio, "film.mov": FileVideo, "deed.pdf": FileDocument, "README": FileOther, "blob.xyz": FileOther} {
		if got := FileKindOf(name); got != want {
			t.Errorf("%s: kind %d, want %d", name, got, want)
		}
	}
}

func TestFileIconLabels(t *testing.T) {
	tt := ui.NewTester(used(func() {
		ui.Row().Children(func() {
			FileIcon("main.go", FileIconOptions{})
			FileIcon("src", FileIconOptions{Folder: true})
			FileIcon("lib", FileIconOptions{Folder: true, Open: func() bool { return true }, Size: 32})
		})
	}), 300, 100)
	for _, s := range []string{"GO file", "Folder", "Open folder"} {
		if _, ok := tt.Find(s); !ok {
			t.Fatalf("no icon named %q", s)
		}
	}
	if r, _ := tt.Find("Open folder"); r.W != 32 {
		t.Fatalf("size %v", r.W)
	}
}

func TestFileIconColorsReadable(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		for kind := FileOther; kind <= FileVideo; kind++ {
			if r := theme.Contrast(fileKindColor(k, kind), k.Surface); r < 3 {
				t.Errorf("dark=%v kind %d contrast %.2f", k.Dark, kind, r)
			}
		}
	}
}

func TestFileIconBadOptionsPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Open without Folder did not panic")
		}
	}()
	ui.NewTester(used(func() {
		FileIcon("a", FileIconOptions{Open: func() bool { return true }})
	}), 100, 100)
}

func TestFileIconSnapshot(t *testing.T) {
	snapshot(t, "file_icon", 500, 70, func() {
		ui.Row().Style(s.Padding(16), s.Gap(14)).Children(func() {
			FileIcon("src", FileIconOptions{Folder: true, Size: 32})
			FileIcon("src", FileIconOptions{Folder: true, Open: func() bool { return true }, Size: 32})
			for _, n := range []string{"seal.go", "notes.md", "crest.png", "deed.pdf", "ledger.zip", "hymn.mp3", "rite.mov", "blob"} {
				FileIcon(n, FileIconOptions{Size: 32})
			}
		})
	})
}
