package media

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func waveSamples(n int) []float32 {
	s := make([]float32, n)
	for i := range s {
		s[i] = float32(math.Sin(float64(i)/40) * (0.3 + 0.6*math.Abs(math.Sin(float64(i)/3000))))
	}
	return s
}

func fixed[T any](v T) func() T { return func() T { return v } }

func waveTester(t *testing.T, samples *ui.Signal[[]float32], opts AudioWaveformOptions, n *int) *ui.Tester {
	return snaptest.Open(t, 500, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() {
			AudioWaveform(samples, opts).OnChange(func() { *n++ })
		})
	})
}

func TestAudioWaveformSeekAndSelect(t *testing.T) {
	var seeks []time.Duration
	sel := ui.NewSignal(MediaRange{})
	position := ui.NewSignal(10 * time.Second)
	opts := AudioWaveformOptions{Duration: fixed(100 * time.Second), Position: position.Get, Selection: sel,
		OnSeek: func(d time.Duration) { seeks = append(seeks, d) }}
	n := 0
	tt := waveTester(t, ui.NewSignalFunc(waveSamples(5000), nil), opts, &n)
	r, ok := tt.Find("Waveform")
	if !ok {
		t.Fatal("not named")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if len(seeks) != 1 || seeks[0] < 48*time.Second || seeks[0] > 52*time.Second {
		t.Fatalf("click seeks %v", seeks)
	}
	tt.Press(ui.Point{X: r.X + r.W*0.2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W*0.3, Y: r.Y + r.H/2})
	tt.MoveTo(ui.Point{X: r.X + r.W*0.4, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W*0.4, Y: r.Y + r.H/2})
	v := sel.Peek()
	if v.Start < 18*time.Second || v.Start > 22*time.Second || v.End < 38*time.Second || v.End > 42*time.Second || len(seeks) != 1 {
		t.Fatalf("drag selection %+v, seeks %v", v, seeks)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Shift, ui.KeyRight)
	if sel.Peek() != (MediaRange{10 * time.Second, 15 * time.Second}) || n < 3 {
		t.Fatalf("Shift+Right selection %+v, changes %d", sel.Peek(), n)
	}
	tt.Key(0, ui.KeyRight)
	if seeks[len(seeks)-1] != 15*time.Second {
		t.Fatalf("Right seek %v", seeks)
	}
	before, changes := tt.Image(), n
	sel.Set(MediaRange{50 * time.Second, 70 * time.Second})
	tt.Frame()
	if n != changes || bytes.Equal(snaptest.Encode(t, before), snaptest.Encode(t, tt.Image())) {
		t.Fatalf("the app's selection: changes %d, or not drawn", n)
	}
}

func TestAudioWaveformComputesPeaksOnce(t *testing.T) {
	samples := ui.NewSignalFunc(waveSamples(100000), nil)
	position := ui.NewSignal(time.Duration(0))
	opts := AudioWaveformOptions{Duration: fixed(time.Minute), Position: position.Get, OnSeek: func(time.Duration) {}}
	n := 0
	tt := waveTester(t, samples, opts, &n)
	tt.Frame()
	before := waveformBuckets
	for range 5 {
		position.Set(position.Peek() + time.Second)
		tt.Frame()
	}
	if got := waveformBuckets - before; got != 0 {
		t.Fatalf("peaks rebuilt %d times without new data", got)
	}
	samples.Set(waveSamples(100000))
	tt.Frame()
	if waveformBuckets-before == 0 {
		t.Fatal("new data did not rebuild peaks")
	}
}

func TestAudioWaveformStatesKeepSize(t *testing.T) {
	var got []ui.Rect
	seek := func(time.Duration) {}
	for i, o := range []AudioWaveformOptions{{Duration: fixed(time.Second), OnSeek: seek}, {Status: fixed(data.DataLoading)}, {Status: fixed(data.DataFailed), Error: fixed("Decode failed")}} {
		var el ui.Element
		samples := waveSamples(100)
		if i != 0 {
			samples = nil
		}
		tt := ui.NewTester(func() {
			core.Use(nil, func() {
				ui.Column().Style(s.Width(300)).Children(func() { el = AudioWaveform(samples, o) })
			})
		}, 400, 200)
		tt.Frame()
		got = append(got, el.Bounds())
	}
	if got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("state sizes %v", got)
	}
}

func TestAudioWaveformDisabled(t *testing.T) {
	var seeks []time.Duration
	opts := AudioWaveformOptions{Duration: fixed(time.Minute), OnSeek: func(d time.Duration) { seeks = append(seeks, d) }}
	n := 0
	tt := ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Disabled(true).Style(s.Width(300)).Children(func() { AudioWaveform(waveSamples(500), opts).OnChange(func() { n++ }) })
		})
	}, 400, 200)
	r, _ := tt.Find("Waveform")
	tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + 10})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if len(seeks) != 0 || n != 0 {
		t.Fatalf("disabled waveform seeked %v", seeks)
	}
}

func TestAudioWaveformSnapshot(t *testing.T) {
	samples := waveSamples(20000)
	sel := ui.NewSignal(MediaRange{50 * time.Second, 70 * time.Second})
	snapshot(t, "audio_waveform", 460, 150, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() {
			AudioWaveform(samples, AudioWaveformOptions{Duration: fixed(2 * time.Minute), Position: fixed(40 * time.Second),
				Selection: sel, OnSeek: func(time.Duration) {}})
		})
	})
}
