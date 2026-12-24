package feedback

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestLayoutTransitionResizes(t *testing.T) {
	wide := ui.NewSignal(false)
	var box ui.Element
	tt := motionFrames(t, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			box = LayoutTransition(LayoutTransitionOptions{Clip: true}, func() {
				ui.DynamicOn(wide.Get, func(w bool) {
					width := s.Length(100)
					if w {
						width = 300
					}
					ui.Box().Style(s.Size(width, 40))
				})
			})
		})
	}, 400, 120)
	wide.Set(true)
	tt.Frame()
	if !motionBusy(tt) {
		t.Fatal("resize did not animate")
	}
	tt.Advance(260 * time.Millisecond)
	if motionBusy(tt) || box.Bounds().W != 300 {
		t.Fatalf("settled width %v", box.Bounds().W)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("negative duration did not panic")
		}
	}()
	ui.Render(used(func() { LayoutTransition(LayoutTransitionOptions{Duration: -1}, nil) }), 100, 50, 1)
}

func TestLayoutTransitionSnapshot(t *testing.T) {
	snapshot(t, "layout_transition", 300, 100, func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			LayoutTransition(LayoutTransitionOptions{}, func() {
				ui.Text("A panel that grows").Style(s.Padding(12), s.Background(core.Tokens().Surface), s.Radius(4))
			})
		})
	})
}
