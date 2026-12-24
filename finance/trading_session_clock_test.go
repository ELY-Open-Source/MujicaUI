package finance

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sessionDay = []TradingSession{{MarketPreMarket, 240, 570}, {MarketOpen, 570, 960}, {MarketAfterHours, 960, 1200}}

func TestTradingSessionClockZonesBoundariesAndHoliday(t *testing.T) {
	ny := SessionMarket{ID: "nyse", Name: "NYSE", Location: mktNewYork(), Sessions: sessionDay}
	for _, tc := range []struct {
		minute int
		phase  MarketPhase
	}{{239, MarketClosed}, {240, MarketPreMarket}, {569, MarketPreMarket}, {570, MarketOpen}, {960, MarketAfterHours}, {1200, MarketClosed}} {
		local := time.Date(2026, 10, 5, tc.minute/60, tc.minute%60, 0, 0, ny.Location)
		phase, next, _ := tradingSessionPhase(ny, local)
		if phase != tc.phase || !next.After(local) {
			t.Fatalf("at %d phase %d next %v", tc.minute, phase, next)
		}
	}
	now := ui.NewSignal(mktNow)
	tt := chatTester(t, 960, 260, func() {
		TradingSessionClock([]SessionMarket{ny, {ID: "sse", Name: "SSE", Location: time.FixedZone("CST", 8*3600), Holiday: true}},
			TradingSessionClockOptions{Now: now.Get})
	})
	if !tt.HasText("10:30 EDT") || !tt.HasText("22:30 CST") || !tt.HasText("Holiday") {
		t.Fatalf("zones %q", tt.Texts())
	}
	now.Set(mktNow.Add(time.Hour))
	tt.Frame()
	if !tt.HasText("11:30 EDT") {
		t.Fatalf("new instant %q", tt.Texts())
	}
	marketsPanic(t, func() {
		TradingSessionClock([]SessionMarket{{ID: "bad", Name: "Bad"}}, TradingSessionClockOptions{})
	})
}

func TestTradingSessionClockFollowsWindowClock(t *testing.T) {
	tt := chatTester(t, 960, 260, func() {
		TradingSessionClock([]SessionMarket{{ID: "u", Name: "UTC", Location: time.UTC, Sessions: sessionDay}}, TradingSessionClockOptions{})
	})
	want := tt.Now().Add(2 * time.Minute).UTC().Format("15:04 MST")
	tt.Advance(time.Minute)
	tt.Advance(time.Minute)
	if !tt.HasText(want) {
		t.Fatalf("want %s in %q", want, tt.Texts())
	}
}

func TestTradingSessionClockSnapshot(t *testing.T) {
	markets := []SessionMarket{
		{ID: "nyse", Name: "NYSE", Location: mktNewYork(), Sessions: sessionDay},
		{ID: "sse", Name: "SSE", Location: time.FixedZone("CST", 8*3600), Sessions: []TradingSession{{MarketOpen, 570, 690}, {MarketOpen, 780, 900}}},
	}
	snapshot(t, "trading_session_clock", 720, 220, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			TradingSessionClock(markets, TradingSessionClockOptions{Now: func() time.Time { return mktNow }})
		})
	})
}

func TestTradingSessionClockDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	m := SessionMarket{Name: "NYSE", Location: loc, Sessions: []TradingSession{{MarketOpen, 570, 960}}}
	local := time.Date(2026, 3, 8, 8, 0, 0, 0, loc)
	_, next, _ := tradingSessionPhase(m, local)
	if next.Hour() != 9 || next.Minute() != 30 {
		t.Fatalf("DST open %v", next)
	}
}
