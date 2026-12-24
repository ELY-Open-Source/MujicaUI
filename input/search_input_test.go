package input

import (
	"runtime"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestSearchInputSearchClearSubmit(t *testing.T) {
	q, changes, submits := ui.NewSignal(""), 0, 0
	tt := open(t, 400, 200, func() {
		root, _ := SearchInput(q, SearchInputOptions{OnSubmit: func() { submits++ }})
		root.OnChange(func() { changes++ })
	})
	must(t, tt.Click("Search"))
	tt.Type("rose")
	tt.Key(0, ui.KeyEnter)
	if q.Peek() != "rose" || changes != 1 || submits != 1 {
		t.Fatalf("query %q changes %d submits %d", q.Peek(), changes, submits)
	}
	must(t, tt.Click("Clear"))
	if q.Peek() != "" || changes != 2 {
		t.Fatalf("after clear %q changes %d", q.Peek(), changes)
	}
	tt.Type("lys")
	tt.Key(0, ui.KeyEscape)
	if q.Peek() != "" || changes != 4 {
		t.Fatalf("after Escape %q changes %d", q.Peek(), changes)
	}
}

type searchInputFind struct {
	q              *ui.Signal[string]
	cur            *ui.Signal[int]
	changes, moves int
	off            *ui.Signal[bool]
}

// searchInputFindTester counts matches of the query in a fixed text.
func searchInputFindTester(t *testing.T, locale core.Locale) (*searchInputFind, *ui.Tester) {
	t.Helper()
	const text = "rose lys rose crown rose"
	f := &searchInputFind{q: ui.NewSignal(""), cur: ui.NewSignal(0), off: ui.NewSignal(false)}
	return f, snaptest.Open(t, 500, 200, core.Settings{Locale: locale}, ui.TesterOptions{}, func() {
		matches := func() int {
			if f.q.Get() == "" {
				return 0
			}
			return strings.Count(text, f.q.Get())
		}
		root, _ := SearchInput(f.q, SearchInputOptions{Find: true, Matches: matches, Current: f.cur, Label: "Find in page", OnMove: func() { f.moves++ }})
		root.Disabled(f.off).OnChange(func() { f.changes++ })
	})
}

// searchInputNext presses the system's find-next keys.
func searchInputNext(tt *ui.Tester, mods ui.Modifiers) {
	if runtime.GOOS == "darwin" {
		tt.Key(mods|ui.Cmd, ui.KeyG)
	} else {
		tt.Key(mods, ui.KeyF3)
	}
}

func TestSearchInputFindBarNavigation(t *testing.T) {
	f, tt := searchInputFindTester(t, "")
	must(t, tt.Click("Find in page"))
	tt.Type("rose")
	if !tt.HasText("1 of 3") {
		t.Fatalf("count missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if f.cur.Peek() != 2 || !tt.HasText("3 of 3") {
		t.Fatalf("after two Enters current %d texts %q", f.cur.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if f.cur.Peek() != 0 {
		t.Fatalf("Enter did not wrap, current %d", f.cur.Peek())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	if f.cur.Peek() != 2 || f.q.Peek() != "rose" {
		t.Fatalf("Shift+Enter: current %d query %q", f.cur.Peek(), f.q.Peek())
	}
	must(t, tt.Click("Previous match"))
	must(t, tt.Click("Next match"))
	must(t, tt.Click("Next match"))
	if f.cur.Peek() != 0 || f.moves != 7 {
		t.Fatalf("buttons: current %d moves %d", f.cur.Peek(), f.moves)
	}
	searchInputNext(tt, 0)
	if f.cur.Peek() != 1 {
		t.Fatalf("find-next shortcut: current %d", f.cur.Peek())
	}
	searchInputNext(tt, ui.Shift)
	if f.cur.Peek() != 0 || f.moves != 9 {
		t.Fatalf("find-previous shortcut: current %d moves %d", f.cur.Peek(), f.moves)
	}
	if f.changes != 1 {
		t.Fatalf("a move counted as an edit: %d changes", f.changes)
	}
}

func TestSearchInputFindNoMatches(t *testing.T) {
	f, tt := searchInputFindTester(t, core.ZhCN)
	must(t, tt.Click("Find in page"))
	tt.Type("tulip")
	if !tt.HasText("无匹配") {
		t.Fatalf("no-match status missing: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("下一项")
	if f.cur.Peek() != 0 || f.moves != 0 {
		t.Fatalf("moved without matches: current %d moves %d", f.cur.Peek(), f.moves)
	}
}

func TestSearchInputFollowsFromOutside(t *testing.T) {
	f, tt := searchInputFindTester(t, "")
	f.q.Set("rose")
	f.cur.Set(9)
	tt.Frame()
	if f.cur.Peek() != 2 || !tt.HasText("3 of 3") {
		t.Fatalf("current %d not kept inside, texts %q", f.cur.Peek(), tt.Texts())
	}
	f.q.Set("lys")
	tt.Frame()
	if f.cur.Peek() != 0 || !tt.HasText("1 of 1") || f.changes != 0 || f.moves != 0 {
		t.Fatalf("current %d, texts %q, %d changes, %d moves", f.cur.Peek(), tt.Texts(), f.changes, f.moves)
	}
	f.q.Set("rose")
	f.off.Set(true)
	tt.Frame()
	searchInputNext(tt, 0)
	if f.cur.Peek() != 0 || f.moves != 0 {
		t.Fatal("the shortcut moves a disabled find bar")
	}
	if b := access(t, tt, "Next match").Bounds; b.W != theme.MinHitSize || b.H != theme.MinHitSize {
		t.Fatalf("step button %vx%v", b.W, b.H)
	}
}

func TestSearchInputChecks(t *testing.T) {
	q, n := ui.NewSignal(""), ui.NewSignal(0)
	panics(t, "mujica: SearchInput needs a query", func() { SearchInput(nil, SearchInputOptions{}) })
	panics(t, "mujica: SearchInput Find mode needs Current", func() { SearchInput(q, SearchInputOptions{Find: true}) })
	tt := open(t, 300, 200, func() { SearchInput(q, SearchInputOptions{Matches: n.Get}) })
	panicsLater(t, tt, "mujica: SearchInput Matches is negative", func() { n.Set(-1) })
}

func TestSearchInputSnapshot(t *testing.T) {
	a, b, f, cur := ui.NewSignal(""), ui.NewSignal("Marie"), ui.NewSignal("rose"), ui.NewSignal(1)
	snapshot(t, "search_input", 460, 220, func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(400)).Children(func() {
			SearchInput(a, SearchInputOptions{})
			SearchInput(b, SearchInputOptions{})
			SearchInput(f, SearchInputOptions{Find: true, Matches: fixed(3), Current: cur})
		})
	})
}
