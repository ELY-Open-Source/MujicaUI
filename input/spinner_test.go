package input

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestSpinnerLabelAndSize(t *testing.T) {
	tt := snaptest.Open(t, 400, 300, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		core.Spinner(core.SpinnerOptions{})
		core.Spinner(core.SpinnerOptions{Size: 32, Label: fixed("Fetching mail"), ShowLabel: true})
	})
	r, ok := tt.Find("加载中")
	if !ok || r.W != 16 || r.H != 16 {
		t.Fatalf("default mark %v %v", r, ok)
	}
	if n := len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != "加载中" })); n != 1 {
		t.Fatalf("hidden label painted: %d", n)
	}
	mark, ok := tt.Find("Fetching mail")
	if !ok || mark.W != 32 {
		t.Fatalf("sized mark %v %v", mark, ok)
	}
	if n := len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != "Fetching mail" })); n != 2 {
		t.Fatalf("label as name and text: %d of %q", n, tt.Texts())
	}
}

func TestSpinnerMotion(t *testing.T) {
	show := ui.NewSignal(true)
	tt := open(t, 100, 100, func() {
		ui.Show(show, func() { core.Spinner(core.SpinnerOptions{Size: 40}) })
	})
	a := encode(t, tt.Image())
	tt.Advance(150 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("spinner did not turn")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	a = encode(t, tt.Image())
	tt.Advance(150 * time.Millisecond)
	if !bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("spinner turned under reduced motion")
	}
	show.Set(false)
	tt.Frame()
	if _, ok := tt.Find("Loading"); ok {
		t.Fatal("hidden spinner still built")
	}
}

func TestSpinnerSnapshot(t *testing.T) {
	snapshot(t, "spinner", 360, 100, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24), s.Align(s.Center)).Children(func() {
			core.Spinner(core.SpinnerOptions{})
			core.Spinner(core.SpinnerOptions{Size: 24})
			core.Spinner(core.SpinnerOptions{Size: 20, Label: fixed("Syncing"), ShowLabel: true})
			Button("Saving", func() {}, ButtonOptions{Loading: fixed(true)})
		})
	})
}
