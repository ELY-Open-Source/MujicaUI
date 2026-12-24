package chart

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChartTypeSwitcherKeyboardAndDisabled(t *testing.T) {
	value := ui.NewSignal(ChartCandles)
	disabled := ui.NewSignal(false)
	changes := 0
	tt := ui.NewTester(used(func() {
		ChartTypeSwitcher(value).Disabled(disabled).OnChange(func() { changes++ })
	}), 800, 100)
	tt.Key(0, ui.KeyTab)
	for _, want := range []ChartType{ChartOHLC, ChartLine, ChartArea, ChartHeikinAshi} {
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeySpace)
		if value.Peek() != want {
			t.Fatalf("type %v, want %v", value.Peek(), want)
		}
	}
	if changes != 4 {
		t.Fatalf("changes %d", changes)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if value.Peek() != ChartHeikinAshi || changes != 4 {
		t.Fatal("disabled type changed")
	}
	tt.Advance(time.Second)
	before := encode(t, tt.Image())
	value.Set(ChartCandles)
	tt.Frame()
	tt.Advance(time.Second)
	if bytes.Equal(before, encode(t, tt.Image())) || changes != 4 {
		t.Fatalf("outside set not shown, or reported: %d", changes)
	}
}

func TestChartTypeSwitcherSnapshot(t *testing.T) {
	value := ui.NewSignal(ChartCandles)
	snapshot(t, "chart_type_switcher", 680, 90, func() {
		ui.Row().Style(s.Padding(12)).Children(func() { ChartTypeSwitcher(value) })
	})
}
