package finance

import (
	"testing"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/egoist/mygo/ui"
)

func TestFailedTablesReportRetry(t *testing.T) {
	failed := func() data.DataStatus { return data.DataFailed }
	views := map[string]func(retry func()){
		"Screener": func(retry func()) {
			Screener(ui.NewSignalFunc([]ScreenerCondition{}, nil), []ScreenerField{{ID: "pe", Label: "P/E"}}, []ScreenerRow{}, ScreenerOptions{Status: failed, OnRetry: retry})
		},
		"EconomicCalendar": func(retry func()) {
			EconomicCalendar(ui.NewSignalFunc([]string{}, nil), ui.NewSignal(0), ui.NewSignal(""), []EconomicEvent{}, EconomicCalendarOptions{Status: failed, OnRetry: retry})
		},
		"TradeHistoryTable": func(retry func()) {
			TradeHistoryTable(ui.NewSignal(datetime.DateRange{}), []FillRow{}, TradeHistoryTableOptions{Status: failed, OnRetry: retry})
		},
		"EarningsCalendar": func(retry func()) {
			EarningsCalendar(ui.NewSignal(""), []EarningsEvent{}, EarningsCalendarOptions{Status: failed, OnRetry: retry})
		},
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			retries := 0
			tt := snaptest.Open(t, 900, 600, core.Settings{}, ui.TesterOptions{}, func() { view(func() { retries++ }) })
			tt.Frame()
			if err := tt.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			if retries != 1 {
				t.Fatalf("%d retries after a click", retries)
			}
		})
	}
}
