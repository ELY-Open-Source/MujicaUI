package input

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func numberInputTester(t *testing.T, v *ui.Signal[float64], changes *int, opts NumberInputOptions) *ui.Tester {
	t.Helper()
	return open(t, 400, 300, func() {
		root, _ := NumberInput(v, opts)
		root.OnChange(func() { *changes++ })
		Button("Elsewhere", func() {}, ButtonOptions{})
	})
}

func TestNumberInputStepsAndBounds(t *testing.T) {
	v, n := ui.NewSignal(9.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Min: 0, Max: 10, Label: "Copies"})
	must(t, tt.Click("Copies"))
	keys(tt, ui.KeyUp, ui.KeyUp)
	if v.Peek() != 10 || n != 1 {
		t.Fatalf("value %v changes %d, want 10 and 1", v.Peek(), n)
	}
	must(t, tt.Click("Decrease"))
	must(t, tt.Click("Decrease"))
	if v.Peek() != 8 || n != 3 || !tt.Focused("Copies") {
		t.Fatalf("after buttons %v changes %d focused %v", v.Peek(), n, tt.Focused("Copies"))
	}
	for range 3 {
		must(t, tt.Click("Increase"))
	}
	if v.Peek() != 10 || n != 5 {
		t.Fatalf("increase passed Max: %v changes %d", v.Peek(), n)
	}
}

func TestNumberInputTypingPrecisionAndErrors(t *testing.T) {
	v, n := ui.NewSignal(1.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Min: 0, Max: 2, Step: 0.25, Label: "Ratio"})
	must(t, tt.Click("Ratio"))
	tt.Command("selectAll")
	tt.Type("1.5")
	if v.Peek() != 1.5 || access(t, tt, "Ratio").Value != "1.5" {
		t.Fatalf("typed value %v shows %q", v.Peek(), access(t, tt, "Ratio").Value)
	}
	tt.Key(0, ui.KeyDown)
	if v.Peek() != 1.25 {
		t.Fatalf("Down from 1.5 by 0.25 gave %v", v.Peek())
	}
	n = 0
	tt.Command("selectAll")
	tt.Type("abc")
	if v.Peek() != 1.25 || !tt.HasText("Enter a number") {
		t.Fatalf("invalid text changed value to %v or showed no error: %q", v.Peek(), tt.Texts())
	}
	tt.Command("selectAll")
	tt.Type("7")
	if v.Peek() != 1.25 || !tt.HasText("Enter a number from 0.00 to 2.00") {
		t.Fatalf("out of range: value %v texts %q", v.Peek(), tt.Texts())
	}
	must(t, tt.Click("Elsewhere"))
	if v.Peek() != 1.25 || n != 0 || !tt.HasText("Enter a number from 0.00 to 2.00") {
		t.Fatalf("leaving dropped the error: value %v changes %d texts %q", v.Peek(), n, tt.Texts())
	}
}

func TestNumberInputLeavingShowsTheRoundedValue(t *testing.T) {
	v, n := ui.NewSignal(1.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Step: 0.25, Label: "Ratio"})
	must(t, tt.Click("Ratio"))
	tt.Command("selectAll")
	tt.Type("1.256")
	if got := access(t, tt, "Ratio").Value; v.Peek() != 1.26 || n != 1 || got != "1.256" {
		t.Fatalf("typing: value %v changes %d shows %q", v.Peek(), n, got)
	}
	must(t, tt.Click("Elsewhere"))
	tt.Frame()
	if got := access(t, tt, "Ratio").Value; v.Peek() != 1.26 || n != 1 || got != "1.26" {
		t.Fatalf("left: value %v changes %d shows %q", v.Peek(), n, got)
	}
}

func TestNumberInputKeepsInvalidTextAfterBlur(t *testing.T) {
	v, n := ui.NewSignal(1.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Label: "Count"})
	must(t, tt.Click("Count"))
	tt.Command("selectAll")
	tt.Type("abc")
	must(t, tt.Click("Elsewhere"))
	if !tt.HasText("Enter a number") || v.Peek() != 1 {
		t.Fatalf("after blur: value %v texts %q", v.Peek(), tt.Texts())
	}
	must(t, tt.Click("Count"))
	tt.Command("selectAll")
	tt.Command("copy")
	if tt.Clipboard() != "abc" {
		t.Fatalf("invalid text replaced by %q", tt.Clipboard())
	}
	tt.Type("4")
	if v.Peek() != 4 || tt.HasText("Enter a number") {
		t.Fatalf("correction: value %v texts %q", v.Peek(), tt.Texts())
	}
}

func TestNumberInputSyncsExternalValue(t *testing.T) {
	v, n := ui.NewSignal(1.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Label: "Level"})
	must(t, tt.Click("Level"))
	tt.Type("x")
	v.Set(9)
	tt.Frame()
	tt.Command("selectAll")
	tt.Command("copy")
	if tt.Clipboard() != "9" || tt.HasText("Enter a number") {
		t.Fatalf("focused field shows %q after the value became 9; %q", tt.Clipboard(), tt.Texts())
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 10 || n != 1 {
		t.Fatalf("Up after external change gave %v, changes %d", v.Peek(), n)
	}
}

// MyGo's own NumberInput rounds such a value and reports that as an edit.
func TestNumberInputLeavesAnOutsideValueAlone(t *testing.T) {
	for _, stepper := range []bool{false, true} {
		v, n := ui.NewSignal(1.0), 0
		tt := numberInputTester(t, v, &n, NumberInputOptions{Min: 0, Max: 10, StepperOnly: stepper, Label: "Level"})
		for _, set := range []float64{2.4, 99, -3} {
			v.Set(set)
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if v.Peek() != set || n != 0 {
				t.Fatalf("stepper %v: set to %v, it holds %v after %d reported edits", stepper, set, v.Peek(), n)
			}
		}
	}
}

func TestNumberInputShowsTheCallersAnswer(t *testing.T) {
	v := ui.NewSignal(5.0)
	tt := open(t, 400, 300, func() {
		root, _ := NumberInput(v, NumberInputOptions{Label: "Level"})
		root.OnChange(func() { v.Set(5) })
	})
	must(t, tt.Click("Level"))
	tt.Command("selectAll")
	tt.Type("7")
	tt.Frame()
	if got := access(t, tt, "Level").Value; v.Peek() != 5 || got != "5" {
		t.Fatalf("value %v shows %q", v.Peek(), got)
	}
}

func TestNumberInputRangeOnPrecisionGrid(t *testing.T) {
	v, n := ui.NewSignal(0.2), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Min: 0.11, Max: 0.29, Step: 0.1, Label: "Fine"})
	must(t, tt.Click("Fine"))
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 0.2 {
		t.Fatalf("stepping up left the range: %v", v.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if v.Peek() != 0.2 || n != 0 {
		t.Fatalf("stepping down left the range: %v changes %d", v.Peek(), n)
	}
}

func TestNumberInputDisabledWhileFocused(t *testing.T) {
	v, n, off, in := ui.NewSignal(5.0), 0, ui.NewSignal(false), ui.Element{}
	tt := open(t, 400, 300, func() {
		var root ui.Element
		root, in = NumberInput(v, NumberInputOptions{Label: "Live"})
		root.OnChange(func() { n++ }).Disabled(off)
	})
	must(t, tt.Click("Live"))
	off.Set(true)
	tt.Key(0, ui.KeyUp)
	tt.Type("7")
	tt.Frame()
	if v.Peek() != 5 || n != 0 || tt.Focused("Live") || !in.Valid() {
		t.Fatalf("disabled while focused: value %v changes %d focused %v", v.Peek(), n, tt.Focused("Live"))
	}
}

func TestNumberInputEmpty(t *testing.T) {
	v, n := ui.NewSignal(3.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{AllowEmpty: true, Label: "Limit"})
	must(t, tt.Click("Limit"))
	tt.Command("selectAll")
	tt.Key(0, ui.KeyBackspace)
	if !math.IsNaN(v.Peek()) || n != 1 {
		t.Fatalf("emptied value %v changes %d, want NaN", v.Peek(), n)
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 1 || n != 2 {
		t.Fatalf("Up from empty gave %v changes %d, want 1", v.Peek(), n)
	}
	v.Set(math.NaN())
	tt.Frame()
	if got := access(t, tt, "Limit").Value; got != "" || n != 2 {
		t.Fatalf("emptied from outside: shows %q changes %d", got, n)
	}
}

func TestNumberInputStepperOnly(t *testing.T) {
	v, n := ui.NewSignal(2.0), 0
	tt := numberInputTester(t, v, &n, NumberInputOptions{Min: 1, Max: 3, StepperOnly: true, Label: "Guests"})
	keys(tt, ui.KeyTab, ui.KeyUp, ui.KeyUp)
	if v.Peek() != 3 || n != 1 || !tt.HasText("3") {
		t.Fatalf("value %v changes %d texts %q", v.Peek(), n, tt.Texts())
	}
	tt.Key(0, ui.KeyHome)
	if v.Peek() != 1 || n != 2 {
		t.Fatalf("Home gave %v changes %d", v.Peek(), n)
	}
	v.Set(2)
	tt.Frame()
	if !tt.HasExactText("2") || n != 2 {
		t.Fatalf("set from outside: texts %q changes %d", tt.Texts(), n)
	}
	r := access(t, tt, "Guests").Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/4})
	if v.Peek() != 3 || n != 3 || !tt.Focused("Guests") {
		t.Fatalf("the upper arrow gave %v changes %d", v.Peek(), n)
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H*3/4})
	if v.Peek() != 2 || n != 4 {
		t.Fatalf("the lower arrow gave %v changes %d", v.Peek(), n)
	}
}

func TestNumberInputDisabled(t *testing.T) {
	for _, stepper := range []bool{false, true} {
		v, n := ui.NewSignal(2.0), 0
		tt := open(t, 400, 300, func() {
			root, _ := NumberInput(v, NumberInputOptions{Min: 1, Max: 3, StepperOnly: stepper, Label: "Off"})
			root.OnChange(func() { n++ }).Disabled(true)
		})
		if stepper {
			// The arrows cover it, so there is no middle to click.
			r := access(t, tt, "Off").Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/4})
		} else {
			must(t, tt.Click("Increase"))
			must(t, tt.Click("Off"))
		}
		tt.Key(0, ui.KeyUp)
		if v.Peek() != 2 || n != 0 {
			t.Fatalf("stepper %v: disabled changed to %v (%d changes)", stepper, v.Peek(), n)
		}
	}
}

func TestNumberInputBadOptionsPanic(t *testing.T) {
	for want, opts := range map[string]NumberInputOptions{
		"mujica: NumberInput Min is above Max":                        {Min: 3, Max: 1},
		"mujica: NumberInput StepperOnly needs Min < Max":             {StepperOnly: true},
		"mujica: NumberInput Step and Precision cannot be negative":   {Step: -1},
		"mujica: NumberInput has no value in range at this precision": {Min: 0.11, Max: 0.19, Precision: 1},
		"mujica: NumberInput StepperOnly cannot be empty":             {Max: 1, StepperOnly: true, AllowEmpty: true},
	} {
		panics(t, want, func() { NumberInput(ui.NewSignal(0.0), opts) })
	}
	panics(t, "mujica: NumberInput needs a value", func() { NumberInput(nil, NumberInputOptions{}) })
	panics(t, `mujica: NumberInputButton "Next" requires non-nil can and onClick`, func() { NumberInputButton("plus", "Next", nil, func() {}) })
	for _, stepper := range []bool{false, true} {
		v := ui.NewSignal(1.0)
		tt := ui.NewTester(func() {
			core.Use(nil, func() { NumberInput(v, NumberInputOptions{Max: 9, StepperOnly: stepper}) })
		}, 300, 200)
		panicsLater(t, tt, "mujica: NumberInput value is NaN without AllowEmpty", func() { v.Set(math.NaN()) })
	}
}

func TestNumberInputSnapshot(t *testing.T) {
	snapshot(t, "number_input", 420, 260, func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(260)).Children(func() {
			NumberInput(ui.NewSignal(12.0), NumberInputOptions{Min: 0, Max: 99, Label: "A"})
			NumberInput(ui.NewSignal(math.NaN()), NumberInputOptions{AllowEmpty: true, Placeholder: "No limit", Label: "B"})
			NumberInput(ui.NewSignal(7.5), NumberInputOptions{Step: 0.5, Label: "E", Error: fixed("Must be whole")})
			NumberInput(ui.NewSignal(4.0), NumberInputOptions{Min: 1, Max: 8, StepperOnly: true, Label: "S"})
		})
	})
}
