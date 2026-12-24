package input

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fileDropZoneFiles writes files of the given sizes into a temp dir.
func fileDropZoneFiles(t *testing.T, sizes map[string]int) string {
	t.Helper()
	dir := t.TempDir()
	for name, n := range sizes {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fileDropZoneSignal(files ...DroppedFile) *ui.Signal[[]DroppedFile] {
	return ui.NewSignalFunc(files, nil)
}

func fileDropZoneTester(t *testing.T, files *ui.Signal[[]DroppedFile], opts FileDropZoneOptions, off bool, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 560, 600, func() {
		FileDropZone(files, opts).Disabled(off).OnChange(func() { *changes++ })
	})
}

// fileDropZoneBrowse answers the Browse dialog with paths.
func fileDropZoneBrowse(t *testing.T, paths ...string) *mygo.OpenDialogOptions {
	saved := filePickerOpen
	t.Cleanup(func() { filePickerOpen = saved })
	got := &mygo.OpenDialogOptions{}
	filePickerOpen = func(o mygo.OpenDialogOptions) ([]string, error) {
		*got = o
		return paths, nil
	}
	return got
}

// fileDropZoneMissing is what this system says of a path that is not there.
func fileDropZoneMissing(t *testing.T, path string) string {
	t.Helper()
	_, err := os.Stat(path)
	var pe *fs.PathError
	if !errors.As(err, &pe) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat of a missing file: %v", err)
	}
	return pe.Err.Error()
}

func TestFileDropZoneChecksTypeSizeAndCount(t *testing.T) {
	dir := fileDropZoneFiles(t, map[string]int{"a.pdf": 10, "b.PDF": 3000, "c.pdf": 20, "d.txt": 5, "e.pdf": 30})
	p := func(n string) string { return filepath.Join(dir, n) }
	got := fileDropZoneBrowse(t, p("a.pdf"), p("b.PDF"), p("c.pdf"), p("d.txt"), p("e.pdf"), p("missing.pdf"), dir+"/sub.pdf")
	if err := os.Mkdir(p("sub.pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	files, n := fileDropZoneSignal(), 0
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{Extensions: []string{"pdf"}, MaxFiles: 2, MaxSize: 1024}, false, &n)
	must(t, tt.Click("Browse…"))
	filePickerWait(t, tt, func() bool { return len(files.Peek()) == 2 && tt.HasText("More than 2 files") })
	if now := files.Peek(); now[0] != (DroppedFile{p("a.pdf"), 10}) || now[1] != (DroppedFile{p("c.pdf"), 20}) || n != 1 {
		t.Fatalf("files %+v changes %d", now, n)
	}
	for _, want := range []string{"Only pdf files", "Larger than 1.0 KB", "Folders are not accepted", "Cannot read: " + fileDropZoneMissing(t, p("missing.pdf"))} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if !got.Multiple || got.Filters[0].Extensions[0] != "pdf" {
		t.Fatalf("dialog options %+v", got)
	}
}

func TestFileDropZoneRemoveAndDedupe(t *testing.T) {
	dir := fileDropZoneFiles(t, map[string]int{"score.mid": 2048})
	path := filepath.Join(dir, "score.mid")
	fileDropZoneBrowse(t, path)
	files, n := fileDropZoneSignal(DroppedFile{path, 2048}), 0
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{}, false, &n)
	must(t, tt.Click("Browse…"))
	filePickerWait(t, tt, func() bool { return !tt.HasText("Loading") })
	if len(files.Peek()) != 1 || n != 0 || !tt.HasText("2.0 KB") || tt.HasText("Checking…") {
		t.Fatalf("duplicate added: %+v, texts %q", files.Peek(), tt.Texts())
	}
	must(t, tt.Click("Remove score.mid"))
	if len(files.Peek()) != 0 || n != 1 {
		t.Fatalf("remove: %+v changes %d", files.Peek(), n)
	}
}

func TestFileDropZoneDrop(t *testing.T) {
	dir := fileDropZoneFiles(t, map[string]int{"a.mid": 1, "b.mid": 2, "c.mid": 3})
	p := func(n string) string { return filepath.Join(dir, n) }
	files, n, at := fileDropZoneSignal(), 0, ui.Point{X: 30, Y: 30}
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{}, false, &n)
	rest := picture(t, tt)
	if !tt.DragFiles(at) {
		t.Fatal("the zone does not take files")
	}
	if bytes.Equal(rest, picture(t, tt)) {
		t.Fatal("files over the zone do not show")
	}
	tt.DragFilesOut()
	if !bytes.Equal(rest, picture(t, tt)) {
		t.Fatal("the look stays after the files left")
	}
	// The second drop comes while the first is checked.
	tt.DropFiles(at, p("a.mid"), p("b.mid"))
	tt.DropFiles(at, p("b.mid"), p("c.mid"))
	filePickerWait(t, tt, func() bool { return len(files.Peek()) == 3 })
	want := []DroppedFile{{p("a.mid"), 1}, {p("b.mid"), 2}, {p("c.mid"), 3}}
	if !slices.Equal(files.Peek(), want) || n != 2 {
		t.Fatalf("files %+v, %d changes", files.Peek(), n)
	}
}

// The same file can fail twice; dismissing one row leaves the other, with its focus.
func TestFileDropZoneDismissesOneReject(t *testing.T) {
	files, n, at := fileDropZoneSignal(), 0, ui.Point{X: 30, Y: 30}
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{Extensions: []string{"pdf"}}, false, &n)
	tt.DropFiles(at, "/x/first.txt")
	tt.DropFiles(at, "/x/second.txt")
	tt.DropFiles(at, "/x/second.txt")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove second.txt") {
		t.Fatal("Tab does not reach the second row")
	}
	must(t, tt.Click("Remove first.txt"))
	if tt.HasText("first.txt") || !tt.HasText("second.txt") {
		t.Fatalf("texts %q", tt.Texts())
	}
	must(t, tt.Click("Remove second.txt"))
	if !tt.HasText("second.txt") {
		t.Fatal("one dismissal took both rows")
	}
	must(t, tt.Click("Remove second.txt"))
	if tt.HasText("second.txt") || n != 0 {
		t.Fatalf("texts %q, %d changes", tt.Texts(), n)
	}
}

func TestFileDropZoneDisabled(t *testing.T) {
	called := false
	saved := filePickerOpen
	t.Cleanup(func() { filePickerOpen = saved })
	filePickerOpen = func(mygo.OpenDialogOptions) ([]string, error) { called = true; return nil, nil }
	files, n := fileDropZoneSignal(DroppedFile{"/x/kept.pdf", 1}), 0
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{}, true, &n)
	_ = tt.Click("Browse…")
	_ = tt.Click("Remove kept.pdf")
	if tt.DropFiles(ui.Point{X: 30, Y: 30}, "/x/new.pdf") {
		t.Fatal("disabled zone took a drop")
	}
	for range 5 {
		tt.Frame()
		time.Sleep(time.Millisecond) // a dialog would open on a goroutine
	}
	if called || len(files.Peek()) != 1 || n != 0 {
		t.Fatal("disabled zone acted")
	}
	if fileDropZoneSize(1536) != "1.5 KB" || fileDropZoneSize(3<<20) != "3.0 MB" || fileDropZoneSize(12) != "12 B" {
		t.Fatal("size format")
	}
}

func TestFileDropZoneFollowsFilesAndChecks(t *testing.T) {
	files, n := fileDropZoneSignal(), 0
	tt := fileDropZoneTester(t, files, FileDropZoneOptions{}, false, &n)
	files.Set([]DroppedFile{{"/x/mask.svg", 1536}})
	tt.Frame()
	if !tt.HasText("mask.svg") || !tt.HasText("1.5 KB") || n != 0 {
		t.Fatalf("texts %q, %d changes", tt.Texts(), n)
	}
	panicsLater(t, tt, "mujica: FileDropZone duplicate key /a (keys must be unique)", func() { files.Set([]DroppedFile{{"/a", 1}, {"/a", 2}}) })
	panics(t, "mujica: FileDropZone requires non-nil value signal", func() { FileDropZone(nil, FileDropZoneOptions{}) })
	panics(t, "mujica: FileDropZone limits must not be negative", func() { FileDropZone(files, FileDropZoneOptions{MaxFiles: -1}) })
	panics(t, `mujica: FileDropZone extension ".pdf": give it without the dot`, func() { FileDropZone(files, FileDropZoneOptions{Extensions: []string{".pdf"}}) })
}

func TestFileDropZoneSnapshot(t *testing.T) {
	files := fileDropZoneSignal(DroppedFile{"/scores/Imprisoned XII.pdf", 482133}, DroppedFile{"/scores/cover.png", 1 << 20})
	snapshot(t, "file_drop_zone", 520, 330, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			FileDropZone(files, FileDropZoneOptions{Extensions: []string{"pdf", "png"}, MaxFiles: 3, MaxSize: 2 << 20})
		})
	})
}
