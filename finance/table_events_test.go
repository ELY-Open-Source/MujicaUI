package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func TestTradeHistoryAndScreenerForwardSelection(t *testing.T) {
	views := map[string]func(selected *ui.Signal[string]) ui.Element{
		"TradeHistoryTable": func(selected *ui.Signal[string]) ui.Element {
			return TradeHistoryTable(ui.NewSignal(datetime.DateRange{}), tradeHistorySample(), TradeHistoryTableOptions{Selected: selected})
		},
		"Screener": func(selected *ui.Signal[string]) ui.Element {
			rows := []ScreenerRow{{ID: "f2", Symbol: "AVE"}}
			return Screener(screenerSignal(), []ScreenerField{{ID: "pe", Label: "P/E"}}, rows, ScreenerOptions{Selected: selected})
		},
	}
	ran := 0
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			ran++
			selected, changes := ui.NewSignal(""), 0
			tt := chatTester(t, 1000, 600, func() {
				ui.Box().Style(s.Width(960), s.Height(500)).Children(func() {
					view(selected).OnChange(func() { changes++ })
				})
			})
			tt.Frame()
			if err := tt.Click("AVE"); err != nil {
				t.Fatal(err)
			}
			if selected.Peek() != "f2" || changes != 1 {
				t.Fatalf("selected %q, %d changes", selected.Peek(), changes)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
