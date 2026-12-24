package finance

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSymbolSearchResultsAndAsync(t *testing.T) {
	query := ui.NewSignal("")
	recent := []MarketSymbol{{ID: "aapl", Code: "AAPL", Name: "Apple", Market: "NASDAQ"}}
	rows := ui.NewSignalFunc(recent, slices.Equal[[]MarketSymbol])
	loading, failed, off := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(false)
	chosen, retried, changed := "", 0, 0
	tt := chatTester(t, 640, 450, func() {
		SymbolSearch(query, rows, func(m MarketSymbol) { chosen = m.Code }, SymbolSearchOptions{
			Markets: []string{"NASDAQ", "NYSE"}, Recent: func() []MarketSymbol { return recent },
			Loading: loading.Get, Error: failed.Get, OnRetry: func() { retried++ },
		}).Disabled(off).OnChange(func() { changed++ })
	})
	if !tt.HasText("Recent") {
		t.Fatal("recent missing")
	}
	_ = tt.Click("AAPL, Apple, NASDAQ")
	if chosen != "AAPL" {
		t.Fatalf("pick %q in %q", chosen, tt.Texts())
	}
	_ = tt.Click("Search code or name")
	tt.Type("z")
	if query.Peek() != "z" || changed != 1 {
		t.Fatalf("query %q changes %d", query.Peek(), changed)
	}
	query.Set("apple")
	loading.Set(true)
	rows.Set(nil)
	tt.Frame()
	if !tt.HasText("Searching") {
		t.Fatalf("loading missing: %q", tt.Texts())
	}
	loading.Set(false)
	failed.Set("Caller failed")
	tt.Frame()
	_ = tt.Click("Retry")
	if retried != 1 {
		t.Fatal("retry missing")
	}
	failed.Set("")
	tt.Frame()
	if !tt.HasText("No symbols match") {
		t.Fatalf("empty missing: %q", tt.Texts())
	}
	off.Set(true)
	rows.Set([]MarketSymbol{{ID: "a", Code: "AAPL"}})
	chosen = ""
	tt.Frame()
	_ = tt.Click("AAPL")
	if chosen != "" {
		t.Fatal("disabled pick")
	}
}

func TestSymbolSearchArrowNavigation(t *testing.T) {
	rows := []MarketSymbol{{ID: "a", Code: "AAPL", Name: "Apple"}, {ID: "m", Code: "MSFT", Name: "Microsoft"}}
	chosen := ""
	tt := chatTester(t, 640, 450, func() {
		SymbolSearch(ui.NewSignal("tech"), rows, func(m MarketSymbol) { chosen = m.Code }, SymbolSearchOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != "MSFT" {
		t.Fatalf("chosen %q", chosen)
	}
}

func TestSymbolSearchBuildsOnlyVisibleRows(t *testing.T) {
	rows := make([]MarketSymbol, 100_000)
	for i := range rows {
		rows[i] = MarketSymbol{ID: strconv.Itoa(i), Code: "S" + strconv.Itoa(i)}
	}
	tt := chatTester(t, 640, 400, func() {
		SymbolSearch(ui.NewSignal("company"), rows, func(MarketSymbol) {}, SymbolSearchOptions{})
	})
	if n := len(tt.Texts()); n > 200 {
		t.Fatalf("built %d texts", n)
	}
}

func TestSymbolSearchSnapshot(t *testing.T) {
	query := ui.NewSignal("")
	snapshot(t, "symbol_search", 520, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SymbolSearch(query, []MarketSymbol(nil), func(MarketSymbol) {}, SymbolSearchOptions{Markets: []string{"NASDAQ", "NYSE"},
				Recent: func() []MarketSymbol { return []MarketSymbol{{ID: "a", Code: "AAPL", Name: "Apple", Market: "NASDAQ"}} }})
		})
	})
}
