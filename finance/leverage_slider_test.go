package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type leverageProbe struct {
	value    *ui.Signal[float64]
	applied  int
	opts     LeverageSliderOptions
	disabled bool
}

func (p *leverageProbe) tester(t *testing.T, density theme.Density) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, 420, 200, core.Settings{Density: density}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			LeverageSlider(p.value, p.opts).Disabled(p.disabled).OnChange(func() { p.applied++ })
		})
	})
}

func TestLeverageSliderAppliesOnlyOnConfirm(t *testing.T) {
	p := &leverageProbe{value: ui.NewSignal(5.0), opts: LeverageSliderOptions{Warning: 10, Danger: 50}}
	tt := p.tester(t, theme.Default)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Leverage") {
		t.Fatal("slider not focusable")
	}
	tt.Key(0, ui.KeyRight)
	if p.value.Peek() != 5 || !tt.HasText("10×") || !tt.HasText("High risk") {
		t.Fatalf("draft: value %v texts %q", p.value.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("Very high risk") {
		t.Fatalf("danger zone: %q", tt.Texts())
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if p.value.Peek() != 100 || p.applied != 1 {
		t.Fatalf("apply: %v %d", p.value.Peek(), p.applied)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if p.value.Peek() != 100 || !tt.HasText("1×") {
		t.Fatalf("home moved value: %v", p.value.Peek())
	}
	p.value.Set(3)
	tt.Frame()
	if !tt.HasText("3×") || tt.HasText("High risk") || p.applied != 1 {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
}

func TestLeverageSliderPointerAndHitArea(t *testing.T) {
	p := &leverageProbe{value: ui.NewSignal(1.0), opts: LeverageSliderOptions{Levels: []float64{1, 2, 3}}}
	tt := p.tester(t, theme.Compact)
	// The track is at least 28 DIPs tall, even Compact.
	tt.ClickAt(ui.Point{X: 10 + 400 - 10, Y: 70})
	if !tt.HasText("3×") {
		t.Fatalf("pointer: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 30, Y: 70})
	if !tt.HasText("1×") || p.applied != 0 {
		t.Fatalf("pointer back: %q", tt.Texts())
	}
}

func TestLeverageSliderDisabledAndBadValue(t *testing.T) {
	p := &leverageProbe{value: ui.NewSignal(2.0), disabled: true}
	tt := p.tester(t, theme.Default)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	_ = tt.Click("Apply")
	if p.value.Peek() != 2 || tt.HasText("3×") || !tt.HasText("2×") {
		t.Fatal("disabled slider moved")
	}
	marketsPanic(t, func() { LeverageSlider(ui.NewSignal(4.0), LeverageSliderOptions{}) })
}

func TestLeverageSliderSnapshot(t *testing.T) {
	v := ui.NewSignal(20.0)
	snapshot(t, "leverage_slider", 360, 160, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			LeverageSlider(v, LeverageSliderOptions{Warning: 10, Danger: 50})
		})
	})
}

func TestLeverageSliderApplyKeepsFocus(t *testing.T) {
	p := &leverageProbe{value: ui.NewSignal(5.0)}
	tt := p.tester(t, theme.Default)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyTab) // Apply
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if p.value.Peek() != 10 || p.applied != 1 || !tt.Focused("Apply") {
		t.Fatalf("Apply dropped the focus: value %v applied %d", p.value.Peek(), p.applied)
	}
	if info, ok := tt.AccessNamed("Apply"); !ok || !info.Disabled {
		t.Fatalf("Apply does not read as off: %+v", info)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Leverage") {
		t.Fatal("Shift+Tab did not go back to the slider")
	}
}
