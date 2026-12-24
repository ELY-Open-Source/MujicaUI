package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func layoutPageTester(t *testing.T, id string, events *[]string) *ui.Tester {
	t.Helper()
	for _, p := range layoutPages {
		if p.ID == id {
			tt := ui.NewTester(func() {
				core.Use(nil, func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						p.Demo(func(e string) { *events = append(*events, e) })
					})
				})
			}, 900, 700)
			t.Cleanup(func() {
				snaptest.Clean(t, tt)
				tt.Close()
			})
			return tt
		}
	}
	t.Fatalf("no layout page %s", id)
	return nil
}

func TestLayoutStackDemoVerticalHasNoWrap(t *testing.T) {
	var events []string
	tt := layoutPageTester(t, "005", &events)
	if err := tt.Click("Wrap"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Horizontal"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Wrap") {
		t.Fatal("Wrap control offered for a vertical stack")
	}
	if err := tt.Click("Horizontal"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Wrap") {
		t.Fatal("Wrap control missing for a horizontal stack")
	}
	if len(events) != 3 || events[1] != "Horizontal: false" {
		t.Fatalf("events %q", events)
	}
}
