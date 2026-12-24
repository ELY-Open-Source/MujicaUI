package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestQuoteCardShowsQuoteAndChartSlot(t *testing.T) {
	charted := false
	q := ui.NewSignal(Quote{Symbol: "600519", Name: "Kweichow Moutai", Price: 1688.5, Change: 12.3, ChangePercent: 0.73})
	tt := finOpen(t, 400, 240, func() {
		QuoteCard(q.Get, QuoteCardOptions{Chart: func() { charted = true; ui.Text("chart") }})
	})
	for _, want := range []string{"600519", "Kweichow Moutai", "1,688.50", "+12.30 (+0.73%)", "chart"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if !charted {
		t.Fatal("chart slot not built")
	}
	q.Set(Quote{Symbol: "MUJC", Price: 1})
	tt.Frame()
	if !tt.HasText("MUJC") || tt.HasText("Kweichow Moutai") || !tt.HasText("1.00") {
		t.Fatalf("new quote: %q", tt.Texts())
	}
	marketsPanic(t, func() { QuoteCard(func() Quote { return Quote{} }, QuoteCardOptions{}) })
}

func TestQuoteCardSnapshot(t *testing.T) {
	snapshot(t, "quote_card", 300, 190, func() {
		ui.Column().Style(s.Padding(20), s.Align(s.Start)).Children(func() {
			q := Quote{Symbol: "MUJC", Name: "Ave Mujica Holdings", Price: 412.08, Change: -5.62, ChangePercent: -1.35}
			QuoteCard(func() Quote { return q }, QuoteCardOptions{Chart: func() {
				k := core.Tokens()
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Line(r.X, r.Y+r.H*0.3, r.X+r.W, r.Y+r.H*0.7, 1.5, k.Info)
				})
			}})
		})
	})
}
