package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestPriceChangeBadgeSignsAndWords(t *testing.T) {
	tt := tradingTester(t, core.GreenUp, 400, 160, func() {
		PriceChangeBadge(1.25, 0.85, PriceChangeBadgeOptions{})
		PriceChangeBadge(-3.0, -1.5, PriceChangeBadgeOptions{Decimals: 1})
		PriceChangeBadge(0.0, 0.0, PriceChangeBadgeOptions{HidePercent: true})
	})
	for _, want := range []string{"+1.25 (+0.85%)", "−3.0 (−1.50%)", "0.00"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	for _, name := range []string{"up +1.25 (+0.85%)", "down −3.0 (−1.50%)", "unchanged 0.00"} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("not spoken: %q", name)
		}
	}
}

func TestPriceChangeBadgeFollows(t *testing.T) {
	change := ui.NewSignal(1.0)
	tt := tradingTester(t, core.GreenUp, 400, 100, func() { PriceChangeBadge(change, 0.0, PriceChangeBadgeOptions{HidePercent: true}) })
	change.Set(-2)
	tt.Frame()
	if _, ok := tt.Find("down −2.00"); !ok {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestPriceChangeBadgeSnapshot(t *testing.T) {
	snapshot(t, "price_change_badge", 360, 80, func() {
		ui.Row().Style(s.Padding(20), s.Gap(10)).Children(func() {
			PriceChangeBadge(1.25, 0.85, PriceChangeBadgeOptions{})
			PriceChangeBadge(-3.4, -1.52, PriceChangeBadgeOptions{})
			PriceChangeBadge(0.0, 0.0, PriceChangeBadgeOptions{})
		})
	})
}
