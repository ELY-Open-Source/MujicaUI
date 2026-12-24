package input

import (
	"runtime"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestInputsObeyDisabledAncestor(t *testing.T) {
	text, area, num, cur := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(5.0), ui.NewSignal(0)
	off, events := ui.NewSignal(false), 0
	event := func() { events++ }
	tt := open(t, 400, 500, func() {
		ui.Column().Style(s.Gap(8)).Disabled(off).Children(func() {
			field, _ := TextInput(text, TextInputOptions{Label: "Text", OnSubmit: event})
			field.OnChange(event)
			field, _ = TextArea(area, TextAreaOptions{Label: "Area", SubmitKey: ui.KeyEnter, OnSubmit: event})
			field.OnChange(event)
			field, _ = NumberInput(num, NumberInputOptions{Label: "Num"})
			field.OnChange(event)
			SearchInput(ui.NewSignal("a"), SearchInputOptions{Label: "Find", Find: true, Matches: fixed(3), Current: cur, OnMove: event})
		})
	})
	next := func() {
		if runtime.GOOS == "darwin" {
			tt.Key(ui.Cmd, ui.KeyG)
		} else {
			tt.Key(0, ui.KeyF3)
		}
	}
	for _, name := range []string{"Text", "Area", "Num"} {
		must(t, tt.Click(name))
		if !tt.Focused(name) {
			t.Fatalf("%s not focused", name)
		}
		events = 0
		off.Set(true)
		tt.Type("x")
		keys(tt, ui.KeyEnter, ui.KeyUp)
		next()
		if events != 0 {
			t.Errorf("%s: %d events under a disabled ancestor", name, events)
		}
		off.Set(false)
		tt.Frame()
	}
	if text.Peek() != "" || area.Peek() != "" || num.Peek() != 5 || cur.Peek() != 0 {
		t.Fatalf("values changed: %q %q %v current %d", text.Peek(), area.Peek(), num.Peek(), cur.Peek())
	}
}

// buttonLabelInk counts pixels in the label's box that differ from its first pixel.
func buttonLabelInk(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	bg := img.RGBAAt(int(r.X), int(r.Y))
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if img.RGBAAt(x, y) != bg {
				n++
			}
		}
	}
	return n
}

func TestButtonLoadingKeepsLabelAndWidth(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Default, theme.Comfortable} {
		for _, icon := range []*ui.SVG{nil, icons.Must("check")} {
			loading := ui.NewSignal(false)
			var b ui.Element
			tt := snaptest.Open(t, 300, 200, core.Settings{Density: d}, ui.TesterOptions{ReduceMotion: true}, func() {
				ui.Row().Children(func() { b = Button("Save", func() {}, ButtonOptions{Icon: fixed(icon), Loading: loading.Get}) })
			})
			before := b.Bounds().W
			loading.Set(true)
			tt.Frame()
			if w := b.Bounds().W; before == 0 || w != before {
				t.Errorf("%v icon %v: width %v -> %v", d, icon != nil, before, w)
			}
			// The spinner sits beside the label, never over it, and the label has ink.
			sp, spins := tt.Find("Loading")
			lb, labeled := tt.Find("Save")
			if !spins || !labeled || sp.X+sp.W > lb.X || buttonLabelInk(tt, lb) == 0 {
				t.Errorf("%v icon %v: label hidden while loading (spinner %v, label %v)", d, icon != nil, sp, lb)
			}
		}
	}
}

func numberInputStepTester(t *testing.T, v *ui.Signal[float64], opts NumberInputOptions) *ui.Tester {
	t.Helper()
	tt := open(t, 400, 200, func() { NumberInput(v, opts) })
	tt.Key(0, ui.KeyTab)
	return tt
}

func TestNumberInputStepGrid(t *testing.T) {
	for _, stepper := range []bool{false, true} {
		v := ui.NewSignal(0.2)
		tt := numberInputStepTester(t, v, NumberInputOptions{Min: 0, Max: 0.29999999, Step: 0.1, StepperOnly: stepper})
		tt.Key(0, ui.KeyUp)
		if v.Peek() != 0.2 {
			t.Errorf("stepper %v: Up past Max 0.29999999 gave %v", stepper, v.Peek())
		}
		v = ui.NewSignal(0.0)
		tt = numberInputStepTester(t, v, NumberInputOptions{Min: -1, Max: 1, Step: 1e-10, StepperOnly: stepper})
		tt.Key(0, ui.KeyUp)
		if v.Peek() != 1e-10 {
			t.Errorf("stepper %v: Up by 1e-10 from 0 gave %v", stepper, v.Peek())
		}
	}
	v := ui.NewSignal(0.0)
	tt := numberInputStepTester(t, v, NumberInputOptions{Min: 0, Max: 10, Step: 3, StepperOnly: true})
	var got []float64
	for _, k := range []ui.Key{ui.KeyUp, ui.KeyEnd, ui.KeyDown, ui.KeyHome, ui.KeyDown} {
		tt.Key(0, k)
		got = append(got, v.Peek())
	}
	want := []float64{3, 10, 9, 0, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("stepper [0,10] by 3: got %v, want %v", got, want)
		}
	}
}

// radioSameName prints the same for every value, as fmt keys would see it.
type radioSameName struct{ id int }

func (radioSameName) String() string { return "same" }

func TestRadioGroupKeysByEquality(t *testing.T) {
	one, two := RadioItem[radioSameName]{Value: radioSameName{1}, Label: "One"}, RadioItem[radioSameName]{Value: radioSameName{2}, Label: "Two"}
	v, items := ui.NewSignal(radioSameName{0}), ui.NewSignalFunc([]RadioItem[radioSameName]{one, two}, nil)
	tt := open(t, 300, 200, func() { RadioGroup(v, items, RadioGroupOptions{}) })
	must(t, tt.Click("Two"))
	if v.Peek().id != 2 {
		t.Fatalf("click chose %v", v.Peek().id)
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek().id != 1 {
		t.Fatalf("Up chose %v", v.Peek().id)
	}
	items.Set([]RadioItem[radioSameName]{two, one})
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if v.Peek().id != 1 || !tt.Focused("One") {
		t.Fatalf("after reorder chose %v, One focused %v", v.Peek().id, tt.Focused("One"))
	}
}

func TestNumberInputStepExactBounds(t *testing.T) {
	for _, stepper := range []bool{false, true} {
		v := ui.NewSignal(1e12)
		tt := numberInputStepTester(t, v, NumberInputOptions{Min: 0, Max: 2e12, Step: 1, StepperOnly: stepper})
		tt.Key(0, ui.KeyUp)
		if v.Peek() != 1e12+1 {
			t.Errorf("stepper %v: Up from 1e12 by 1 gave %.0f", stepper, v.Peek())
		}
		keys(tt, ui.KeyDown, ui.KeyDown)
		if v.Peek() != 1e12-1 {
			t.Errorf("stepper %v: two Downs gave %.0f", stepper, v.Peek())
		}
		v = ui.NewSignal(0.2)
		tt = numberInputStepTester(t, v, NumberInputOptions{Min: 0, Max: 0.29999999995, Step: 0.1, StepperOnly: stepper})
		tt.Key(0, ui.KeyUp)
		if v.Peek() != 0.2 {
			t.Errorf("stepper %v: Up past Max 0.29999999995 gave %v", stepper, v.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		if stepper && v.Peek() != 0.2 {
			t.Errorf("End went to %v, past the largest value at precision 1", v.Peek())
		}
	}
}
