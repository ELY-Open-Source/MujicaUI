package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
)

func archiveSample() []ArchiveEntry {
	return []ArchiveEntry{
		{Path: "court/seal.go", Size: 4000, Packed: 1000},
		{Path: "court/decrees/42.pdf", Size: 6000, Packed: 5000},
		{Path: "README.md", Size: 1000, Packed: 400},
		{Path: "empty/", Dir: true},
	}
}

type archiveProbe struct {
	entries []ArchiveEntry
	opts    ArchiveViewerOptions
	opened  []string
}

func (p *archiveProbe) view() {
	opts := p.opts
	opts.OnOpen = func(e ArchiveEntry) { p.opened = append(p.opened, e.Path) }
	ArchiveViewer(ui.NewSignal(""), p.entries, opts).Style(s.Height(340))
}

func archiveOpen(entries []ArchiveEntry) {
	ui.NewTester(func() {
		core.Use(nil, func() { ArchiveViewer(ui.NewSignal(""), entries, ArchiveViewerOptions{}) })
	}, 600, 250)
}

func TestArchiveViewerIndex(t *testing.T) {
	ix := archiveBuild(archiveSample())
	if ix.files != 3 || ix.size != 11000 || ix.pack != 6400 {
		t.Fatalf("totals %d %d %d", ix.files, ix.size, ix.pack)
	}
	if got := ix.sums["court"]; got != [2]int64{10000, 6000} {
		t.Fatalf("court sums %v", got)
	}
	if len(ix.roots) != 3 || len(ix.kids["court"]) != 2 || ix.kids["empty"] == nil {
		t.Fatalf("roots %v kids %v", ix.roots, ix.kids)
	}
	if archiveRatio(4000, 1000) != "75%" || archiveRatio(0, 0) != "—" {
		t.Fatal("ratio")
	}
}

func TestArchiveViewerExpandAndOpen(t *testing.T) {
	p := &archiveProbe{entries: archiveSample()}
	tt := show(t, 620, 360, p.view)
	if !tt.HasText("3 files, 11 KB unpacked, 6 KB packed (42% smaller)") {
		t.Fatalf("summary: %q", tt.Texts())
	}
	if !tt.HasText("40%") || tt.HasText("seal.go") {
		t.Fatalf("court row: %q", tt.Texts())
	}
	cr, _ := tt.Find("10 KB")
	tt.ClickAt(ui.Point{X: cr.X, Y: cr.Y + cr.H/2})
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("seal.go") || !tt.HasText("75%") {
		t.Fatalf("expand: %q", tt.Texts())
	}
	r, _ := tt.Find("seal.go")
	doubleClick(tt, ui.Point{X: r.X, Y: r.Y + r.H/2})
	if len(p.opened) != 1 || p.opened[0] != "court/seal.go" {
		t.Fatalf("opened %v", p.opened)
	}
}

func TestArchiveViewerStatusAndInvalid(t *testing.T) {
	tt := show(t, 620, 360, (&archiveProbe{opts: ArchiveViewerOptions{
		Status: func() data.DataStatus { return data.DataFailed }, Error: func() string { return "bad archive" }}}).view)
	if !tt.HasText("bad archive") {
		t.Fatalf("texts %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate entry did not panic")
		}
	}()
	archiveBuild([]ArchiveEntry{{Path: "a"}, {Path: "a"}})
}

func TestArchiveViewerSnapshot(t *testing.T) {
	snapshot(t, "archive_viewer", 600, 320, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ArchiveViewer(ui.NewSignal(""), archiveSample(), ArchiveViewerOptions{Open: ui.NewSet("court")}).Style(s.Height(296))
		})
	})
}

func TestArchiveViewerRejectsFileParent(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("file used as a folder was accepted")
		}
	}()
	archiveBuild([]ArchiveEntry{{Path: "court"}, {Path: "court/a.txt"}})
}
func TestArchiveViewerAncestorDisabled(t *testing.T) {
	disabled, opened := ui.NewSignal(false), 0
	tt := show(t, 500, 250, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			ArchiveViewer(ui.NewSignal(""), []ArchiveEntry{{Path: "a.txt", Size: 10}},
				ArchiveViewerOptions{OnOpen: func(ArchiveEntry) { opened++ }}).Style(s.Height(200))
		})
	})
	if err := tt.Click("a.txt"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Key(0, ui.KeyEnter)
	if opened != 0 {
		t.Fatal("disabled archive opened")
	}
}

func TestArchiveViewerLargeAndRevision(t *testing.T) {
	entries := make([]ArchiveEntry, 100000)
	for i := range entries {
		entries[i] = ArchiveEntry{Path: fmt.Sprintf("f-%d.txt", i), Size: 10, Packed: 5}
	}
	list := ui.NewSignalFunc(entries, nil)
	tt := show(t, 600, 250, func() { ArchiveViewer(ui.NewSignal(""), list, ArchiveViewerOptions{}).Style(s.Height(220)) })
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "f-") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d archive entries", n)
	}
	next := slices.Clone(entries)
	next[0].Size = 2000000
	list.Set(next)
	tt.Frame()
	want := "100000 files, 2.9 MB unpacked"
	if !slices.ContainsFunc(tt.Texts(), func(text string) bool { return strings.HasPrefix(text, want) }) {
		t.Fatalf("revised summary %q", tt.Texts()[:3])
	}
}

func TestArchiveViewerTotalOverflow(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("overflowing archive total was accepted")
		}
	}()
	archiveBuild([]ArchiveEntry{{Path: "a", Size: 1 << 62}, {Path: "b", Size: 1 << 62}})
}

func TestArchiveViewerDisablingBeforeDeliveredKey(t *testing.T) {
	selected, disabled := ui.NewSignal(""), ui.NewSignal(false)
	entries := []ArchiveEntry{{Path: "a.txt", Size: 1}, {Path: "b.txt", Size: 1}}
	changed := 0
	tt := show(t, 600, 250, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			ArchiveViewer(selected, entries, ArchiveViewerOptions{}).Style(s.Height(200)).OnChange(func() { changed++ })
		})
	})
	if err := tt.Click("a.txt"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "a.txt" || changed != 1 {
		t.Fatalf("disabled selection %s, changed %d", selected.Peek(), changed)
	}
}
