package main

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func tradingDemoTester(t *testing.T, p page, events ...*[]string) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		core.Use(nil, func() {
			ui.ScrollView().Style(s.Grow(1), s.Padding(24)).Children(func() {
				p.Demo(func(e string) {
					for _, list := range events {
						*list = append(*list, e)
					}
				})
			})
		})
	}, 1100, 900)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	return tt
}

func TestTradingDemosLogActions(t *testing.T) {
	for _, tc := range []struct{ id, label, want string }{
		{"161", "Move prices", "prices moved"}, {"163", "Tick up", "price 18247.00"}, {"165", "Next update", "book update 1"},
		{"167", "Add 20 trades", "20 trades"}, {"180", "Review order", "open"}, {"162", "Red means up (China)", "red up true"},
	} {
		i := slices.IndexFunc(tradingPages, func(p page) bool { return p.ID == tc.id })
		events := &[]string{}
		tt := tradingDemoTester(t, tradingPages[i], events)
		if err := tt.Click(tc.label); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(*events, tc.want) {
			t.Errorf("%s events %q, want %q", tc.id, *events, tc.want)
		}
	}
}
