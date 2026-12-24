package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestCurrentTimeIndicatorPositionAndZone(t *testing.T) {
	now := time.Date(2026, time.October, 14, 3, 0, 0, 0, time.UTC) // 12:00 in Tokyo
	tt := calendarOpen(t, 200, 240, func() {
		ui.Box().Style(s.Size(200, 240)).Children(func() {
			CurrentTimeIndicator(CurrentTimeIndicatorOptions{Location: calTokyo, Day: oct(14), Now: now})
		})
	})
	if !tt.HasText("Now, 12:00") {
		t.Fatalf("label %v", tt.Texts())
	}
	img := tt.Image()
	if !datetimeNear(img.RGBAAt(100, 120), theme.Light().Danger) || datetimeNear(img.RGBAAt(100, 60), theme.Light().Danger) {
		t.Fatal("the line should sit halfway down at noon")
	}
}

func TestCurrentTimeIndicatorOtherDayHidden(t *testing.T) {
	now := time.Date(2026, time.October, 14, 12, 0, 0, 0, calTokyo)
	tt := calendarOpen(t, 200, 240, func() {
		ui.Box().Style(s.Size(200, 240)).Children(func() {
			CurrentTimeIndicator(CurrentTimeIndicatorOptions{Location: calTokyo, Day: oct(15), Now: now})
		})
	})
	if tt.HasText("Now,") {
		t.Fatal("no line on another day")
	}
	calendarPanics(t, "mujica: CurrentTimeIndicator needs a Location", func() { CurrentTimeIndicator(CurrentTimeIndicatorOptions{}) })
}

func TestCurrentTimeIndicatorUsesClockWhileShown(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := calendarOpen(t, 200, 240, func() {
		ui.Box().Style(s.Size(200, 240)).Children(func() {
			ui.Show(shown, func() { CurrentTimeIndicator(CurrentTimeIndicatorOptions{Location: time.Local}) })
		})
	})
	if !tt.HasText("Now, ") {
		t.Fatalf("today's line missing: %v", tt.Texts())
	}
	shown.Set(false)
	tt.Frame()
	if tt.HasText("Now, ") {
		t.Fatal("hidden indicator still shows")
	}
}

func TestCurrentTimeIndicatorSnapshot(t *testing.T) {
	now := time.Date(2026, time.October, 14, 15, 30, 0, 0, calTokyo)
	snapshot(t, "current_time_indicator", 240, 160, func() {
		ui.Box().Style(s.Margin(16), s.Size(208, 128), s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Children(func() {
			CurrentTimeIndicator(CurrentTimeIndicatorOptions{Location: calTokyo, Now: now})
		})
	})
}
