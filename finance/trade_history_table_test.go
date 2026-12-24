package finance

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func tradeHistorySample() []FillRow {
	day := func(d, h int) time.Time { return time.Date(2026, 10, d, h, 0, 0, 0, time.UTC) }
	return []FillRow{
		{ID: "f1", Time: day(1, 10), Symbol: "MUJC", Side: SideBuy, Price: 400, Quantity: 10, Fee: 1.2},
		{ID: "f2", Time: day(3, 14), Symbol: "AVE", Side: SideSell, Price: 88.2, Quantity: 5, Fee: 0.4},
		{ID: "f3", Time: day(5, 9), Symbol: "OBLV", Side: SideBuy, Price: 12, Quantity: 100, Fee: 0.6},
	}
}

func tradeHistoryOpen(t *testing.T, dates *ui.Signal[datetime.DateRange], rows []FillRow, off *ui.Signal[bool], exported *[]FillRow, changed *int) *ui.Tester {
	t.Helper()
	return chatTester(t, 1000, 600, func() {
		ui.Box().Style(s.Width(960), s.Height(400)).Children(func() {
			TradeHistoryTable(dates, rows, TradeHistoryTableOptions{OnExport: func(r []FillRow) { *exported = r }}).
				Disabled(off).OnChange(func() { *changed++ })
		})
	})
}

func TestTradeHistoryTableRangeAndExport(t *testing.T) {
	week := datetime.DateRange{Start: core.Date{Year: 2026, Month: 10, Day: 2}, End: core.Date{Year: 2026, Month: 10, Day: 4}}
	dates, off := ui.NewSignal(week), ui.NewSignal(false)
	var exported []FillRow
	changed := 0
	tt := tradeHistoryOpen(t, dates, tradeHistorySample(), off, &exported, &changed)
	if tt.HasText("MUJC") || !tt.HasText("AVE") || tt.HasText("OBLV") {
		t.Fatalf("range: %q", tt.Texts())
	}
	if err := tt.Click("Export"); err != nil {
		t.Fatal(err)
	}
	if len(exported) != 1 || exported[0].ID != "f2" {
		t.Fatalf("exported %v", exported)
	}
	if err := tt.Click("All dates"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("MUJC") || !tt.HasText("OBLV") || !dates.Peek().IsZero() || changed != 1 {
		t.Fatalf("all dates: %q", tt.Texts())
	}
	_ = tt.Click("Export")
	if len(exported) != 3 {
		t.Fatalf("exported %d", len(exported))
	}
	dates.Set(week)
	tt.Frame()
	if tt.HasText("MUJC") || changed != 1 {
		t.Fatalf("outside set: %q", tt.Texts())
	}
	exported = nil
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Export")
	if exported != nil {
		t.Fatal("disabled table exported")
	}
}

func TestTradeHistoryTableSnapshot(t *testing.T) {
	dates := ui.NewSignal(datetime.DateRange{})
	snapshot(t, "trade_history_table", 900, 260, func() {
		ui.Column().Style(s.Padding(16), s.Height(240), s.Width(880)).Children(func() {
			TradeHistoryTable(dates, tradeHistorySample(), TradeHistoryTableOptions{})
		})
	})
}

// 100,000 fills build only visible rows.
func TestTradeHistoryTableLargeData(t *testing.T) {
	rows := make([]FillRow, 100_000)
	for i := range rows {
		rows[i] = FillRow{ID: fmt.Sprint(i), Time: time.Date(2026, 1, 1, 0, 0, i, 0, time.UTC), Symbol: "S", Side: SideSell, Price: 1, Quantity: 1}
	}
	var exported []FillRow
	changed := 0
	tt := tradeHistoryOpen(t, ui.NewSignal(datetime.DateRange{}), rows, ui.NewSignal(false), &exported, &changed)
	if n := len(tt.Texts()); n > 400 {
		t.Fatalf("built %d texts", n)
	}
}
