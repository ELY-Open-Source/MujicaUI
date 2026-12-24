package code

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func symbolSample() []Symbol {
	return []Symbol{
		{ID: "court", Name: "Court", Kind: SymbolType, Line: 3, EndLine: 40, Detail: "struct", Children: []Symbol{
			{ID: "seal", Name: "Seal", Kind: SymbolMethod, Line: 10, EndLine: 20, Detail: "(d Decree) error"},
			{ID: "ledger", Name: "ledger", Kind: SymbolField, Line: 5, EndLine: 5},
		}},
		{ID: "herald", Name: "Herald", Kind: SymbolFunction, Line: 44, EndLine: 60},
		{ID: "max", Name: "MaxSeals", Kind: SymbolConstant, Line: 1, EndLine: 1},
	}
}

type symbolProbe struct {
	symbols  []Symbol
	query    *ui.Signal[string]
	line     *ui.Signal[int]
	disabled bool
	changed  int
	jumped   []string
}

func (p *symbolProbe) open(t *testing.T) *ui.Tester {
	if p.query == nil {
		p.query = ui.NewSignal("")
	}
	if p.line == nil {
		p.line = ui.NewSignal(0)
	}
	return open(t, 400, 340, func() {
		SymbolOutline(p.symbols, p.query, SymbolOutlineOptions{CursorLine: p.line.Get,
			OnJump: func(sym Symbol) { p.jumped = append(p.jumped, sym.Name) },
		}).Style(s.Height(320)).Disabled(p.disabled).OnChange(func() { p.changed++ })
	})
}

func TestSymbolOutlineFollowsCursor(t *testing.T) {
	p := &symbolProbe{symbols: symbolSample(), line: ui.NewSignal(12)}
	tt := p.open(t)
	if !tt.HasText("Seal") {
		t.Fatalf("cursor at line 12 did not open Court: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	p.line.Set(50)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(p.jumped) != 2 || p.jumped[0] != "Seal" || p.jumped[1] != "Herald" {
		t.Fatalf("lines 12 and 50 chose %v", p.jumped)
	}
}

func TestSymbolOutlineFilter(t *testing.T) {
	p := &symbolProbe{symbols: symbolSample()}
	tt := p.open(t)
	tt.Key(0, ui.KeyTab)
	tt.Type("led")
	if !tt.HasText("Court") || !tt.HasText("ledger") || tt.HasText("Herald") || tt.HasText("Seal") || p.changed == 0 {
		t.Fatalf("filter shows %q, changed %d", tt.Texts(), p.changed)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	if !tt.HasText("No symbols") {
		t.Fatalf("texts %q", tt.Texts())
	}
	changed := p.changed
	p.query.Set("her")
	tt.Frame()
	if !tt.HasText("Herald") || tt.HasText("Court") || p.changed != changed {
		t.Fatalf("outside query shows %q, changed %d", tt.Texts(), p.changed)
	}
}

func TestSymbolOutlineJumpByKeyboard(t *testing.T) {
	p := &symbolProbe{symbols: symbolSample()}
	tt := p.open(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(p.jumped) != 1 || p.jumped[0] != "Herald" {
		t.Fatalf("jumped %v", p.jumped)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Seal") {
		t.Fatal("Right did not open Court")
	}
}

func TestSymbolOutlineDisabledAndBadKind(t *testing.T) {
	p := &symbolProbe{symbols: symbolSample(), disabled: true}
	tt := p.open(t)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(p.jumped) != 0 {
		t.Fatal("disabled outline jumped")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("bad kind did not panic")
		}
	}()
	(&symbolProbe{symbols: []Symbol{{ID: "x", Name: "x", Kind: 99}}}).open(t)
}

func TestSymbolOutlineSnapshot(t *testing.T) {
	query, line := ui.NewSignal(""), ui.NewSignal(12)
	snapshot(t, "symbol_outline", 360, 260, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			SymbolOutline(symbolSample(), query, SymbolOutlineOptions{CursorLine: line.Get}).Style(s.Height(236))
		})
	})
}
