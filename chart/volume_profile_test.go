package chart

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// sampleCandles is a deterministic random walk, hourly from 2026-01-01.
func sampleCandles(n int) []Candle {
	out := make([]Candle, n)
	price := 100.0
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range out {
		o := price
		c := o + math.Sin(float64(i)*0.7)*1.5 + math.Cos(float64(i)*0.13)*0.8
		hi, lo := max(o, c)+0.6+math.Abs(math.Sin(float64(i)))*0.5, min(o, c)-0.5-math.Abs(math.Cos(float64(i)))*0.4
		out[i] = Candle{Time: base.Add(time.Duration(i) * time.Hour), Open: o, High: hi, Low: lo, Close: c, Volume: 1000 + float64(i%17)*130}
		price = c
	}
	return out
}

func TestVolumeProfileOfAndValueArea(t *testing.T) {
	cs := candlesOf([5]float64{10, 14, 10, 12, 400}, [5]float64{12, 12, 12, 12, 50}, [5]float64{11, 12, 10, 11, 100})
	bins := VolumeProfileOf(cs, 4) // bins of 1: 10-11, 11-12, 12-13, 13-14
	want := []float64{100 + 50, 100 + 50, 100 + 50, 100}
	for i, b := range bins {
		if math.Abs(b.Volume-want[i]) > 1e-9 || b.Low != 10+float64(i) {
			t.Fatalf("bin %d %+v, want volume %v", i, b, want[i])
		}
	}
	vb := []ProfileBin{{0, 1, 5}, {1, 2, 10}, {2, 3, 40}, {3, 4, 30}, {4, 5, 15}}
	poc, lo, hi := ValueArea(vb, 0.7)
	// 40, then 30 above: 70 of 100 is enough.
	if poc != 2 || lo != 2 || hi != 3 {
		t.Fatalf("value area %d %d..%d", poc, lo, hi)
	}
	if _, _, hi := ValueArea(vb, 1); hi != 4 {
		t.Fatal("full value area")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("zero bins accepted")
		}
	}()
	VolumeProfileOf(cs, 0)
}

func TestVolumeProfileKeyboard(t *testing.T) {
	vb := []ProfileBin{{0, 1, 5}, {1, 2, 10}, {2, 3, 40}, {3, 4, 30}, {4, 5, 15}}
	point := -1
	tt := snaptest.Open(t, 500, 360, core.Settings{}, ui.TesterOptions{}, func() {
		VolumeProfile(vb, VolumeProfileOptions{Frame: ChartFrame{Label: "Profile", OnPoint: func(i int) { point = i }}})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if point != 2 || !tt.HasText("2.00–3.00 · Vol 40 · POC · Value area") {
		t.Fatalf("POC readout %d %q", point, tt.Texts())
	}
	tt.Key(0, ui.KeyDown)
	if !tt.HasText("1.00–2.00 · Vol 10") || tt.HasText("1.00–2.00 · Vol 10 · Value area") {
		t.Fatalf("outside readout %q", tt.Texts())
	}
	marketsPanic(t, func() {
		VolumeProfile([]ProfileBin{{0, 2, 1}, {1, 3, 1}}, VolumeProfileOptions{Frame: ChartFrame{Label: "x"}})
	})
}

func TestVolumeProfileLargeDataBounded(t *testing.T) {
	bins := make([]ProfileBin, 100000)
	for i := range bins {
		bins[i] = ProfileBin{float64(i), float64(i + 1), float64(i%19 + 1)}
	}
	drawn, point := 0, -1
	tt := snaptest.Open(t, 640, 340, core.Settings{}, ui.TesterOptions{}, func() {
		ch := NewChart(ChartFrame{Label: "Profile", OnPoint: func(i int) { point = i }})
		ch.Build(volumeProfileSpec(ch, func() []ProfileBin { return bins }, 0.7, 2, &drawn))
	})
	tt.Image()
	if drawn <= 0 || drawn > 4*340+4 {
		t.Fatalf("painted %d profile bins", drawn)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if point != 99999 {
		t.Fatalf("last bin %d", point)
	}
}

func TestVolumeProfileSnapshot(t *testing.T) {
	bins := VolumeProfileOf(sampleCandles(200), 18)
	snapshot(t, "volume_profile", 480, 380, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			VolumeProfile(bins, VolumeProfileOptions{Frame: ChartFrame{Label: "Profile", Height: 290}})
		})
	})
}
