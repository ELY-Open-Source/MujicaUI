package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/reports"
)

func TestChartAndTradingPagesMakeNoReports(t *testing.T) {
	demos := map[string]func(*testing.T, string) (*ui.Tester, *[]string){"Charts I": c1Demo, "Charts II": c2Demo, "Markets": marketsDemo}
	ran := 0
	for _, list := range [][]page{charts1Pages, charts2Pages, marketsPages} {
		for _, p := range list {
			tt, _ := demos[p.Category](t, p.ID)
			tt.Frame()
			if err := reports.Of(tt); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
			ran++
		}
	}
	for _, p := range mktchartPages {
		tt, _ := mktDemoTester(t, p.ID)
		tt.Frame()
		if err := reports.Of(tt); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
		ran++
	}
	for _, p := range tradingPages {
		tt := tradingDemoTester(t, p)
		if err := reports.Of(tt); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
		ran++
	}
	if ran != 95 {
		t.Fatalf("%d pages ran", ran)
	}
}
