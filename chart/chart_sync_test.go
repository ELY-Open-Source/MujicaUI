package chart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChartSyncRangeCursorAndUnlink(t *testing.T) {
	cs := sampleCandles(300)
	sync := ChartSync{}
	v := MarketView{Count: 40, End: 200}
	sync.store("a", cs, &v, 150)
	var other MarketView
	sync.load("b", cs, &other)
	if other != v || sync.cursorIndex("b", cs) != 150 {
		t.Fatalf("sync %+v %+v", other, sync)
	}
	disabled := ui.NewSignal(false)
	changes := 0
	tt := ui.NewTester(used(func() {
		ui.Row().Disabled(disabled).Children(func() { sync.Link("b").OnChange(func() { changes++ }) })
	}), 300, 90)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if sync.linked("b") || sync.cursorIndex("b", cs) != -1 || changes != 1 || !tt.HasText("Not synced") {
		t.Fatalf("unlink failed: %d %q", changes, tt.Texts())
	}
	other = MarketView{Count: 12}
	sync.load("b", cs, &other)
	if other.Count != 12 {
		t.Fatal("unlinked view overwritten")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if sync.linked("b") || changes != 1 {
		t.Fatal("disabled link changed")
	}
	sync.store("a", cs, &v, -1)
	if !sync.Cursor.IsZero() {
		t.Fatal("cursor remained after leaving owner")
	}
}

func TestChartSyncSnapshot(t *testing.T) {
	cs := sampleCandles(50)
	sync := ChartSync{Cursor: cs[25].Time, owner: "a"}
	view := ui.NewSignal(MarketView{Count: 50})
	snapshot(t, "chart_sync", 640, 340, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			sync.Link("b")
			CandlestickChart(cs, view, CandlestickOptions{Frame: ChartFrame{Label: "Linked", Height: 230}, Sync: &sync, SyncID: "b"})
		})
	})
}
