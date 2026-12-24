package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// motionFrames opens view in the default look; its reports must end empty.
func motionFrames(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// motionBusy reports whether one more frame keeps asking for frames.
func motionBusy(tt *ui.Tester) bool {
	tt.Frame()
	// One follow-up frame is a change settling, not motion.
	if tt.FrameRequested() {
		tt.Frame()
	}
	return tt.FrameRequested()
}

// inkRight is the rightmost column that differs from the corner. A progress bar's words reach no test lookup.
func inkRight(tt *ui.Tester) int {
	img := tt.Image()
	size := img.Bounds().Size()
	bg := img.RGBAAt(size.X-1, size.Y-1)
	for x := size.X - 1; x >= 0; x-- {
		for y := range size.Y {
			if img.RGBAAt(x, y) != bg {
				return x
			}
		}
	}
	return -1
}

var loaderCases = map[string]func(o LoaderOptions) ui.Element{
	"dots": DotsLoader, "bars": BarsLoader, "pulse": PulseLoader, "orbit": OrbitLoader, "wave": WaveLoader,
}

func testLoaderBehavior(t *testing.T, loader func(LoaderOptions) ui.Element) {
	t.Helper()
	words := motionFrames(t, func() { loader(LoaderOptions{Size: 32, Label: "Thinking", ShowLabel: true}) }, 200, 80)
	full := inkRight(words)
	show := ui.NewSignal(true)
	tt := motionFrames(t, func() {
		ui.Show(show.Get, func() { loader(LoaderOptions{Size: 32, Label: "Thinking"}) })
	}, 200, 80)
	if _, ok := tt.Find("Thinking"); !ok {
		t.Fatal("loader not named")
	}
	mark := inkRight(tt)
	if mark < 0 || mark+30 > full {
		t.Fatalf("label shown without ShowLabel: ink to %d", mark)
	}
	a := encode(t, tt.Image())
	tt.Advance(120 * time.Millisecond)
	if bytes.Equal(a, encode(t, tt.Image())) || !motionBusy(tt) {
		t.Fatal("loader does not move")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if motionBusy(tt) || inkRight(tt) < full-2 {
		t.Fatalf("reduced motion: still repainting or no static label: %q", tt.Texts())
	}
	a = encode(t, tt.Image())
	tt.Advance(120 * time.Millisecond)
	if !bytes.Equal(a, encode(t, tt.Image())) {
		t.Fatal("loader moved under reduced motion")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	show.Set(false)
	tt.Advance(time.Second)
	if motionBusy(tt) {
		t.Fatal("hidden loader keeps repainting")
	}
}

func TestLoadersInvalidSize(t *testing.T) {
	ran := 0
	for name, loader := range loaderCases {
		func() {
			defer func() {
				ran++
				if recover() == nil {
					t.Errorf("%s: negative size did not panic", name)
				}
			}()
			ui.Render(used(func() { loader(LoaderOptions{Size: -1}) }), 100, 50, 1)
		}()
	}
	if ran != 5 {
		t.Fatalf("ran %d loaders", ran)
	}
}

func loaderSnapshot(t *testing.T, name string, loader func(o LoaderOptions) ui.Element) {
	t.Helper()
	snapshot(t, name, 480, 90, func() {
		ui.Row().Style(s.Padding(20), s.Gap(24), s.Align(s.Center)).Children(func() {
			loader(LoaderOptions{})
			loader(LoaderOptions{Size: 28, Label: "Thinking", ShowLabel: true})
			loader(LoaderOptions{Size: 20, Color: core.Tokens().Info})
		})
	})
}

// motionCount counts texts and names equal to s.
func motionCount(tt *ui.Tester, s string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == s {
			n++
		}
	}
	return n
}
