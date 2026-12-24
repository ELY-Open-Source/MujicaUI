package devtools

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func filterSignal(f DashboardFilters) *ui.Signal[DashboardFilters] { return ui.NewSignalFunc(f, nil) }

func filterTester(t *testing.T, f *ui.Signal[DashboardFilters], off bool, changes *int) *ui.Tester {
	return devtoolsTester(t, func() {
		ui.Column().Style(s.Padding(8)).Children(func() {
			DashboardFilterBar(f, filterOpts).OnChange(func() { *changes++ }).Disabled(off)
		})
	}, 900, 420)
}

var filterOpts = DashboardFilterBarOptions{Envs: []string{"production", "staging"}, Tags: []string{"api", "web", "db"}}

func TestDashboardFilterBarChooseAndClear(t *testing.T) {
	f := filterSignal(DashboardFilters{})
	n := 0
	tt := filterTester(t, f, false, &n)
	_ = tt.Click("Time range")
	_ = tt.Click("Last 1 d")
	if f.Peek().Range != 24*time.Hour || n != 1 {
		t.Fatalf("range %v changes %d", f.Peek().Range, n)
	}
	_ = tt.Click("Environment")
	_ = tt.Click("staging")
	if f.Peek().Env != "staging" {
		t.Fatalf("env %q", f.Peek().Env)
	}
	_ = tt.Click("Tags")
	_ = tt.Click("db")
	if len(f.Peek().Tags) != 1 || f.Peek().Tags[0] != "db" {
		t.Fatalf("tags %v", f.Peek().Tags)
	}
	tt.Key(0, ui.KeyEscape)
	_ = tt.Click("Clear filters")
	if f.Peek().Range != 0 || f.Peek().Env != "" || len(f.Peek().Tags) != 0 || !tt.HasText("All environments") {
		t.Fatalf("clear: %+v", f.Peek())
	}
}

func TestDashboardFilterBarDisabledAndRules(t *testing.T) {
	f := filterSignal(DashboardFilters{Env: "production"})
	n := 0
	tt := filterTester(t, f, true, &n)
	_ = tt.Click("Clear filters")
	_ = tt.Click("Time range")
	_ = tt.Click("Last 1 h")
	if n != 0 || f.Peek().Env != "production" || f.Peek().Range != 0 {
		t.Fatalf("disabled changed: %+v", f.Peek())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unoffered env did not panic")
		}
	}()
	filterTester(t, filterSignal(DashboardFilters{Env: "moon"}), false, &n)
}

func TestDashboardFilterBarSnapshot(t *testing.T) {
	snapshot(t, "dashboard_filter_bar", 860, 90, func() {
		f := filterSignal(DashboardFilters{Range: time.Hour, Env: "production", Tags: []string{"api"}})
		ui.Column().Style(s.Padding(16)).Children(func() { DashboardFilterBar(f, filterOpts) })
	})
}

func TestDashboardFilterBarKeyboardAndAncestorDisabled(t *testing.T) {
	f := filterSignal(DashboardFilters{})
	disabled := ui.NewSignal(false)
	tt := devtoolsTester(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { DashboardFilterBar(f, filterOpts) })
	}, 900, 420)
	_ = tt.Click("Environment")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if f.Peek().Env != "production" {
		t.Fatal("keyboard environment")
	}
	_ = tt.Click("Environment")
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Clear filters")
	if f.Peek().Env != "production" || tt.HasText("staging") {
		t.Fatal("disabled filter or popup changed")
	}
}

func TestDashboardFilterBarRejectsUnknownTags(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unoffered tag accepted")
		}
	}()
	n := 0
	filterTester(t, filterSignal(DashboardFilters{Tags: []string{"unknown"}}), false, &n)
}

func TestDashboardFilterBarFollowsSet(t *testing.T) {
	f := filterSignal(DashboardFilters{})
	n := 0
	tt := filterTester(t, f, false, &n)
	f.Set(DashboardFilters{Env: "staging"})
	tt.Frame()
	if !tt.HasText("staging") || n != 0 {
		t.Fatalf("set: %q changes %d", tt.Texts(), n)
	}
}
