package chart

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestIntervalSelectorGroupsFavoritesAndDisabled(t *testing.T) {
	value := ui.NewSignal(Interval("1h"))
	favorites := ui.NewSignalFunc([]Interval{"1m", "1h"}, slices.Equal[[]Interval])
	disabled := ui.NewSignal(false)
	changes := 0
	tt := snaptest.Open(t, 500, 700, core.Settings{}, ui.TesterOptions{}, func() {
		IntervalSelector(value, favorites).Disabled(disabled).OnChange(func() { changes++ })
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("All intervals"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Minutes") || !tt.HasText("Hours") || !tt.HasText("Days and longer") {
		t.Fatalf("groups %q", tt.Texts())
	}
	if err := tt.Click("Add 4h to favorites"); err != nil {
		t.Fatal(err)
	}
	if got := favorites.Peek(); len(got) != 3 || got[2] != "4h" || changes != 0 {
		t.Fatalf("favorites %v changes %d", got, changes)
	}
	for range 50 {
		if tt.Focused("1M") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("1M") {
		t.Fatal("keyboard could not reach 1M")
	}
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "1M" || changes != 1 {
		t.Fatalf("interval %v changes %d", value.Peek(), changes)
	}
	if err := tt.Click("All intervals"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("Days and longer") {
		t.Fatal("disabled popup remained open")
	}
	tt.Key(ui.Alt, ui.KeyDown)
	if value.Peek() != "1M" || len(favorites.Peek()) != 3 {
		t.Fatal("disabled interval changed")
	}
}

func TestIntervalSelectorFollowsValue(t *testing.T) {
	value := ui.NewSignal(Interval("1h"))
	favorites := ui.NewSignalFunc([]Interval{"1m"}, slices.Equal[[]Interval])
	changes := 0
	tt := snaptest.Open(t, 500, 200, core.Settings{}, ui.TesterOptions{}, func() {
		IntervalSelector(value, favorites).OnChange(func() { changes++ })
	})
	value.Set("4h")
	tt.Frame()
	if !tt.HasText("4h") || tt.HasText("1h") || changes != 0 {
		t.Fatalf("texts %q changes %d", tt.Texts(), changes)
	}
	if err := tt.Click("1m"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "1m" || changes != 1 {
		t.Fatalf("value %v changes %d", value.Peek(), changes)
	}
}

func TestIntervalSelectorSnapshot(t *testing.T) {
	value := ui.NewSignal(Interval("1h"))
	favorites := ui.NewSignalFunc([]Interval{"1m", "5m", "1h", "1D"}, slices.Equal[[]Interval])
	snapshot(t, "interval_selector", 460, 90, func() {
		ui.Row().Style(s.Padding(12)).Children(func() { IntervalSelector(value, favorites) })
	})
}
