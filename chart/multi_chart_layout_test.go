package chart

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestMultiChartLayoutKeepsCellsAndDisabled(t *testing.T) {
	init := MultiChartState{Count: 6, Active: 5}
	for i := range init.Cells {
		init.Cells[i] = ChartCell{Symbol: "BTC", Interval: "1h", View: MarketView{Count: 20 + i}}
	}
	state := ui.NewSignal(init)
	disabled := ui.NewSignal(false)
	built, changes := map[int]bool{}, 0
	tt := snaptest.Open(t, 700, 300, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Disabled(disabled).Children(func() {
			MultiChartLayout(state, MultiChartLayoutOptions{Height: 200}, func(i int, cell *ui.Signal[ChartCell]) {
				built[i] = true
				ui.OnCleanup(func() { delete(built, i) })
				ui.Text(func() string { return cell.Get().Symbol })
			}).OnChange(func() { changes++ })
		})
	})
	if len(built) != 6 {
		t.Fatalf("built %d", len(built))
	}
	if err := tt.Click("6 charts"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if st := state.Peek(); st.Count != 4 || st.Active != 3 || len(built) != 4 || changes != 1 {
		t.Fatalf("layout %+v built %d changes %d", st, len(built), changes)
	}
	if state.Peek().Cells[5].View.Count != 25 {
		t.Fatal("hidden state lost")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if st := state.Peek(); st.Count != 6 || st.Cells[5].View.Count != 25 {
		t.Fatal("restored state lost")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if state.Peek().Count != 6 {
		t.Fatal("disabled layout changed")
	}
}

func TestMultiChartLayoutFollowsState(t *testing.T) {
	state := ui.NewSignal(MultiChartState{Count: 1})
	changes := 0
	tt := snaptest.Open(t, 700, 400, core.Settings{}, ui.TesterOptions{}, func() {
		MultiChartLayout(state, MultiChartLayoutOptions{}, func(i int, cell *ui.Signal[ChartCell]) {
			ui.Text(func() string { return fmt.Sprintf("cell %d %s", i, cell.Get().Symbol) })
			ui.Button("edit " + string(rune('a'+i))).OnClick(func() {
				v := cell.Peek()
				v.Symbol = "ETH"
				cell.Set(v)
			})
		}).OnChange(func() { changes++ })
	})
	st := state.Peek()
	st.Count = 2
	st.Cells[1].Symbol = "SOL"
	state.Set(st)
	tt.Frame()
	if !tt.HasText("cell 1 SOL") || changes != 0 {
		t.Fatalf("texts %q changes %d", tt.Texts(), changes)
	}
	if err := tt.Click("edit b"); err != nil {
		t.Fatal(err)
	}
	if st := state.Peek(); st.Cells[1].Symbol != "ETH" || st.Active != 1 || changes != 1 {
		t.Fatalf("state %+v changes %d", st, changes)
	}
	// A click on a cell's own area makes it active.
	if err := tt.Click("cell 0 "); err != nil {
		t.Fatal(err)
	}
	if st := state.Peek(); st.Active != 0 || changes != 2 {
		t.Fatalf("click: active %d changes %d", st.Active, changes)
	}
}

func TestMultiChartLayoutSnapshot(t *testing.T) {
	state := ui.NewSignal(MultiChartState{Count: 4})
	snapshot(t, "multi_chart_layout", 640, 360, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			MultiChartLayout(state, MultiChartLayoutOptions{Height: 280}, func(int, *ui.Signal[ChartCell]) { ui.Text("BTC · 1h") })
		})
	})
}
