package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var recentNow = time.Date(2026, 10, 5, 15, 0, 0, 0, time.UTC)

func recentSample() []RecentFile {
	return []RecentFile{
		{"/court/old/charter.pdf", recentNow.AddDate(0, -2, 0)},
		{"/court/seal.go", recentNow.Add(-2 * time.Hour)},
		{"/court/notes.md", recentNow.Add(-26 * time.Hour)},
		{"/court/crest.png", recentNow.AddDate(0, 0, -4)},
		{"/court/ledger.csv", recentNow.Add(-10 * time.Minute)},
	}
}

type recentProbe struct {
	files    *ui.Signal[[]RecentFile]
	chosen   *ui.Signal[string]
	disabled *ui.Signal[bool]
	opened   []string
}

func newRecentProbe(files []RecentFile) *recentProbe {
	return &recentProbe{files: ui.NewSignalFunc(files, nil), chosen: ui.NewSignal(""), disabled: ui.NewSignal(false)}
}

func recentClock() time.Time { return recentNow }

func (p *recentProbe) view() {
	RecentFiles(p.files, p.chosen, RecentFilesOptions{Now: recentClock,
		OnOpen: func(f RecentFile) { p.opened = append(p.opened, f.Path) },
		OnRemove: func(path string) {
			p.files.Set(slices.DeleteFunc(slices.Clone(p.files.Peek()), func(f RecentFile) bool { return f.Path == path }))
		},
		OnClear: func() { p.files.Set(nil) },
	}).Style(s.Height(420)).Disabled(p.disabled.Get)
}

func TestRecentFilesGroups(t *testing.T) {
	got := recentGroup(recentSample(), recentNow)
	want := []recentRow{{0, -1}, {0, 4}, {0, 1}, {1, -1}, {1, 2}, {2, -1}, {2, 3}, {3, -1}, {3, 0}}
	if !slices.Equal(got, want) {
		t.Fatalf("rows %v, want %v", got, want)
	}
}

func TestRecentFilesOpenRemoveClear(t *testing.T) {
	p := newRecentProbe(recentSample())
	tt := show(t, 480, 440, p.view)
	for _, s := range []string{"Today", "Yesterday", "This week", "Earlier", "14:50", "Oct 1"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	r, _ := tt.Find("seal.go")
	doubleClick(tt, ui.Point{X: r.X, Y: r.Y + r.H/2})
	if len(p.opened) != 1 || p.opened[0] != "/court/seal.go" {
		t.Fatalf("opened %v", p.opened)
	}
	if err := tt.Click("Remove notes.md from recent"); err != nil {
		t.Fatal(err)
	}
	if len(p.files.Peek()) != 4 || tt.HasText("Yesterday") {
		t.Fatalf("remove left %d files", len(p.files.Peek()))
	}
	_ = tt.Click("Clear")
	if len(p.files.Peek()) != 0 || !tt.HasText("No recent files") {
		t.Fatal("clear did not empty the list")
	}
}

func TestRecentFilesKeyboardAndDisabled(t *testing.T) {
	p := newRecentProbe(recentSample())
	tt := show(t, 480, 440, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 1 || p.opened[0] != "/court/ledger.csv" {
		t.Fatalf("keyboard opened %v", p.opened)
	}
	p = newRecentProbe(recentSample())
	p.disabled.Set(true)
	tt = show(t, 480, 440, p.view)
	_ = tt.Click("Clear")
	if len(p.files.Peek()) != 5 {
		t.Fatal("disabled list cleared")
	}
}

func TestRecentFilesSnapshot(t *testing.T) {
	snapshot(t, "recent_files", 460, 440, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			RecentFiles(recentSample(), ui.NewSignal(""), RecentFilesOptions{Now: recentClock}).Style(s.Height(416))
		})
	})
}

func TestRecentFilesLargeAndRevision(t *testing.T) {
	files := make([]RecentFile, 100000)
	for i := range files {
		files[i] = RecentFile{Path: fmt.Sprintf("/f-%d.txt", i), Opened: recentNow}
	}
	p := newRecentProbe(files)
	tt := show(t, 500, 250, func() {
		RecentFiles(p.files, p.chosen, RecentFilesOptions{Now: recentClock}).Style(s.Height(220))
	})
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "f-") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d recent files", n)
	}
	next := slices.Clone(files)
	next[0].Opened = recentNow.AddDate(0, -1, 0)
	p.files.Set(next)
	tt.Frame()
	got := recentItems(next, recentNow)
	if last := got[len(got)-1]; last.group != 3 || last.file.Path != "/f-0.txt" {
		t.Fatalf("revised last row %+v", last)
	}
	if tt.HasText("f-0.txt") {
		t.Fatal("revised file still first")
	}
}

func TestRecentFilesDisablingBeforeDeliveredKey(t *testing.T) {
	p := newRecentProbe(recentSample())
	tt := show(t, 480, 440, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	before := p.chosen.Peek()
	p.disabled.Set(true)
	tt.Key(0, ui.KeyDown)
	if before == "" || p.chosen.Peek() != before {
		t.Fatalf("disabled row %q, want %q", p.chosen.Peek(), before)
	}
}

func TestRecentFilesRemovedSelectionDoesNotOpenAnother(t *testing.T) {
	p := newRecentProbe([]RecentFile{{Path: "a.txt", Opened: recentNow}, {Path: "b.txt", Opened: recentNow}})
	tt := show(t, 480, 440, p.view)
	if err := tt.Click("b.txt"); err != nil {
		t.Fatal(err)
	}
	p.files.Set(p.files.Peek()[:1])
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 0 {
		t.Fatalf("opened %v after removing selection", p.opened)
	}
}
