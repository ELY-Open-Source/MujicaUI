package files

import (
	"fmt"
	"path"
	"runtime"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fileFS maps folders to entry names, with trailing directory slashes.
var fileFS = map[string][]string{
	"/court":             {"chronicles/", "decrees/", "seal.go", "notes.md"},
	"/court/chronicles":  {"first.md", "second.md"},
	"/court/decrees":     {"old/", "42.pdf"},
	"/court/decrees/old": {"7.pdf"},
}

func fileFSOptions() FileExplorerOptions {
	return FileExplorerOptions{
		Roots: []string{"/court"},
		Folders: func(dir string) []string {
			var out []string
			for _, n := range fileFS[dir] {
				if strings.HasSuffix(n, "/") {
					out = append(out, path.Join(dir, strings.TrimSuffix(n, "/")))
				}
			}
			return out
		},
		Entries: func(dir string) []FileEntry {
			var out []FileEntry
			for _, n := range fileFS[dir] {
				name := strings.TrimSuffix(n, "/")
				out = append(out, FileEntry{Path: path.Join(dir, name), Name: name, Dir: name != n, Size: 2048})
			}
			return out
		},
	}
}

type explorerProbe struct {
	current  *ui.Signal[string]
	s        *ui.Set[string]
	disabled *ui.Signal[bool]
	opts     FileExplorerOptions
	nav      int
	at       string
	opened   []string
}

func newExplorerProbe(opts FileExplorerOptions) *explorerProbe {
	return &explorerProbe{current: ui.NewSignal(""), s: ui.NewSet[string](), disabled: ui.NewSignal(false), opts: opts, at: "/court"}
}

func (p *explorerProbe) view() {
	opts := p.opts
	opts.OnOpen = func(e FileEntry) { p.opened = append(p.opened, e.Path) }
	FileExplorer(p.current, p.s, opts).Style(s.Height(380)).Disabled(p.disabled.Get).OnChange(func() {
		if now := p.current.Peek(); now != p.at {
			p.nav, p.at = p.nav+1, now
		}
	})
}

func TestFileExplorerOpenFolderAndHistory(t *testing.T) {
	p := newExplorerProbe(fileFSOptions())
	tt := show(t, 720, 400, p.view)
	if p.current.Peek() != "/court" || !tt.HasText("seal.go") {
		t.Fatalf("start %q", p.current.Peek())
	}
	rows := 0
	for _, s := range tt.Texts() {
		if s == "decrees" {
			rows++
		}
	}
	if rows != 2 {
		t.Fatalf("decrees shows %d times, want tree and list", rows)
	}
	// The list's decrees row is the one above seal.go.
	seal, _ := tt.Find("seal.go")
	doubleClick(tt, ui.Point{X: seal.X, Y: seal.Y + seal.H/2 - 36})
	if p.current.Peek() != "/court/decrees" || !tt.HasText("42.pdf") || p.nav != 1 {
		t.Fatalf("open folder: current %q nav %d", p.current.Peek(), p.nav)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if p.current.Peek() != "/court" {
		t.Fatalf("back to %q", p.current.Peek())
	}
	_ = tt.Click("Forward")
	if p.current.Peek() != "/court/decrees" {
		t.Fatalf("forward to %q", p.current.Peek())
	}
	_ = tt.Click("Enclosing folder")
	if p.current.Peek() != "/court" {
		t.Fatalf("up to %q", p.current.Peek())
	}
}

func TestFileExplorerTreeAndOpenFile(t *testing.T) {
	p := newExplorerProbe(fileFSOptions())
	tt := show(t, 720, 400, p.view)
	p.current.Set("/court/decrees/old")
	tt.Frame()
	if !tt.HasText("old") || !tt.HasText("7.pdf") {
		t.Fatalf("tree did not open the ancestors: %q", tt.Texts())
	}
	// The tree's choice is the current folder itself.
	if got := p.current.Peek(); got != "/court/decrees/old" {
		t.Fatalf("tree chose %q", got)
	}
	r, _ := tt.Find("7.pdf")
	doubleClick(tt, ui.Point{X: r.X, Y: r.Y + r.H/2})
	if len(p.opened) != 1 || p.opened[0] != "/court/decrees/old/7.pdf" {
		t.Fatalf("opened %v", p.opened)
	}
	if got := p.s.Keys(); len(got) != 1 {
		t.Fatalf("selection %v", got)
	}
}

func TestFileExplorerShortcutsAndDisabled(t *testing.T) {
	p := newExplorerProbe(fileFSOptions())
	tt := show(t, 720, 400, p.view)
	p.current.Set("/court/chronicles")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	back, up := ui.Modifiers(ui.Alt), ui.Modifiers(ui.Alt)
	bk, uk := ui.KeyLeft, ui.KeyUp
	if runtime.GOOS == "darwin" {
		back, up, bk = ui.Super, ui.Super, ui.KeyBracketLeft
	}
	tt.Key(back, bk)
	if p.current.Peek() != "/court" {
		t.Fatalf("back shortcut gave %q", p.current.Peek())
	}
	p.current.Set("/court/decrees/old")
	tt.Frame()
	tt.Key(up, uk)
	if p.current.Peek() != "/court/decrees" {
		t.Fatalf("up shortcut gave %q", p.current.Peek())
	}
	p.disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Back")
	if p.current.Peek() != "/court/decrees" {
		t.Fatal("disabled explorer moved")
	}
}

func TestFileExplorerSnapshot(t *testing.T) {
	snapshot(t, "file_explorer", 640, 300, func() {
		current := ui.NewSignal("/court/decrees")
		ui.Column().Style(s.Padding(12)).Children(func() {
			FileExplorer(current, ui.NewSet[string](), fileFSOptions()).Style(s.Height(276))
		})
	})
}

func TestFileExplorerDisablingBeforeDeliveredKey(t *testing.T) {
	p := newExplorerProbe(fileFSOptions())
	tt := show(t, 720, 400, p.view)
	if err := tt.Click("seal.go"); err != nil {
		t.Fatal(err)
	}
	before := p.s.Keys()
	p.disabled.Set(true)
	tt.Key(0, ui.KeyDown)
	after := p.s.Keys()
	if len(after) != len(before) || after[0] != before[0] {
		t.Fatalf("disabled selection %v, want %v", after, before)
	}
}

func TestFileExplorerPrunesRemovedSelection(t *testing.T) {
	entries := ui.NewSignalFunc([]FileEntry{{Path: "/court/a.txt", Name: "a.txt"}, {Path: "/court/b.txt", Name: "b.txt"}}, nil)
	opts := FileExplorerOptions{Roots: []string{"/court"}, Folders: func(string) []string { return nil }, Entries: func(string) []FileEntry { return entries.Get() }}
	p := newExplorerProbe(opts)
	tt := show(t, 720, 400, p.view)
	if err := tt.Click("b.txt"); err != nil {
		t.Fatal(err)
	}
	entries.Set(entries.Peek()[:1])
	tt.Frame()
	if got := p.s.Keys(); len(got) != 0 {
		t.Fatalf("removed selection %v", got)
	}
}

func TestFileExplorerLargeAndRevision(t *testing.T) {
	entries := make([]FileEntry, 100000)
	for i := range entries {
		name := fmt.Sprintf("f-%d.txt", i)
		entries[i] = FileEntry{Path: "/court/" + name, Name: name}
	}
	list := ui.NewSignalFunc(entries, nil)
	opts := FileExplorerOptions{Roots: []string{"/court"}, Folders: func(string) []string { return nil }, Entries: func(string) []FileEntry { return list.Get() }}
	p := newExplorerProbe(opts)
	tt := show(t, 720, 400, p.view)
	n := 0
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "f-") {
			n++
		}
	}
	if n == 0 || n > 60 {
		t.Fatalf("built %d file labels", n)
	}
	if err := tt.Click("f-0.txt"); err != nil {
		t.Fatal(err)
	}
	next := slices.Clone(entries)
	next[0].Path = "/court/replaced.txt"
	list.Set(next)
	tt.Frame()
	if got := p.s.Keys(); len(got) != 0 {
		t.Fatalf("replaced selection %v", got)
	}
}
