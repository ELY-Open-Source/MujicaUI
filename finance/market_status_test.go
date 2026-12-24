package finance

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMarketStatusPhasesAndNext(t *testing.T) {
	phase := ui.NewSignal(MarketClosed)
	tt := chatTester(t, 760, 150, func() {
		MarketStatus(phase.Get, MarketStatusOptions{Market: "NYSE", Now: func() time.Time { return mktNow },
			Next:      func() time.Time { return mktNow.Add(90 * time.Minute) },
			NextPhase: func() MarketPhase { return MarketAfterHours }})
	})
	for p, word := range []string{"Closed", "Pre-market", "Open", "After hours", "Holiday"} {
		phase.Set(MarketPhase(p))
		tt.Frame()
		if !tt.HasText(word) || !tt.HasText("After hours at 16:00 (in 1h 30m)") {
			t.Fatalf("phase %d texts %q", p, tt.Texts())
		}
	}
	marketsPanic(t, func() { MarketStatus(func() MarketPhase { return 99 }, MarketStatusOptions{}) })
}

func TestMarketStatusCountsDownOnTheWindowClock(t *testing.T) {
	var next time.Time
	tt := chatTester(t, 760, 150, func() {
		next = ui.Current().Now().Add(10 * time.Minute)
		MarketStatus(func() MarketPhase { return MarketClosed }, MarketStatusOptions{
			Next: func() time.Time { return next }, NextPhase: func() MarketPhase { return MarketOpen }})
	})
	has := func(part string) bool { return strings.Contains(strings.Join(tt.Texts(), "|"), part) }
	if !has("(in 10m)") {
		t.Fatalf("texts %q", tt.Texts())
	}
	// The text follows each whole minute of the clock.
	for range 3 {
		tt.Advance(61 * time.Second)
	}
	if !has("(in 8m)") {
		t.Fatalf("not counting: %q", tt.Texts())
	}
}

func TestMarketStatusSnapshot(t *testing.T) {
	snapshot(t, "market_status", 520, 160, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			MarketStatus(func() MarketPhase { return MarketOpen }, MarketStatusOptions{Market: "NYSE",
				Next:      func() time.Time { return mktNow.Add(5*time.Hour + 30*time.Minute) },
				NextPhase: func() MarketPhase { return MarketAfterHours }, Now: func() time.Time { return mktNow }})
			MarketStatus(func() MarketPhase { return MarketHoliday }, MarketStatusOptions{})
		})
	})
}
