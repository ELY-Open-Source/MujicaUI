package chat

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func paramSample(temp, topP *ui.Signal[float64]) []ModelParam {
	return []ModelParam{
		{Label: "Temperature", Value: temp, Min: 0, Max: 2, Step: 0.1, Default: 1},
		{Label: "Top-p", Value: topP, Min: 0, Max: 1, Step: 0.05, Default: 1},
	}
}

func TestParameterPanelAdjustAndReset(t *testing.T) {
	temp, topP, n, off := ui.NewSignal(1.0), ui.NewSignal(0.9), 0, ui.NewSignal(false)
	tt := open(t, 500, 400, func() {
		ui.Column().Style(s.Padding(16)).Disabled(off).Children(func() {
			ParameterPanel(paramSample(temp, topP)).OnChange(func() { n++ })
		})
	})
	for _, want := range []string{"1.0", "0.90", "Default 1.0", "2.0"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if temp.Peek() != 1.1 || n != 1 {
		t.Fatalf("Right: temp %v changes %d", temp.Peek(), n)
	}
	_ = tt.Click("Reset Temperature")
	if temp.Peek() != 1 {
		t.Fatalf("reset temp %v", temp.Peek())
	}
	_ = tt.Click("Reset all")
	if topP.Peek() != 1 || n != 3 {
		t.Fatalf("reset all: topP %v changes %d", topP.Peek(), n)
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if temp.Peek() != 1 {
		t.Fatal("disabled panel changed")
	}
}

func TestParameterPanelBadParam(t *testing.T) {
	v := ui.NewSignal(0.0)
	defer func() {
		if recover() == nil {
			t.Fatal("no panic for a default outside the range")
		}
	}()
	render(func() {
		ParameterPanel([]ModelParam{{Label: "x", Value: v, Min: 0, Max: 1, Step: 0.1, Default: 3}})
	})
}

func TestParameterPanelSnapshot(t *testing.T) {
	temp, topP := ui.NewSignal(0.7), ui.NewSignal(1.0)
	snapshot(t, "parameter_panel", 420, 260, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ParameterPanel(paramSample(temp, topP)) })
	})
}

func TestParameterPanelRejectsNonFiniteAndOutOfRange(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), -1, 3} {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid parameter value accepted")
				}
			}()
			render(func() {
				ParameterPanel([]ModelParam{{Label: "Temperature", Value: ui.NewSignal(v), Min: 0, Max: 2, Step: 0.1, Default: 1}})
			})
		})
	}
}

func TestParameterPanelRequiresDefaultOnStepGrid(t *testing.T) {
	v := ui.NewSignal(0.9)
	defer func() {
		if recover() == nil {
			t.Fatal("off-grid default accepted")
		}
	}()
	render(func() {
		ParameterPanel([]ModelParam{{Label: "Temperature", Value: v, Min: 0, Max: 2, Step: 0.1, Default: 0.95}})
	})
}

func TestParameterPanelRequiresValueOnStepGrid(t *testing.T) {
	v := ui.NewSignal(0.5)
	defer func() {
		if recover() == nil {
			t.Fatal("off-grid value accepted")
		}
	}()
	render(func() {
		ParameterPanel([]ModelParam{{Label: "Temperature", Value: v, Min: 0, Max: 1, Step: 0.2, Default: 0.4}})
	})
}

func TestParameterPanelFollowsOutsideSet(t *testing.T) {
	temp, n := ui.NewSignal(1.0), 0
	tt := open(t, 500, 400, func() {
		ParameterPanel(paramSample(temp, ui.NewSignal(1.0))).OnChange(func() { n++ })
	})
	temp.Set(0.5)
	tt.Frame()
	if !tt.HasText("0.5") || n != 0 {
		t.Fatalf("outside set: changes %d texts %q", n, tt.Texts())
	}
}

func TestParameterPanelResetAllReportsOnce(t *testing.T) {
	temp, topP, n := ui.NewSignal(0.5), ui.NewSignal(0.9), 0
	var seen [][2]float64
	tt := open(t, 500, 400, func() {
		ParameterPanel(paramSample(temp, topP)).OnChange(func() {
			n++
			seen = append(seen, [2]float64{temp.Peek(), topP.Peek()})
		})
	})
	if err := tt.Click("Reset all"); err != nil {
		t.Fatal(err)
	}
	if n != 1 || seen[0] != [2]float64{1, 1} {
		t.Fatalf("reset all: changes %d saw %v", n, seen)
	}
	if err := tt.Click("Reset all"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("reset of defaults reported: %d", n)
	}
}

func TestParameterPanelResetKeepsFocus(t *testing.T) {
	temp, n := ui.NewSignal(0.5), 0
	tt := open(t, 500, 400, func() {
		ParameterPanel(paramSample(temp, ui.NewSignal(1.0))).OnChange(func() { n++ })
	})
	const reset = "Reset Temperature"
	if err := tt.Focus(reset); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if temp.Peek() != 1 || n != 1 {
		t.Fatalf("reset: temp %v changes %d", temp.Peek(), n)
	}
	info, ok := tt.AccessNamed(reset)
	if !tt.Focused(reset) || !ok || !info.Disabled {
		t.Fatalf("after reset: focused %v disabled %v", tt.Focused(reset), info.Disabled)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused(reset) || n != 1 {
		t.Fatalf("second Enter: focused %v changes %d", tt.Focused(reset), n)
	}
	tt.Key(0, ui.KeyTab)
	if info, _ := tt.AccessNamed(reset); tt.Focused(reset) || !info.Disabled {
		t.Fatal("reset at default is not off after the focus left")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if tt.Focused(reset) {
		t.Fatal("Shift+Tab reached a reset that is off")
	}
}
