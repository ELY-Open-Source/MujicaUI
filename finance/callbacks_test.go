package finance

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func TestTablesReportSubmitAndSort(t *testing.T) {
	var submitted string
	var sorted ui.SortOrder
	sort := func(o ui.SortOrder) { sorted = o }
	type table struct {
		row, header, id, column string
		view                    func()
	}
	day := core.Date{Year: 2026, Month: 10, Day: 2}
	views := map[string]table{
		"TradeHistoryTable": {"AVE", "Symbol", "f2", "symbol", func() {
			TradeHistoryTable(ui.NewSignal(datetime.DateRange{}), tradeHistorySample(), TradeHistoryTableOptions{
				OnSubmit: func(r FillRow) { submitted = r.ID }, OnSort: sort})
		}},
		"Screener": {"AVE", "Symbol", "f2", "symbol", func() {
			Screener(screenerSignal(), []ScreenerField{{ID: "pe", Label: "P/E"}}, []ScreenerRow{{ID: "f2", Symbol: "AVE"}}, ScreenerOptions{
				OnSubmit: func(r ScreenerRow) { submitted = r.ID }, OnSort: sort})
		}},
		"EarningsCalendar": {"AVE", "Symbol", "e1", "symbol", func() {
			EarningsCalendar(ui.NewSignal(""), []EarningsEvent{{ID: "e1", Symbol: "AVE", Date: day}}, EarningsCalendarOptions{
				OnSubmit: func(r EarningsEvent) { submitted = r.ID }, OnSort: sort})
		}},
		"EconomicCalendar": {"Rate decision", "Time", "c1", "time", func() {
			events := []EconomicEvent{{ID: "c1", Country: "US", Title: "Rate decision", Importance: 3, Time: time.Date(2026, 10, 2, 9, 0, 0, 0, time.UTC)}}
			EconomicCalendar(ui.NewSignalFunc([]string{}, nil), ui.NewSignal(0), ui.NewSignal(""), events, EconomicCalendarOptions{
				OnSubmit: func(r EconomicEvent) { submitted = r.ID }, OnSort: sort})
		}},
	}
	ran := 0
	for name, v := range views {
		t.Run(name, func(t *testing.T) {
			ran++
			submitted, sorted = "", ui.SortOrder{}
			tt := chatTester(t, 1100, 600, func() {
				ui.Column().Style(s.Width(1060), s.Height(500)).Children(v.view)
			})
			tt.Frame()
			if err := tt.Click(v.row); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if submitted != v.id {
				t.Fatalf("submitted %q", submitted)
			}
			if err := tt.Click(v.header); err != nil {
				t.Fatal(err)
			}
			if sorted != (ui.SortOrder{Column: v.column}) {
				t.Fatalf("sorted %+v", sorted)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
