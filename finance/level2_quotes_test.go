package finance

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func level2Sample() Level2Data {
	return Level2Data{
		Bids: []L2Level{{100.00, 500, 12}, {99.99, 300, 4}},
		Asks: []L2Level{{100.01, 200, 3}, {100.02, 900, 21}, {100.03, 50, 1}},
	}
}

func TestLevel2QuotesLevels(t *testing.T) {
	tt := chatTester(t, 600, 300, func() {
		ui.Box().Style(s.Width(560)).Children(func() { Level2Quotes(level2Sample, Level2QuotesOptions{Levels: 3}) })
	})
	for _, name := range []string{"B1 100.00 500 12 orders", "S2 100.02 900 21 orders"} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("no row %q in %q", name, tt.Texts())
		}
	}
	if !tt.HasText("B3") || !tt.HasText("—") {
		t.Fatal("missing third bid not shown as empty")
	}
}

func TestLevel2MarkMoves(t *testing.T) {
	now := time.Unix(10, 0)
	var m, still level2Mark
	m.see(L2Level{100, 500, 12}, now)
	still.see(L2Level{99.99, 300, 4}, now)
	m.see(L2Level{100, 650, 13}, now)
	still.see(L2Level{99.99, 300, 4}, now)
	if m.dir != 1 || m.at.IsZero() {
		t.Fatalf("bid 1 mark %+v", m)
	}
	if still.dir != 0 || !still.at.IsZero() {
		t.Fatal("unchanged level marked")
	}
	m.see(L2Level{100.01, 650, 13}, now)
	if m.dir != 0 {
		t.Fatal("new price read as a size move")
	}
}

// A changed level shows its new size and flashes.
func TestLevel2QuotesHighlightsChangedLevel(t *testing.T) {
	data := ui.NewSignalFunc(level2Sample(), nil)
	tt := chatTester(t, 600, 300, func() { Level2Quotes(data.Get, Level2QuotesOptions{Levels: 2}) })
	row, _ := tt.Find("B1 100.00 500 12 orders")
	at := func() [4]uint8 {
		p := tt.Image().RGBAAt(int(row.X)+2, int(row.Y)+4)
		return [4]uint8{p.R, p.G, p.B, p.A}
	}
	before := at()
	data.Set(Level2Data{Bids: []L2Level{{100.00, 650, 13}, {99.99, 300, 4}}, Asks: level2Sample().Asks})
	tt.Frame()
	if _, ok := tt.Find("B1 100.00 650 13 orders"); !ok {
		t.Fatalf("new size not shown: %q", tt.Texts())
	}
	if at() == before {
		t.Fatal("nothing drawn for the change")
	}
	tt.Advance(time.Second)
	if at() != before {
		t.Fatal("flash did not end")
	}
}

func TestLevel2QuotesSnapshot(t *testing.T) {
	snapshot(t, "level2_quotes", 600, 230, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { Level2Quotes(level2Sample, Level2QuotesOptions{}) })
	})
}
