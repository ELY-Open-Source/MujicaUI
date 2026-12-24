package feedback

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

type overlayProbe struct {
	saves, outside int
	cancels        int
	cancel, label  string
}

func overlayTester(t *testing.T, p *overlayProbe) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	loading := ui.NewSignal(false)
	return motionFrames(t, func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			LoadingOverlay(loading, LoadingOverlayOptions{Cancel: p.cancel, Label: p.label, OnCancel: func() { p.cancels++ }}, func() {
				ui.Column().Style(s.Padding(24)).Children(func() {
					input.Button("Save", func() { p.saves++ }, input.ButtonOptions{})
				})
			})
			input.Button("Outside", func() { p.outside++ }, input.ButtonOptions{})
		})
	}, 500, 400), loading
}

func TestLoadingOverlayBlocksOnlyItsRegion(t *testing.T) {
	p := &overlayProbe{}
	tt, loading := overlayTester(t, p)
	_ = tt.Click("Save")
	loading.Set(true)
	tt.Frame()
	r, _ := tt.Find("Save")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyEnter)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if p.saves != 1 || p.outside != 1 {
		t.Fatalf("saves %d outside %d", p.saves, p.outside)
	}
	if !tt.HasText("Loading…") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if a := tt.Announcements(); !slices.Contains(a, "Loading…") {
		t.Fatalf("announcements %q", a)
	}
	loading.Set(false)
	tt.Advance(time.Second)
	_ = tt.Click("Save")
	if p.saves != 2 || tt.HasText("Loading…") {
		t.Fatalf("after loading saves %d", p.saves)
	}
}

func TestLoadingOverlayCancelAndFocus(t *testing.T) {
	p := &overlayProbe{cancel: "Stop", label: "Importing"}
	tt, loading := overlayTester(t, p)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Save") {
		t.Fatal("Save not focused")
	}
	loading.Set(true)
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Stop") {
		t.Fatal("focus left the region instead of moving to cancel")
	}
	tt.Key(0, ui.KeyEscape)
	if p.cancels != 1 {
		t.Fatalf("Escape cancels %d", p.cancels)
	}
	click(t, tt, "Stop")
	if p.cancels != 2 || p.saves != 0 {
		t.Fatalf("cancels %d saves %d", p.cancels, p.saves)
	}
}

func TestLoadingOverlayFocusWithoutCancel(t *testing.T) {
	p := &overlayProbe{}
	tt, loading := overlayTester(t, p)
	tt.Key(0, ui.KeyTab)
	loading.Set(true)
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Loading…") {
		t.Fatal("focus not kept in the region")
	}
	tt.Key(0, ui.KeyEscape)
	if p.cancels != 0 {
		t.Fatal("Escape canceled without a cancel action")
	}
}

func TestLoadingOverlaySnapshot(t *testing.T) {
	snapshot(t, "loading_overlay", 420, 220, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			LoadingOverlay(true, LoadingOverlayOptions{Cancel: "Cancel"}, func() {
				ui.Column().Style(s.Padding(16), s.Gap(8), s.Align(s.Start), s.Background(core.Tokens().Surface), s.Radius(4)).Children(func() {
					ui.Text("Quarterly report")
					ui.Text("Revenue, churn and pipeline for Q3.")
					input.Button("Export", func() {}, input.ButtonOptions{})
				})
			})
		})
	})
}
