package files

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestFileGridFreshSliceKeepsRangeAndScroll(t *testing.T) {
	p := newGridProbe(fileGridEntries(6))
	tt := show(t, 600, 340, p.view)
	if err := tt.Click("crest-3.png"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := clickWith(tt, ui.Shift, "crest-5.png"); err != nil {
		t.Fatal(err)
	}
	if got := p.s.Keys(); len(got) != 3 {
		t.Fatalf("range selection %v", got)
	}
	p.entries.Set(fileGridEntries(100000))
	tt.Frame()
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, 10000)
	tt.Frame()
	p.entries.Set(fileGridEntries(100000))
	tt.Frame()
	if tt.HasText("sketches") {
		t.Fatal("unchanged entries reset the scroll position")
	}
}

func fileGridEntries(n int) []FileEntry {
	out := make([]FileEntry, n)
	for i := range out {
		name := fmt.Sprintf("crest-%d.png", i)
		out[i] = FileEntry{Path: "/art/" + name, Name: name}
	}
	out[0] = FileEntry{Path: "/art/sketches", Name: "sketches", Dir: true}
	return out
}

type gridProbe struct {
	entries  *ui.Signal[[]FileEntry]
	s        *ui.Set[string]
	disabled *ui.Signal[bool]
	thumbs   int
	opened   []string
}

func newGridProbe(entries []FileEntry) *gridProbe {
	return &gridProbe{entries: ui.NewSignalFunc(entries, nil), s: ui.NewSet[string](), disabled: ui.NewSignal(false)}
}

func (p *gridProbe) view() {
	FileGrid(p.entries, p.s, FileGridOptions{OnOpen: func(e FileEntry) { p.opened = append(p.opened, e.Name) },
		Thumbnail: func(e FileEntry) bool {
			if FileKindOf(e.Name) != FileImage {
				return false
			}
			p.thumbs++
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(core.Tokens().Info.Alpha(0.25)))
			return true
		}}).Style(s.Height(320)).Disabled(p.disabled.Get)
}

func TestFileGridMultiSelectAndOpen(t *testing.T) {
	p := newGridProbe(fileGridEntries(6))
	tt := show(t, 600, 340, p.view)
	if err := tt.Click("crest-1.png"); err != nil {
		t.Fatal(err)
	}
	if err := clickWith(tt, ui.Cmd, "crest-3.png"); err != nil {
		t.Fatal(err)
	}
	if got := p.s.Keys(); len(got) != 2 {
		t.Fatalf("selection %v", got)
	}
	r, _ := tt.Find("sketches")
	doubleClick(tt, ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if len(p.opened) != 1 || p.opened[0] != "sketches" {
		t.Fatalf("opened %v", p.opened)
	}
}

func TestFileGridThumbnailSlotAndVirtual(t *testing.T) {
	p := newGridProbe(fileGridEntries(100_000))
	tt := show(t, 600, 340, p.view)
	if p.thumbs == 0 || p.thumbs > 60 {
		t.Fatalf("built %d thumbnails of 100000", p.thumbs)
	}
	if _, ok := tt.Find("Folder"); !ok {
		t.Fatal("folder without thumbnail shows no icon")
	}
}

func TestFileGridKeysAndDisabled(t *testing.T) {
	p := newGridProbe(fileGridEntries(6))
	tt := show(t, 600, 340, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 1 {
		t.Fatalf("keyboard opened %v", p.opened)
	}
	p = newGridProbe(fileGridEntries(6))
	p.disabled.Set(true)
	tt = show(t, 600, 340, p.view)
	_ = tt.Click("crest-1.png")
	if len(p.s.Keys()) != 0 {
		t.Fatal("disabled grid selected")
	}
}

func TestFileGridSnapshot(t *testing.T) {
	snapshot(t, "file_grid", 560, 340, func() {
		entries := append(fileGridEntries(3), FileEntry{Path: "/art/deed.pdf", Name: "deed.pdf"}, FileEntry{Path: "/art/x.zip", Name: "archive.zip"})
		ui.Column().Style(s.Padding(12)).Children(func() {
			FileGrid(entries, ui.NewSet("/art/crest-1.png"), FileGridOptions{}).Style(s.Height(316))
		})
	})
}

func TestFileGridRejectsSmallWidth(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("width below hit size was accepted")
		}
	}()
	ui.NewTester(func() {
		core.Use(nil, func() { FileGrid(fileGridEntries(3), ui.NewSet[string](), FileGridOptions{ItemWidth: 1}) })
	}, 400, 300)
}

func TestFileGridDisablingBeforeDeliveredKey(t *testing.T) {
	p := newGridProbe(fileGridEntries(6))
	tt := show(t, 600, 340, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	before := p.s.Keys()
	p.disabled.Set(true)
	tt.Key(0, ui.KeyDown)
	after := p.s.Keys()
	if len(after) != len(before) || after[0] != before[0] {
		t.Fatalf("disabled selection %v, want %v", after, before)
	}
}

func TestFileGridShrinkThenShiftSelect(t *testing.T) {
	p := newGridProbe(fileGridEntries(6))
	tt := show(t, 600, 340, p.view)
	if err := tt.Click("crest-5.png"); err != nil {
		t.Fatal(err)
	}
	p.entries.Set(p.entries.Peek()[:1])
	tt.Frame()
	if err := clickWith(tt, ui.Shift, "sketches"); err != nil {
		t.Fatal(err)
	}
	if got := p.s.Keys(); len(got) != 1 || got[0] != "/art/sketches" {
		t.Fatalf("selection %v", got)
	}
}
