package feedback

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func fixedStatus(st Status) func() Status { return func() Status { return st } }

func TestStatusIndicatorWords(t *testing.T) {
	want := map[Status]string{
		StatusSuccess: "Healthy", StatusWarning: "Degraded", StatusError: "Failing",
		StatusOffline: "Offline", StatusBusy: "Working",
	}
	for st, word := range want {
		tt := motionFrames(t, func() { StatusIndicator(fixedStatus(st), StatusIndicatorOptions{}) }, 300, 100)
		if !tt.HasText(word) {
			t.Errorf("%v: texts %q", st, tt.Texts())
		}
	}
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
			StatusIndicator(fixedStatus(StatusOffline), StatusIndicatorOptions{})
			StatusIndicator(fixedStatus(StatusSuccess), StatusIndicatorOptions{Label: func() string { return "Database online" }})
		})
	}, 300, 100)
	if !tt.HasText("离线") || !tt.HasText("Database online") || tt.HasText("正常") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestStatusIndicatorFollows(t *testing.T) {
	status := ui.NewSignal(StatusSuccess)
	tt := motionFrames(t, func() { StatusIndicator(status.Get, StatusIndicatorOptions{}) }, 300, 100)
	status.Set(StatusError)
	tt.Frame()
	if !tt.HasText("Failing") || tt.HasText("Healthy") {
		t.Fatalf("app's set: %q", tt.Texts())
	}
}

func TestStatusIndicatorShapesDiffer(t *testing.T) {
	// The same tone would still differ by shape: render each in one color.
	var imgs [][]byte
	for _, st := range []Status{StatusSuccess, StatusWarning, StatusError, StatusOffline} {
		tt := motionFrames(t, func() {
			StatusIndicator(fixedStatus(st), StatusIndicatorOptions{Label: func() string { return "Same" }})
		}, 120, 40)
		imgs = append(imgs, encode(t, tt.Image()))
	}
	for i := range imgs {
		for j := i + 1; j < len(imgs); j++ {
			if string(imgs[i]) == string(imgs[j]) {
				t.Errorf("statuses %d and %d draw alike", i, j)
			}
		}
	}
}

func TestStatusIndicatorPanicsOnUnknown(t *testing.T) {
	mustPanic(t, "unknown status", func() { StatusIndicator(fixedStatus(42), StatusIndicatorOptions{}) })
}

func TestStatusIndicatorSnapshot(t *testing.T) {
	snapshot(t, "status_indicator", 560, 80, func() {
		ui.Row().Style(s.Padding(24), s.Gap(20)).Children(func() {
			for _, st := range []Status{StatusSuccess, StatusWarning, StatusError, StatusOffline, StatusBusy} {
				StatusIndicator(fixedStatus(st), StatusIndicatorOptions{})
			}
		})
	})
}
