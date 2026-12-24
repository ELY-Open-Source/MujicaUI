package code

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

func searchPanelSample() []SearchFileResult {
	return []SearchFileResult{
		{Path: "court/seal.go", Matches: []SearchMatch{{Line: 12, Text: "func Seal(d Decree) {", Start: 5, End: 9}, {Line: 30, Text: "\treturn Seal(next)", Start: 8, End: 12}}},
		{Path: "docs/ledger.md", Matches: []SearchMatch{{Line: 4, Text: "The seal is kept by the chancellor.", Start: 4, End: 8}}},
	}
}

type searchPanelProbe struct {
	results []SearchFileResult
	st      *ui.Signal[SearchPanelState]
	status  data.DataStatus
	err     string
	changed int
	edits   int
	opened  []SearchOpen
}

func (p *searchPanelProbe) view() {
	if p.st == nil {
		p.st = ui.NewSignalFunc(SearchPanelState{}, nil)
	}
	SearchPanel(p.results, p.st, SearchPanelOptions{
		Status:   func() data.DataStatus { return p.status },
		Error:    func() string { return p.err },
		OnSearch: func() { p.changed++ },
		OnOpen:   func(o SearchOpen) { p.opened = append(p.opened, o) },
	}).Style(s.Height(400)).OnChange(func() { p.edits++ })
}

func (p *searchPanelProbe) folded(path string) bool {
	return slices.Contains(p.st.Peek().Collapsed, path)
}

func TestSearchPanelGroupsAndOpens(t *testing.T) {
	p := &searchPanelProbe{results: searchPanelSample()}
	tt := open(t, 560, 420, p.view)
	if !tt.HasText("3 results in 2 files") || !tt.HasText("court/seal.go") {
		t.Fatalf("texts %q", tt.Texts())
	}
	r, _ := tt.Find("12")
	at := ui.Point{X: r.X + 60, Y: r.Y + r.H/2}
	tt.ClickAt(at)
	tt.PressButton(at, 0, 2)
	tt.ReleaseButton(at, 0)
	if len(p.opened) != 1 || p.opened[0] != (SearchOpen{"court/seal.go", 12}) {
		t.Fatalf("opened %v", p.opened)
	}
	if err := tt.Click("Fold court/seal.go"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("12") || !tt.HasText("docs/ledger.md") {
		t.Fatalf("fold kept hits: %q", tt.Texts())
	}
	_ = tt.Click("Unfold court/seal.go")
	if !tt.HasText("30") {
		t.Fatal("unfold did not show the hits")
	}
}

func TestSearchPanelQueryAndPatternsReport(t *testing.T) {
	p := &searchPanelProbe{}
	tt := open(t, 560, 420, p.view)
	if !tt.HasText("Type to search in files") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("seal")
	tt.Key(0, ui.KeyTab)
	tt.Type("*.go")
	if st := p.st.Peek(); p.changed != 2 || p.edits != 2 || st.Query != "seal" || st.Include != "*.go" {
		t.Fatalf("searched %d times, %d changes, %+v", p.changed, p.edits, st)
	}
	if !tt.HasText("No results") {
		t.Fatal("empty search with a query says nothing")
	}
}

func TestSearchPanelKeyboard(t *testing.T) {
	p := &searchPanelProbe{results: searchPanelSample()}
	tt := open(t, 560, 420, p.view)
	for range 5 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !p.folded("court/seal.go") {
		t.Fatal("Left on a file did not fold it")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.opened) != 1 || p.opened[0].Line != 30 {
		t.Fatalf("Enter opened %v", p.opened)
	}
}

func TestSearchPanelStatusAndDisabled(t *testing.T) {
	p := &searchPanelProbe{status: data.DataFailed, err: "index unavailable"}
	tt := open(t, 560, 420, p.view)
	if !tt.HasText("index unavailable") {
		t.Fatalf("texts %q", tt.Texts())
	}
	p = &searchPanelProbe{results: searchPanelSample()}
	tt = open(t, 560, 420, func() { ui.Column().Disabled(true).Children(p.view) })
	_ = tt.Click("Fold court/seal.go")
	if len(p.st.Peek().Collapsed) != 0 {
		t.Fatal("disabled panel folded")
	}
}

func TestSearchPanelBadRangePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("match outside its text did not panic")
		}
	}()
	p := &searchPanelProbe{results: []SearchFileResult{{Path: "a", Matches: []SearchMatch{{Text: "ab", Start: 1, End: 9}}}}}
	open(t, 560, 420, p.view)
}

func TestSearchPanelFollowsTheApp(t *testing.T) {
	results := ui.NewSignalFunc[[]SearchFileResult](nil, nil)
	st := ui.NewSignalFunc(SearchPanelState{}, nil)
	tt := open(t, 560, 420, func() { SearchPanel(results, st, SearchPanelOptions{}).Style(s.Height(400)) })
	st.Set(SearchPanelState{Query: "seal", Exclude: "*.md"})
	results.Set(searchPanelSample())
	tt.Frame()
	if !tt.HasText("seal") || !tt.HasText("*.md") || !tt.HasText("3 results in 2 files") {
		t.Fatalf("texts %q", tt.Texts())
	}
	st.Set(SearchPanelState{Collapsed: []string{"court/seal.go"}})
	tt.Frame()
	if tt.HasText("30") || !tt.HasText("4") {
		t.Fatalf("the app's fold did not show: %q", tt.Texts())
	}
}

func TestSearchPanelSnapshot(t *testing.T) {
	st := ui.NewSignalFunc(SearchPanelState{Query: "seal", Include: "*.go, *.md"}, nil)
	snapshot(t, "search_panel", 520, 300, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			SearchPanel(searchPanelSample(), st, SearchPanelOptions{}).Style(s.Height(276))
		})
	})
}
