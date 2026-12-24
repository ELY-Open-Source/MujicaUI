package finance

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tradingTester runs view in the default theme with trend tr; what MyGo reports of it fails t.
func tradingTester(t *testing.T, tr core.Trend, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, func() {
		core.UseTrend(func() core.Trend { return tr }, func() {
			ui.Column().Style(s.Padding(10), s.Align(s.Start), s.Width(s.Fill), s.Height(s.Fill)).Children(view)
		})
	})
}

func TestPriceTextFormatAndTrend(t *testing.T) {
	price := ui.NewSignal(12345.678)
	tt := tradingTester(t, core.GreenUp, 300, 100, func() {
		PriceText(price, PriceTextOptions{Decimals: 2, Compare: true, Reference: 12000})
	})
	if !tt.HasText("12,345.68") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if _, ok := tt.Find("12,345.68, up"); !ok {
		t.Fatal("trend not spoken")
	}
	price.Set(11000)
	tt.Frame()
	if _, ok := tt.Find("11,000.00, down"); !ok {
		t.Fatalf("down not spoken: %q", tt.Texts())
	}
	tt = tradingTester(t, core.GreenUp, 300, 100, func() {
		PriceText(1234.5, PriceTextOptions{Decimals: 3, NoGrouping: true})
	})
	if !tt.HasText("1234.500") {
		t.Fatalf("ungrouped %q", tt.Texts())
	}
}

func TestTrendColorsFollowUseTrend(t *testing.T) {
	var up, down [2]s.Color
	for i, tr := range []core.Trend{core.GreenUp, core.RedUp} {
		tradingTester(t, tr, 100, 100, func() { up[i], down[i] = core.TrendColor(1), core.TrendColor(-1) })
	}
	if up[0] != down[1] || down[0] != up[1] || up[0] == down[0] {
		t.Fatalf("up %v down %v", up, down)
	}
	marketsPanic(t, func() { core.UseTrend(func() core.Trend { return core.Trend(7) }, func() { core.TrendColor(1) }) })
}

// A change tints once; reduced motion never tints.
func TestPriceTextFlashesOnceAndNotUnderReducedMotion(t *testing.T) {
	for _, still := range []bool{false, true} {
		prefs := ui.Preferences{ReduceMotion: still, TextScale: 1}
		price := ui.NewSignal(10.0)
		tt := tradingTester(t, core.GreenUp, 200, 60, func() { PriceText(price, PriceTextOptions{}) })
		tt.SetPreferences(prefs)
		price.Set(10.5)
		tt.Frame()
		fresh := tradingTester(t, core.GreenUp, 200, 60, func() { PriceText(price, PriceTextOptions{}) })
		fresh.SetPreferences(prefs)
		fresh.Frame()
		same := bytes.Equal(tt.Image().Pix, fresh.Image().Pix)
		if same == !still {
			t.Fatalf("reduced motion %v: flashed %v", still, !same)
		}
		tt.Advance(priceTextFlash + 20*time.Millisecond)
		if !bytes.Equal(tt.Image().Pix, fresh.Image().Pix) {
			t.Fatalf("reduced motion %v: flash did not end", still)
		}
	}
}

func TestPriceTextRejectsNegativeDecimals(t *testing.T) {
	marketsPanic(t, func() { PriceText(1.0, PriceTextOptions{Decimals: -1}) })
}

func TestPriceTextSnapshot(t *testing.T) {
	snapshot(t, "price_text", 320, 150, func() {
		ui.Column().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			PriceText(18234.5, PriceTextOptions{Size: theme.H2Size, Compare: true, Reference: 18000})
			PriceText(0.004521, PriceTextOptions{Decimals: 6, Compare: true, Reference: 0.0046})
			PriceText(100.0, PriceTextOptions{Compare: true, Reference: 100})
		})
	})
}
