package data

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStatisticFormat(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		p    int
		want string
	}{
		{1234567.891, 2, "1,234,567.89"},
		{999, 0, "999"},
		{1000, 0, "1,000"},
		{-42.5, 1, "−42.5"},
		{-0.001, 1, "0.0"},
		{0, 3, "0.000"},
		{math.Inf(1), 0, "+Inf"},
	} {
		if got := StatisticFormat(tc.v, tc.p); got != tc.want {
			t.Errorf("format(%v, %d) = %q, want %q", tc.v, tc.p, got, tc.want)
		}
	}
}

func TestStatisticChange(t *testing.T) {
	for _, tc := range []struct {
		change float64
		text   string
		word   string
	}{{3.26, "+3.3%", "up"}, {-1.5, "−1.5%", "down"}, {0, "0.0%", "unchanged"}} {
		tt := show(t, 400, 200, func() {
			Statistic(12840.0, StatisticOptions{Title: "Pilgrims", Prefix: "≈", Unit: "souls", Precision: 1, Change: always(tc.change), ChangeUnit: "%", ChangeNote: "vs last feast"})
		})
		for _, text := range []string{"Pilgrims", "≈12,840.0", "souls", tc.text, "vs last feast"} {
			if !tt.HasText(text) {
				t.Fatalf("%v: missing %q in %q", tc.change, text, tt.Texts())
			}
		}
		want := "Pilgrims ≈12,840.0 souls, " + tc.word + " " + tc.text
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("spoken label %q missing", want)
		}
	}
}

func TestStatisticFollows(t *testing.T) {
	value, change := ui.NewSignal(1.0), ui.NewSignal(2.0)
	tt := show(t, 400, 200, func() { Statistic(value, StatisticOptions{Title: "Bells", Change: change.Get}) })
	value.Set(1500)
	change.Set(-4)
	tt.Frame()
	if _, ok := tt.Find("Bells 1,500, down −4"); !ok || !tt.HasText("1,500") || !tt.HasText("−4") {
		t.Fatalf("not followed: %q", tt.Texts())
	}
}

func TestStatisticCustomFormatAndBadPrecision(t *testing.T) {
	tt := show(t, 200, 100, func() {
		Statistic(0.5, StatisticOptions{Format: func(v float64) string { return "half" }})
	})
	if !tt.HasText("half") {
		t.Fatalf("custom format: %q", tt.Texts())
	}
	panics(t, "mujica: Statistic with negative Precision", func() {
		show(t, 100, 100, func() { Statistic(1.0, StatisticOptions{Precision: -1}) })
	})
}

func TestStatisticSnapshot(t *testing.T) {
	snapshot(t, "statistic", 560, 140, func() {
		ui.Row().Style(s.Padding(20), s.Gap(40), s.Align(s.Start)).Children(func() {
			Statistic(12840.0, StatisticOptions{Title: "Pilgrims", Unit: "souls", Change: always(12.5), ChangeUnit: "%", Precision: 1, ChangeNote: "vs last feast"})
			Statistic(3.75, StatisticOptions{Title: "Tithe", Prefix: "£", Precision: 2, Change: always(-3.0), ChangeUnit: "%"})
			Statistic(7.0, StatisticOptions{Title: "Bells"})
		})
	})
}

func TestStatisticTextScale(t *testing.T) {
	var e ui.Element
	tt := show(t, 300, 300, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() { e = Statistic(7.0, StatisticOptions{}) })
	})
	tt.Frame()
	base := e.Bounds().H
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	if h := e.Bounds().H; h < base*1.8 {
		t.Fatalf("height %v at 200%%, %v at 100%%", h, base)
	}
}
