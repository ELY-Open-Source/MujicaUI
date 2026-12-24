package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestShimmerOnlyWhileLoading(t *testing.T) {
	loading := ui.NewSignal(true)
	tt := motionFrames(t, func() {
		Shimmer(loading, ShimmerOptions{Height: 40, Label: "Loading report"}, func() { ui.Text("Report ready") })
	}, 300, 100)
	if _, ok := tt.Find("Loading report"); !ok || tt.HasText("Report ready") {
		t.Fatalf("loading: %q", tt.Texts())
	}
	a := encode(t, tt.Image())
	tt.Advance(150 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) || !motionBusy(tt) {
		t.Fatal("shimmer does not sweep")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("shimmer repaints under reduced motion")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	loading.Set(false)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Report ready") || motionBusy(tt) {
		t.Fatalf("loaded: %q", tt.Texts())
	}
}

func TestShimmerInvalid(t *testing.T) {
	mustPanic(t, "negative width", func() { Shimmer(true, ShimmerOptions{Width: -1}, nil) })
}

func TestShimmerSnapshot(t *testing.T) {
	snapshot(t, "shimmer", 400, 140, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			Shimmer(true, ShimmerOptions{}, nil)
			Shimmer(true, ShimmerOptions{Width: 160, Height: 24}, nil)
			Shimmer(false, ShimmerOptions{}, func() { ui.Text("Loaded content") })
		})
	})
}
