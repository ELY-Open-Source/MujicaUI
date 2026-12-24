package feedback

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func progressPixel(tt *ui.Tester, x, y float32) s.Color {
	p := tt.Image().RGBAAt(int(x), int(y))
	return s.RGB(p.R, p.G, p.B)
}

func TestProgressReducedMotionJumpsMidTransition(t *testing.T) {
	v := ui.NewSignal(0.0)
	var bar ui.Element
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: core.Light} }, func() {
			ui.Column().Style(s.Width(300)).Children(func() { bar = Progress(v, ProgressOptions{}) })
		})
	}, 400, 100)
	v.Set(1)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	r := bar.Bounds()
	if got, want := progressPixel(tt, r.X+r.W*0.95, r.Y+r.H/2), theme.Light().AccentText; got != want {
		t.Fatalf("fill at 95%% is %v, want %v at once", got, want)
	}
}

func TestProgressStaticFillContrast(t *testing.T) {
	for _, m := range []core.Mode{core.Light, core.Dark} {
		k := theme.Light()
		if m == core.Dark {
			k = theme.Dark()
		}
		var bar ui.Element
		tt := ui.NewTester(func() {
			core.Use(func() core.Settings { return core.Settings{Mode: m} }, func() {
				ui.Column().Style(s.Width(300)).Children(func() {
					bar = Progress(0, ProgressOptions{Indeterminate: func() bool { return true }})
				})
			})
		}, 400, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
		tt.Frame()
		r := bar.Bounds()
		fill := progressPixel(tt, r.X+r.W/2, r.Y+r.H-3) // the bar is the last row
		for _, against := range []s.Color{k.Border, k.Background} {
			if cr := theme.Contrast(fill, against); cr < 3 {
				t.Errorf("%v: static fill %v vs %v is %.2f:1", m, fill, against, cr)
			}
		}
	}
}

func TestProgressValueText(t *testing.T) {
	v := ui.NewSignal(0.424)
	tt := motionFrames(t, func() {
		Progress(v, ProgressOptions{Label: "Uploading", ShowValue: true})
		Progress(1, ProgressOptions{Shape: ProgressRing, Label: "Indexing", ShowValue: true})
	}, 400, 300)
	if !tt.HasText("42%") || !tt.HasText("100%") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if r, ok := tt.Find("Indexing"); !ok || r.H < 48 {
		t.Fatalf("ring %v %v", r, ok)
	}
	v.Set(0)
	tt.Frame()
	if !tt.HasText("0%") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestProgressIndeterminateReducedMotion(t *testing.T) {
	tt := motionFrames(t, func() {
		Progress(math.NaN(), ProgressOptions{Indeterminate: func() bool { return true }, Label: "Connecting"})
	}, 400, 300)
	if tt.HasText("In progress") {
		t.Fatal("static note shown while moving")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	if !tt.HasText("In progress") {
		t.Fatal("no static note under reduced motion")
	}
	a := encode(t, tt.Image())
	tt.Frame()
	if string(a) != string(encode(t, tt.Image())) {
		t.Fatal("indeterminate bar moved under reduced motion")
	}
}

func TestProgressRingSize(t *testing.T) {
	var ring ui.Element
	tt := motionFrames(t, func() {
		ui.Row().Children(func() {
			ring = Progress(0.5, ProgressOptions{Shape: ProgressRing, Size: 24})
		})
	}, 400, 300)
	tt.Frame()
	if w := ring.Bounds().W; w != 24 {
		t.Fatalf("ring width %v", w)
	}
}

func TestMeterLevels(t *testing.T) {
	disk := &ui.MeterLevels{Warning: 80, Critical: 95}
	battery := &ui.MeterLevels{Warning: 20, Critical: 10}
	for _, tc := range []struct {
		v      float64
		levels *ui.MeterLevels
		want   int
	}{
		{50, disk, 0}, {80, disk, 1}, {94.9, disk, 1}, {95, disk, 2}, {100, disk, 2},
		{50, battery, 0}, {20, battery, 1}, {10, battery, 2}, {0, battery, 2}, {99, nil, 0},
	} {
		if got := meterLevel(tc.v, tc.levels); got != tc.want {
			t.Errorf("meterLevel(%v, %+v) = %d, want %d", tc.v, tc.levels, got, tc.want)
		}
	}
}

func TestMeterWords(t *testing.T) {
	v := ui.NewSignal(90.0)
	tt := ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
			Meter(v, MeterOptions{Max: 100, Levels: &ui.MeterLevels{Warning: 80, Critical: 95}, Label: "磁盘", ShowValue: true})
			Meter(15, MeterOptions{Max: 100, Levels: &ui.MeterLevels{Warning: 20, Critical: 10}, Label: "电量"})
		})
	}, 400, 300)
	if !tt.HasText("90 / 100 · 偏高") || !tt.HasText("偏低") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if _, ok := tt.Find("磁盘 (偏高)"); !ok {
		t.Fatal("meter name lacks its level")
	}
	v.Set(96)
	tt.Frame()
	if tt.HasText("90 / 100 · 偏高") {
		t.Fatalf("app's set not shown: %q", tt.Texts())
	}
}

func TestProgressAndMeterPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"progress above 1":  func() { Progress(1.2, ProgressOptions{}) },
		"progress NaN":      func() { Progress(math.NaN(), ProgressOptions{}) },
		"meter empty range": func() { Meter(5, MeterOptions{Min: 10, Max: 10}) },
		"meter outside":     func() { Meter(2, MeterOptions{}) },
		"meter levels": func() {
			Meter(5, MeterOptions{Max: 10, Levels: &ui.MeterLevels{Warning: 8, Critical: 12}})
		},
	} {
		mustPanic(t, name, f)
	}
}

func TestProgressSnapshot(t *testing.T) {
	yes := func() bool { return true }
	snapshot(t, "progress", 520, 300, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			Progress(0.62, ProgressOptions{Label: "Uploading 3 files", ShowValue: true})
			Progress(0, ProgressOptions{Indeterminate: yes, Label: "Connecting"})
			ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
				Progress(0.35, ProgressOptions{Shape: ProgressRing, ShowValue: true})
				Progress(0.8, ProgressOptions{Shape: ProgressRing, Size: 24, Label: "Indexing", ShowValue: true})
				Progress(0, ProgressOptions{Shape: ProgressRing, Indeterminate: yes, Label: "Waiting"})
			})
			Meter(42, MeterOptions{Max: 100, Label: "Memory", ShowValue: true, Levels: &ui.MeterLevels{Warning: 70, Critical: 90}})
			Meter(93, MeterOptions{Max: 100, Label: "Disk", ShowValue: true, Levels: &ui.MeterLevels{Warning: 70, Critical: 90}})
		})
	})
}
