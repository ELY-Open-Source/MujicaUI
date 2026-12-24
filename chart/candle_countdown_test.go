package chart

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestCandleCountdownIntervalsAndClock(t *testing.T) {
	now := time.Date(2026, 10, 5, 12, 34, 5, 0, time.UTC)
	iv := ui.NewSignal("1m")
	tt := snaptest.Open(t, 300, 100, core.Settings{}, ui.TesterOptions{}, func() {
		CandleCountdown(iv, CandleCountdownOptions{Now: now})
	})
	if !tt.HasText("00:55") {
		t.Fatalf("countdown %q", tt.Texts())
	}
	iv.Set("1h")
	tt.Frame()
	if !tt.HasText("25:55") {
		t.Fatalf("hour %q", tt.Texts())
	}
	for _, period := range Intervals {
		if !period.Close(now, time.UTC).After(now) {
			t.Fatalf("close %s", period)
		}
	}
	for _, tc := range []struct {
		d    time.Duration
		want string
	}{{time.Second, "00:01"}, {time.Hour + time.Second, "1:00:01"}, {48*time.Hour + time.Hour, "2d 01:00:00"}} {
		if got := candleCountdownText(tc.d); got != tc.want {
			t.Fatalf("text %q", got)
		}
	}
}

func TestCandleCountdownTicks(t *testing.T) {
	tt := snaptest.Open(t, 300, 100, core.Settings{}, ui.TesterOptions{}, func() {
		CandleCountdown(Interval("1m"), CandleCountdownOptions{})
	})
	want := func() string { return candleCountdownText(Interval("1m").Close(tt.Now(), time.UTC).Sub(tt.Now())) }
	before := want()
	tt.Advance(3 * time.Second)
	if before == want() || !tt.HasText(want()) {
		t.Fatalf("from %s, want %s in %q", before, want(), tt.Texts())
	}
}

func TestCandleCountdownSnapshot(t *testing.T) {
	snapshot(t, "candle_countdown", 300, 80, func() {
		ui.Row().Style(s.Padding(12)).Children(func() {
			CandleCountdown("1h", CandleCountdownOptions{Now: time.Date(2026, 10, 5, 12, 34, 5, 0, time.UTC)})
		})
	})
}
