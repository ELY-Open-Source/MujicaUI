package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func devPageTester(t *testing.T, p page, mode core.Mode, events *[]string) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: mode} }, func() {
			ui.Column().Style(s.Padding(16)).Children(func() { p.Demo(func(s string) { *events = append(*events, s) }) })
		})
	}, 1000, 800)
	t.Cleanup(func() { snaptest.Clean(t, tt) })
	return tt
}

func TestDevtoolsPagesControlsAndThemes(t *testing.T) {
	if len(devtoolsPages) != 17 {
		t.Fatalf("pages=%d", len(devtoolsPages))
	}
	for _, p := range devtoolsPages {
		t.Run(p.Name, func(t *testing.T) {
			for _, mode := range []core.Mode{core.Light, core.Dark} {
				var events []string
				tt := devPageTester(t, p, mode, &events)
				if p.Category != "Dashboards & Dev Tools" || p.Code == "" || p.Keys == "" {
					t.Fatal("page metadata")
				}
				if err := tt.Click("Disabled"); err != nil {
					t.Fatal(err)
				}
				if len(events) != 1 || events[0] != "disabled changed" {
					t.Fatalf("control events %v", events)
				}
				if err := tt.Click("Disabled"); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find("Empty data"); ok {
					if err := tt.Click("Empty data"); err != nil {
						t.Fatal(err)
					}
					if events[len(events)-1] != "data state changed" {
						t.Fatal("empty event")
					}
					if err := tt.Click("Empty data"); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

func TestDevtoolsDemoEvents(t *testing.T) {
	cases := []struct{ id, label, event string }{
		{"443", "Acknowledge", "acknowledged cpu"},
		{"447", "Append line", "line appended"},
		{"450", "Append sample", "sample appended"},
		{"451", "Refresh", "refresh requested"},
		{"453", "Copy path", "path copied"},
		{"454", "Format", "JSON edited; valid=true"},
		{"456", "Send", "send requested"},
		{"458", "Add row", "pairs edited"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			ran := 0
			for _, p := range devtoolsPages {
				if p.ID != tc.id {
					continue
				}
				var events []string
				ran++
				tt := devPageTester(t, p, core.Light, &events)
				if err := tt.Click(tc.label); err != nil {
					t.Fatal(err)
				}
				found := false
				for _, event := range events {
					found = found || event == tc.event
				}
				if !found {
					t.Fatalf("events %v want %s", events, tc.event)
				}
			}
			if ran != 1 {
				t.Fatalf("%d cases ran", ran)
			}
		})
	}
}
