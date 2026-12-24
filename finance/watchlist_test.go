package finance

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func watchGroups() []WatchGroup {
	groups := mktWatch()
	for i := range groups {
		groups[i].ID = groups[i].Name
		for j := range groups[i].Items {
			groups[i].Items[j].ID = groups[i].Items[j].Symbol
		}
	}
	return groups
}

type watchProbe struct {
	selected, group *ui.Signal[string]
	groups          *ui.Signal[[]WatchGroup]
	hidden          *ui.Set[WatchColumn]
	off             *ui.Signal[bool]
	changed, moved  int
	submitted       string
}

func watchOpen(t *testing.T, groups []WatchGroup) (*watchProbe, *ui.Tester) {
	t.Helper()
	p := &watchProbe{selected: ui.NewSignal(""), group: ui.NewSignal(""), hidden: ui.NewSet[WatchColumn](), off: ui.NewSignal(false),
		groups: ui.NewSignalFunc(groups, func(_, _ []WatchGroup) bool { return false })}
	tt := chatTester(t, 700, 420, func() {
		Watchlist(p.selected, p.groups, WatchlistOptions{Group: p.group, Hidden: p.hidden,
			OnSubmit: func(it WatchItem) { p.submitted = it.ID },
			OnMove: func(rows []int, to int) {
				p.moved++
				next := slices.Clone(p.groups.Peek())
				next[0].Items = watchlistMove(next[0].Items, rows, to)
				p.groups.Set(next)
			}}).Disabled(p.off).OnChange(func() { p.changed++ })
	})
	return p, tt
}

// watchlistMove is how a caller applies a move.
func watchlistMove(items []WatchItem, rows []int, to int) []WatchItem {
	var moved, rest []WatchItem
	at := to
	for i, it := range items {
		if slices.Contains(rows, i) {
			moved = append(moved, it)
			if i < to {
				at--
			}
		} else {
			rest = append(rest, it)
		}
	}
	return slices.Insert(rest, at, moved...)
}

func TestWatchlistSelectKeepsThroughUpdates(t *testing.T) {
	p, tt := watchOpen(t, watchGroups())
	if err := tt.Click("MSFT"); err != nil {
		t.Fatal(err)
	}
	if p.selected.Peek() != "MSFT" || p.changed != 1 {
		t.Fatalf("selected %q changes %d", p.selected.Peek(), p.changed)
	}
	// A refresh with new prices in a new order keeps the choice on MSFT.
	next := watchGroups()
	next[0].Items = []WatchItem{next[0].Items[2], next[0].Items[1], next[0].Items[0]}
	next[0].Items[1].Price = 420
	p.groups.Set(next)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if p.selected.Peek() != "AAPL" {
		t.Fatalf("Down after refresh chose %q", p.selected.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if p.submitted != "AAPL" {
		t.Fatalf("Enter submitted %q", p.submitted)
	}
	p.selected.Set("NVDA")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if p.submitted != "NVDA" || p.changed != 2 {
		t.Fatalf("outside set: submitted %q changes %d", p.submitted, p.changed)
	}
}

func TestWatchlistColumnsAndGroups(t *testing.T) {
	p, tt := watchOpen(t, watchGroups())
	if !tt.HasText("51,000,000") {
		t.Fatalf("volume missing: %q", tt.Texts())
	}
	_ = tt.Click("Columns")
	_ = tt.Click("Volume")
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("51,000,000") || !p.hidden.Has(WatchVolume) {
		t.Fatalf("volume column still shown: %q", tt.Texts())
	}
	_ = tt.Click("Energy")
	if p.group.Peek() != "Energy" || !tt.HasText("XOM") || tt.HasText("AAPL") || p.changed != 0 {
		t.Fatalf("group %q texts %q", p.group.Peek(), tt.Texts())
	}
	p.group.Set("Tech")
	tt.Frame()
	if !tt.HasText("AAPL") || tt.HasText("XOM") {
		t.Fatalf("outside group: %q", tt.Texts())
	}
}

func TestWatchlistDragReorders(t *testing.T) {
	p, tt := watchOpen(t, watchGroups())
	from, _ := tt.Find("NVDA")
	to, _ := tt.Find("AAPL")
	tt.Drag(ui.Point{X: from.X, Y: from.Y + from.H/2}, ui.Point{X: to.X, Y: to.Y})
	if p.moved != 1 || p.groups.Peek()[0].Items[0].Symbol != "NVDA" {
		t.Fatalf("moved %d order %v", p.moved, p.groups.Peek()[0].Items)
	}
}

func TestWatchlistDisabledAndLarge(t *testing.T) {
	p, tt := watchOpen(t, watchGroups())
	p.off.Set(true)
	tt.Frame()
	_ = tt.Click("MSFT")
	if p.selected.Peek() != "" || p.changed != 0 {
		t.Fatalf("disabled list chose %q", p.selected.Peek())
	}
	big := []WatchGroup{{ID: "all", Name: "All"}}
	for i := range 100000 {
		big[0].Items = append(big[0].Items, WatchItem{ID: fmt.Sprint(i), Symbol: fmt.Sprint("S", i), Price: 1})
	}
	_, tt = watchOpen(t, big)
	if n := len(tt.Texts()); n > 200 {
		t.Fatalf("built %d texts for 100000 rows", n)
	}
}

func TestWatchlistSnapshot(t *testing.T) {
	selected, groups := ui.NewSignal("MSFT"), watchGroups()
	snapshot(t, "watchlist", 640, 260, func() {
		ui.Column().Style(s.Padding(16), s.Height(260)).Children(func() { Watchlist(selected, groups, WatchlistOptions{}) })
	})
}
