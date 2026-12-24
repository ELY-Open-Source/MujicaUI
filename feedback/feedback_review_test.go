package feedback

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestFeedbackTextFollowsTextScale(t *testing.T) {
	items := ui.NewSignalFunc([]Notification{{ID: "n", Title: "Backup complete", Read: true}, {ID: "u", Title: "Unread one"}}, nil)
	var empty, result ui.Element
	tt := motionFrames(t, func() {
		ui.Column().Children(func() {
			Progress(0.5, ProgressOptions{ShowValue: true})
			empty = EmptyState(EmptyStateOptions{Title: "Empty title", Description: "Short", NoIcon: true})
			result = Result(ResultOptions{Title: "Result title"})
			StatusIndicator(func() Status { return StatusSuccess }, StatusIndicatorOptions{})
			NotificationCenter(items, NotificationCenterOptions{})
		})
	}, 900, 2400)
	tt.Frame()
	empty1, result1 := empty.Bounds().H, result.Bounds().H
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame() // Bounds report the previous layout
	tt.Frame()
	for text, min := range map[string]float32{
		"50%":      theme.CaptionSize * 2,
		"Healthy":  theme.BodySize * 2,
		"1 unread": theme.CaptionSize * 2,
	} {
		if r, ok := tt.Find(text); !ok || r.H < min {
			t.Errorf("%q at 200%%: %v %v, want height >= %v", text, r, ok, min)
		}
	}
	// Titles are found only through their labeled groups: the groups must grow by the titles too.
	if grow := empty.Bounds().H - empty1; grow < theme.BodySize*theme.LineHeight+theme.H3Size {
		t.Errorf("EmptyState grew %v at 200%%; its title did not scale", grow)
	}
	if grow := result.Bounds().H - result1; grow < theme.H2Size {
		t.Errorf("Result grew %v at 200%%; its title did not scale", grow)
	}
}

func TestFeedbackRejectsInvalidInput(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	ran := 0
	for name, f := range map[string]func(){
		"progress shape":       func() { Progress(0.5, ProgressOptions{Shape: 7}) },
		"progress NaN size":    func() { Progress(0.5, ProgressOptions{Size: float32(nan)}) },
		"meter infinite range": func() { Meter(1, MeterOptions{Max: inf}) },
		"meter NaN min":        func() { Meter(1, MeterOptions{Min: nan, Max: 2}) },
		"meter NaN threshold": func() {
			Meter(1, MeterOptions{Max: 2, Levels: &ui.MeterLevels{Warning: nan, Critical: 2}})
		},
		"skeleton shape":        func() { Skeleton(SkeletonOptions{Shape: 5}) },
		"skeleton NaN width":    func() { Skeleton(SkeletonOptions{Width: float32(nan)}) },
		"spinner negative size": func() { core.Spinner(core.SpinnerOptions{Size: -4}) },
		"status unknown labeled": func() {
			StatusIndicator(func() Status { return 42 }, StatusIndicatorOptions{Label: func() string { return "Custom" }})
		},
		"alert severity":       func() { Alert(nil, "x", AlertOptions{Severity: 9}) },
		"toast severity":       func() { ShowToast(ToastMessage{Message: "x", Severity: -1}) },
		"meter negative width": func() { Meter(1, MeterOptions{Max: 2, Width: -1}) },
		"meter NaN width":      func() { Meter(1, MeterOptions{Max: 2, Width: float32(nan)}) },
		"meter infinite width": func() { Meter(1, MeterOptions{Max: 2, Width: float32(inf)}) },
	} {
		func() {
			defer func() {
				ran++
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.Render(used(f), 300, 200, 1)
		}()
	}
	if ran != 14 {
		t.Fatalf("ran %d cases", ran)
	}
}

func TestNotificationTitleOnlyHitHeight(t *testing.T) {
	items := ui.NewSignalFunc([]Notification{{ID: "n", Title: "Backup complete", Read: true}}, nil)
	tt := motionFrames(t, func() { NotificationCenter(items, NotificationCenterOptions{}) }, 600, 400)
	if r, ok := tt.Find("Backup complete"); !ok || r.H < theme.MinHitSize {
		t.Fatalf("title-only notification hit box %v %v", r, ok)
	}
}

func TestNotificationHeaderWrapsAtDoubleText(t *testing.T) {
	items := ui.NewSignalFunc([]Notification{{ID: "a", Title: "Build failed"}, {ID: "b", Title: "Backup complete", Read: true}}, nil)
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Width(520), s.Height(700)).Children(func() {
			NotificationCenter(items, NotificationCenterOptions{})
		})
	}, 600, 760)
	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	for _, s := range []string{"Notifications", "1 unread", "Mark all read", "Clear all"} {
		if r, ok := tt.Find(s); !ok || r.W == 0 || r.H == 0 || r.X < 0 || r.X+r.W > 520 {
			t.Errorf("%q at 200%%: %v %v", s, r, ok)
		}
	}
	click(t, tt, "Clear all")
	if len(items.Peek()) != 0 {
		t.Fatalf("Clear all at 200%% left %d items", len(items.Peek()))
	}
}

func TestProgressRingCaptionFitsAtDoubleText(t *testing.T) {
	tt := motionFrames(t, func() {
		ui.Row().Children(func() {
			Progress(1, ProgressOptions{Shape: ProgressRing, ShowValue: true})
		})
	}, 400, 200)
	for _, scale := range []float32{1, 2} {
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Frame()
		tt.Frame()
		ring, ok := tt.Find("Loading")
		text, ok2 := tt.Find("100%")
		if !ok || !ok2 {
			t.Fatalf("scale %v: ring %v text %v", scale, ok, ok2)
		}
		stroke := max(float32(3), ring.W/10)
		inside := text.X >= ring.X+stroke && text.X+text.W <= ring.X+ring.W-stroke
		outside := text.X >= ring.X+ring.W
		if !inside && !outside {
			t.Errorf("scale %v: caption %v clipped by ring %v", scale, text, ring)
		}
		if scale == 1 && !inside {
			t.Errorf("caption left the ring at 100%%: %v", text)
		}
	}
}

func TestProgressResumesFromDisplayedValueAfterReducedMotion(t *testing.T) {
	v := ui.NewSignal(0.0)
	var bar ui.Element
	tt := snaptest.Open(t, 400, 100, core.Settings{Mode: core.Light}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			bar = Progress(v, ProgressOptions{})
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	v.Set(0.5)
	tt.Frame()
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	r := bar.Bounds()
	filled := func(x float32) bool {
		got, want := tt.Image().RGBAAt(int(x), int(r.Y+r.H/2)), theme.Light().AccentText
		return got.R == want.R && got.G == want.G && got.B == want.B
	}
	if !filled(r.X + r.W*0.45) {
		t.Fatal("after motion returned the fill at 45% is missing")
	}
	v.Set(1)
	tt.Frame()
	if filled(r.X + r.W*0.95) {
		t.Fatal("restored motion did not animate the next change")
	}
}

func TestTraceViewerShowsEqualAttributes(t *testing.T) {
	spans := []TraceSpan{{ID: "a", Name: "run", End: 1, Attrs: []TraceAttr{{"retry", "timeout"}, {"retry", "timeout"}}}}
	tt := motionFrames(t, func() { TraceViewer(ui.NewSignal("a"), spans, TraceViewerOptions{}).Style(s.Height(500)) }, 800, 600)
	if n := motionCount(tt, "timeout"); n != 2 {
		t.Fatalf("equal attributes shown %d times: %q", n, tt.Texts())
	}
}
