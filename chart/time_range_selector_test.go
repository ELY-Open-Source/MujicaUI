package chart

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestTimeRangeSelectorPresetsCustomAndDisabled(t *testing.T) {
	value := ui.NewSignal(MarketRange{})
	disabled := ui.NewSignal(false)
	changes := 0
	tt := snaptest.Open(t, 850, 160, core.Settings{}, ui.TesterOptions{}, func() {
		TimeRangeSelector(value, TimeRangeSelectorOptions{Today: core.Date{Year: 2026, Month: time.October, Day: 5}}).
			Disabled(disabled).OnChange(func() { changes++ })
	})
	tt.Key(0, ui.KeyTab)
	for i, want := range []RangePreset{Range5D, Range1M, Range3M, RangeYTD, Range1Y, Range5Y, RangeCustom} {
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeySpace)
		if value.Peek().Preset != want || changes != i+1 {
			t.Fatalf("preset %v changes %d", value.Peek().Preset, changes)
		}
	}
	if c := value.Peek().Custom; c.Start != (core.Date{Year: 2026, Month: time.September, Day: 5}) || c.End != (core.Date{Year: 2026, Month: time.October, Day: 5}) {
		t.Fatalf("custom %+v", c)
	}
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	for p := Range1D; p <= RangeCustom; p++ {
		r := value.Peek()
		r.Preset = p
		from, to := r.Bounds(now, time.UTC)
		if !from.Before(to) {
			t.Fatalf("range %v: %v %v", p, from, to)
		}
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if value.Peek().Preset != RangeCustom {
		t.Fatal("disabled preset changed")
	}
	value.Set(MarketRange{Preset: Range1D})
	tt.Frame()
	if tt.HasText("2026-09-05") || changes != 7 {
		t.Fatalf("after Set: %q changes %d", tt.Texts(), changes)
	}
}

func TestTimeRangeSelectorSnapshot(t *testing.T) {
	value := ui.NewSignal(MarketRange{Preset: Range1M})
	snapshot(t, "time_range_selector", 680, 90, func() {
		ui.Row().Style(s.Padding(12)).Children(func() { TimeRangeSelector(value, TimeRangeSelectorOptions{}) })
	})
}
