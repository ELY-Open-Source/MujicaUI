package media

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestAudioSpectrumKeyboardReadout(t *testing.T) {
	bands := []float32{0.2, 0.9, 0.5}
	tt := snaptest.Open(t, 400, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(300)).Children(func() {
			AudioSpectrum(bands, AudioSpectrumOptions{BandLabel: func(i int) string { return []string{"63 Hz", "1 kHz", "8 kHz"}[i] }})
		})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	if got := tt.Announcements(); !slices.Equal(got, []string{"63 Hz: 20%", "1 kHz: 90%", "8 kHz: 50%"}) {
		t.Fatalf("announced %v", got)
	}
}

func TestAudioSpectrumNeverAnimates(t *testing.T) {
	builds := 0
	bands := []float32{0.3, 0.6}
	tt := snaptest.Open(t, 300, 200, core.Settings{}, ui.TesterOptions{}, func() {
		builds++
		AudioSpectrum(bands, AudioSpectrumOptions{})
	})
	start := builds
	tt.Frame()
	if builds != start || start != 1 {
		t.Fatalf("one frame built %d times: the spectrum asked for more", builds-start)
	}
}

func TestAudioSpectrumStates(t *testing.T) {
	var got []ui.Rect
	loading := func() data.DataStatus { return data.DataLoading }
	failed := func() data.DataStatus { return data.DataFailed }
	lost := func() string { return "Device lost" }
	for i, o := range []AudioSpectrumOptions{{}, {Status: loading}, {Status: failed, Error: lost}} {
		var el ui.Element
		tt := ui.NewTester(func() {
			core.Use(nil, func() {
				ui.Column().Style(s.Width(300)).Children(func() { el = AudioSpectrum([]float32(nil), o) })
			})
		}, 400, 200)
		tt.Frame()
		got = append(got, el.Bounds())
		if i == 2 && !tt.HasText("Device lost") {
			t.Fatal("error not shown")
		}
		if i == 0 && !tt.HasText("No signal") {
			t.Fatal("empty state not shown")
		}
	}
	if got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("state sizes %v", got)
	}
	mediaPanics(t, "band over 1", func() { AudioSpectrum([]float32{2}, AudioSpectrumOptions{}) })
	mediaPanics(t, "failed without error", func() {
		AudioSpectrum([]float32(nil), AudioSpectrumOptions{Status: func() data.DataStatus { return data.DataFailed }})
	})
}

func TestAudioSpectrumSnapshot(t *testing.T) {
	bands := make([]float32, 32)
	for i := range bands {
		bands[i] = float32(0.15 + 0.8*float64((i*37)%29)/29)
	}
	snapshot(t, "audio_spectrum", 420, 160, func() {
		ui.Column().Style(s.Padding(20), s.Width(380)).Children(func() { AudioSpectrum(bands, AudioSpectrumOptions{}) })
	})
}

func TestAudioSpectrumFollowsBands(t *testing.T) {
	bands := ui.NewSignalFunc([]float32{}, nil)
	tt := snaptest.Open(t, 300, 200, core.Settings{}, ui.TesterOptions{}, func() { AudioSpectrum(bands, AudioSpectrumOptions{}) })
	if !tt.HasText("No signal") {
		t.Fatalf("texts %v", tt.Texts())
	}
	bands.Set([]float32{0.5})
	tt.Frame()
	if tt.HasText("No signal") {
		t.Fatal("new bands kept the empty state")
	}
}
