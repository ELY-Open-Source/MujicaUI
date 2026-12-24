package feedback

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestCountUpCountsAndSettles(t *testing.T) {
	value := ui.NewSignal(100.0)
	tt := motionFrames(t, func() {
		CountUp(value, CountUpOptions{Duration: 300 * time.Millisecond})
	}, 200, 60)
	if !tt.HasText("100") || motionBusy(tt) {
		t.Fatalf("first value shown at once: %q", tt.Texts())
	}
	value.Set(200)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	mid := ""
	for _, s := range tt.Texts() {
		if s != "200" {
			mid = s
		}
	}
	if mid == "" || mid == "100" {
		t.Fatalf("no value between: %q", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if !slices.Equal(tt.Texts(), []string{"200"}) || motionBusy(tt) {
		t.Fatalf("did not settle: %q", tt.Texts())
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	value.Set(5)
	tt.Frame()
	if !slices.Equal(tt.Texts(), []string{"5"}) {
		t.Fatalf("reduced motion did not jump: %q", tt.Texts())
	}
}

func TestCountUpFormatAndInvalid(t *testing.T) {
	tt := motionFrames(t, func() {
		CountUp(12.345, CountUpOptions{Decimals: 1})
		CountUp(3, CountUpOptions{Format: func(v float64) string { return fmt.Sprintf("%.0f items", v) }})
	}, 300, 80)
	if !tt.HasText("12.3") || !tt.HasText("3 items") {
		t.Fatalf("format: %q", tt.Texts())
	}
	for _, o := range []CountUpOptions{{Duration: -1}, {Decimals: -1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", o)
				}
			}()
			ui.Render(used(func() { CountUp(1, o) }), 100, 50, 1)
		}()
	}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "finite") {
			t.Fatal("NaN did not panic")
		}
	}()
	ui.Render(used(func() { CountUp(nanValue(), CountUpOptions{}) }), 100, 50, 1)
}

func nanValue() float64 {
	zero := 0.0
	return zero / zero
}

func TestCountUpSnapshot(t *testing.T) {
	snapshot(t, "count_up", 300, 100, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			CountUp(12840, CountUpOptions{}).Style(s.FontSize(core.FontSize(28)), s.Font("Georgia, serif"))
			CountUp(0.875, CountUpOptions{Format: func(v float64) string { return fmt.Sprintf("%.1f%%", v*100) }})
		})
	})
}

func TestCountUpFiniteExtremeInterpolation(t *testing.T) {
	value := ui.NewSignal(-math.MaxFloat64)
	tt := motionFrames(t, func() {
		CountUp(value, CountUpOptions{Duration: time.Second, Format: func(v float64) string {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Error("finite endpoints produced non-finite text")
			}
			return fmt.Sprintf("%g", v)
		}})
	}, 300, 80)
	value.Set(math.MaxFloat64)
	tt.Frame()
}

func TestCountUpOffscreenStopsFrames(t *testing.T) {
	value := ui.NewSignal(1.0)
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Height(80), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Size(10, 200), s.Shrink(0))
			CountUp(value, CountUpOptions{Duration: time.Second})
		})
	}, 300, 80)
	value.Set(2)
	tt.Frame()
	if motionBusy(tt) {
		t.Fatal("offscreen CountUp requested continuous rebuilds")
	}
}

func TestCountUpRestoredMotionKeepsFinalValue(t *testing.T) {
	value := ui.NewSignal(0.0)
	shown := 0.0
	tt := motionFrames(t, func() {
		CountUp(value, CountUpOptions{Duration: 5 * time.Second, Format: func(v float64) string { shown = v; return fmt.Sprintf("%g", v) }})
	}, 300, 100)
	value.Set(100)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	tt.Frame()
	if shown != 100 || motionBusy(tt) {
		t.Fatalf("restored value %v", shown)
	}
}
