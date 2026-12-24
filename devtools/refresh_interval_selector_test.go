package devtools

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func refreshTester(t *testing.T, interval *ui.Signal[time.Duration], opts RefreshIntervalSelectorOptions, disabled *ui.Signal[bool], refreshes, changes *int) *ui.Tester {
	return showClean(t, 500, 400, func() {
		ui.Column().Disabled(disabled).Children(func() {
			RefreshIntervalSelector(interval, func() { *refreshes++ }, opts).OnChange(func() { *changes++ })
		})
	})
}

func TestRefreshIntervalSelectorManualAndAuto(t *testing.T) {
	interval := ui.NewSignal(time.Duration(0))
	opts := RefreshIntervalSelectorOptions{Intervals: []time.Duration{time.Second, time.Minute}}
	refreshes, changes := 0, 0
	tt := refreshTester(t, interval, opts, ui.NewSignal(false), &refreshes, &changes)
	_ = tt.Click("Refresh")
	if refreshes != 1 {
		t.Fatalf("manual refreshes %d", refreshes)
	}
	tt.Advance(1100 * time.Millisecond)
	if refreshes != 1 {
		t.Fatal("refreshed while off")
	}
	_ = tt.Click("Refresh interval")
	_ = tt.Click("Every 1 s")
	if interval.Peek() != time.Second || changes != 1 {
		t.Fatalf("interval %v changes %d", interval.Peek(), changes)
	}
	start := tt.Now()
	if !overlayUntil(tt, func() bool { return refreshes == 2 }) {
		t.Fatal("no automatic refresh")
	}
	if tt.Now().Sub(start) < 900*time.Millisecond {
		t.Fatal("refreshed before the interval")
	}
}

func TestRefreshIntervalSelectorRefreshingAndDisabled(t *testing.T) {
	interval := ui.NewSignal(time.Second)
	busy, disabled := ui.NewSignal(true), ui.NewSignal(false)
	opts := RefreshIntervalSelectorOptions{Intervals: []time.Duration{time.Second}, Refreshing: busy.Get}
	refreshes, changes := 0, 0
	tt := refreshTester(t, interval, opts, disabled, &refreshes, &changes)
	_ = tt.Click("Refresh")
	tt.Advance(1100 * time.Millisecond)
	if refreshes != 0 || !tt.HasText("Refresh") {
		t.Fatalf("refreshing: %d", refreshes)
	}
	disabled.Set(true)
	busy.Set(false)
	tt.Frame()
	tt.Advance(1100 * time.Millisecond)
	_ = tt.Click("Refresh")
	if refreshes != 0 {
		t.Fatalf("disabled refreshed %d", refreshes)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unoffered interval did not panic")
		}
	}()
	refreshTester(t, ui.NewSignal(7*time.Second), RefreshIntervalSelectorOptions{}, ui.NewSignal(false), &refreshes, &changes)
}

func TestRefreshIntervalSelectorOuterSetAndReenable(t *testing.T) {
	interval, disabled := ui.NewSignal(time.Duration(0)), ui.NewSignal(false)
	refreshes, changes := 0, 0
	tt := refreshTester(t, interval, RefreshIntervalSelectorOptions{}, disabled, &refreshes, &changes)
	interval.Set(time.Minute)
	tt.Frame()
	if !tt.HasText("Every 1 min") || changes != 0 {
		t.Fatalf("outer set: %q changes %d", tt.Texts(), changes)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Minute)
	if refreshes != 0 {
		t.Fatalf("disabled refreshed %d", refreshes)
	}
	disabled.Set(false)
	if !overlayUntil(tt, func() bool { return refreshes == 1 }) {
		t.Fatalf("no overdue refresh: %d", refreshes)
	}
}

func TestRefreshIntervalSelectorSnapshot(t *testing.T) {
	snapshot(t, "refresh_interval_selector", 420, 80, func() {
		interval := ui.NewSignal(30 * time.Second)
		ui.Column().Style(s.Padding(16)).Children(func() {
			RefreshIntervalSelector(interval, func() {}, RefreshIntervalSelectorOptions{})
		})
	})
}

func TestRefreshIntervalSelectorKeyboardAncestorDisable(t *testing.T) {
	interval := ui.NewSignal(time.Duration(0))
	disabled := ui.NewSignal(false)
	changes, refreshes := 0, 0
	tt := refreshTester(t, interval, RefreshIntervalSelectorOptions{}, disabled, &refreshes, &changes)
	_ = tt.Click("Refresh interval")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if interval.Peek() != 5*time.Second || changes != 1 {
		t.Fatal("keyboard interval")
	}
	_ = tt.Click("Refresh interval")
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if interval.Peek() != 5*time.Second || changes != 1 || refreshes != 0 || tt.HasText("Every 10 s") {
		t.Fatal("disabled popup remained active")
	}
}

func TestRefreshIntervalSelectorRejectsDuplicateIntervals(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate intervals accepted")
		}
	}()
	refreshes, changes := 0, 0
	refreshTester(t, ui.NewSignal(time.Duration(0)), RefreshIntervalSelectorOptions{Intervals: []time.Duration{time.Second, time.Second}}, ui.NewSignal(false), &refreshes, &changes)
}
