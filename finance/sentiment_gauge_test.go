package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

func TestSentimentGaugeBandsAndBoundary(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := chatTester(t, 400, 300, func() { SentimentGauge(value, SentimentGaugeOptions{Label: "Sentiment"}) })
	words := []string{"Extreme fear", "Fear", "Neutral", "Greed", "Extreme greed", "Extreme greed"}
	for i, v := range []float64{0, 20, 40, 60, 80, 100} {
		value.Set(v)
		tt.Frame()
		if !tt.HasText(words[i]) {
			t.Fatalf("value %v texts %q", v, tt.Texts())
		}
	}
	marketsPanic(t, func() { SentimentGauge(101.0, SentimentGaugeOptions{}) })
}

func TestSentimentGaugeSnapshot(t *testing.T) {
	snapshot(t, "sentiment_gauge", 320, 280, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SentimentGauge(72.0, SentimentGaugeOptions{Label: "Fear & Greed"})
		})
	})
}

func TestSentimentGaugeKeyboardReadout(t *testing.T) {
	tt := chatTester(t, 400, 300, func() { SentimentGauge(72.0, SentimentGaugeOptions{Label: "Sentiment"}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if len(tt.Announcements()) == 0 {
		t.Fatal("missing keyboard readout")
	}
}

func TestSentimentGaugeStatesKeepSize(t *testing.T) {
	status := ui.NewSignal(data.DataReady)
	empty := ui.NewSignal(false)
	retried := 0
	var root ui.Element
	tt := chatTester(t, 400, 300, func() {
		root = SentimentGauge(72.0, SentimentGaugeOptions{Label: "Sentiment", Status: status.Get, Empty: empty.Get,
			Error: func() string { return "Caller failed" }, OnRetry: func() { retried++ }})
	})
	settled := func() float32 { tt.Frame(); tt.Frame(); return root.Bounds().H }
	height := settled()
	status.Set(data.DataLoading)
	if h := settled(); h != height {
		t.Fatalf("loading height %v, ready %v", h, height)
	}
	status.Set(data.DataFailed)
	tt.Frame()
	_ = tt.Click("Retry")
	if retried != 1 {
		t.Fatalf("retries %d", retried)
	}
	status.Set(data.DataReady)
	empty.Set(true)
	if h := settled(); !tt.HasText("No data") || h != height {
		t.Fatalf("empty height %v, ready %v: %q", h, height, tt.Texts())
	}
}
