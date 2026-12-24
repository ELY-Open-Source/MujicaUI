package media

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func volumeTester(t *testing.T, v *ui.Signal[float64], muted *ui.Signal[bool], disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 400, 200, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(40), s.Align(s.Start)).Disabled(disabled).Children(func() {
			VolumeControl(v, muted).OnChange(func() { *n++ })
		})
	})
}

func TestVolumeControlArrowsAndMute(t *testing.T) {
	v, muted, n := ui.NewSignal(0.5), ui.NewSignal(false), 0
	tt := volumeTester(t, v, muted, false, &n)
	if err := tt.Click("Mute"); err != nil {
		t.Fatal(err)
	}
	if !muted.Peek() {
		t.Fatal("mute button did not mute")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 0.45 || !muted.Peek() {
		t.Fatalf("Left: %v muted %v", v.Peek(), muted.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if v.Peek() != 0.55 || muted.Peek() {
		t.Fatalf("raising should unmute: %v muted %v", v.Peek(), muted.Peek())
	}
	tt.Key(0, ui.KeyM)
	if !muted.Peek() || n != 5 {
		t.Fatalf("M: muted %v changes %d", muted.Peek(), n)
	}
	tt.Key(0, ui.KeyEnd)
	if v.Peek() != 1 {
		t.Fatalf("End: %v", v.Peek())
	}
	changes := n
	v.Set(0.2)
	muted.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Unmute"); !ok {
		t.Fatalf("the app's mute is not shown: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "Volume"); !ok || info.Now != 0.2 {
		t.Fatalf("the app's volume is not shown: %+v", info)
	}
	if n != changes {
		t.Fatalf("the app's Set reported a change")
	}
}

func TestVolumeControlDisabled(t *testing.T) {
	v, muted, n := ui.NewSignal(0.5), ui.NewSignal(false), 0
	tt := volumeTester(t, v, muted, true, &n)
	_ = tt.Click("Mute")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyM)
	if v.Peek() != 0.5 || muted.Peek() || n != 0 {
		t.Fatalf("disabled changed %v %v", v.Peek(), muted.Peek())
	}
}

func TestVolumeControlRange(t *testing.T) {
	loud, m := ui.NewSignal(1.5), ui.NewSignal(false)
	mediaPanics(t, "over 1", func() { VolumeControl(loud, m) })
}

func TestVolumeControlSnapshot(t *testing.T) {
	a, b, ma, mb := ui.NewSignal(0.7), ui.NewSignal(0.3), ui.NewSignal(false), ui.NewSignal(true)
	snapshot(t, "volume_control", 260, 150, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16), s.Align(s.Start)).Children(func() {
			VolumeControl(a, ma)
			VolumeControl(b, mb)
		})
	})
}
