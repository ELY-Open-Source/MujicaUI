package chart

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestMarketEmptyWindow(t *testing.T) {
	from, to := marketWindow(MarketView{}, 0, 200)
	if from != 0 || to != 0 {
		t.Fatalf("empty window %d..%d", from, to)
	}
}

func TestMarketDisabledAlert(t *testing.T) {
	cs := sampleCandles(2)
	sig := ui.NewSignalFunc(cs, nil)
	v := ui.NewSignal(MarketView{})
	alerts := ui.NewSignalFunc([]PriceAlertLine{{ID: "a", Price: cs[1].Close + 1}}, nil)
	disabled, fired := ui.NewSignal(false), 0
	tt := ui.NewTester(used(func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			CandlestickChart(sig, v, CandlestickOptions{Frame: ChartFrame{Label: "Price"}, Alerts: alerts,
				OnAlert: func(PriceAlertLine, Candle) { fired++ }})
		})
	}), 500, 320)
	disabled.Set(true)
	next := cs[1]
	next.Time = next.Time.Add(3600e9)
	next.Close += 2
	next.High = max(next.High, next.Close)
	sig.Set(append(cs, next))
	tt.Frame()
	if fired != 0 {
		t.Fatalf("disabled alert fired %d times", fired)
	}
}

func TestMarketDisabledLayoutCopy(t *testing.T) {
	state := ui.NewSignal(MultiChartState{Count: 2})
	offered := 0
	tt := ui.NewTester(used(func() {
		ui.Column().Disabled(func() bool { return true }).Children(func() {
			MultiChartLayout(state, MultiChartLayoutOptions{}, func(i int, cell *ui.Signal[ChartCell]) {
				offered++
				input.Button(fmt.Sprintf("Change %d", i), func() {
					v := cell.Peek()
					v.Symbol = "changed"
					cell.Set(v)
				}, input.ButtonOptions{})
			})
		})
	}), 600, 600)
	for i := range 2 {
		if err := tt.Click(fmt.Sprintf("Change %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if offered == 0 {
		t.Fatal("no cell was built")
	}
	if state.Peek().Cells[0].Symbol != "" || state.Peek().Cells[1].Symbol != "" {
		t.Fatalf("disabled layout wrote cells: %+v", state.Peek().Cells)
	}
}

func TestMarketDisabledParamsCopy(t *testing.T) {
	params := ui.NewSignalFunc[[]float64](nil, nil)
	ui.NewTester(used(func() {
		ui.Column().Disabled(func() bool { return true }).Children(func() { IndicatorParamsField(IndicatorMA, params) })
	}), 500, 100)
	if params.Peek() != nil {
		t.Fatalf("disabled field initialized caller parameters: %v", params.Peek())
	}
}

func TestMarketInvalidFiniteData(t *testing.T) {
	for _, v := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("nonfinite candle accepted: %v", v)
				}
			}()
			cs := sampleCandles(1)
			cs[0].High = v
			marketCheckCandles(cs)
		}()
	}
}

func TestMarketLockedUndo(t *testing.T) {
	d := DrawingTools{Items: []Drawing{{Tool: ToolHorizontal}}}
	d.Clear()
	d.Locked = true
	if d.Undo() || len(d.Items) != 0 {
		t.Fatal("locked drawings accepted undo")
	}
}
