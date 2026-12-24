package input

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// NumberInputOptions configure a NumberInput. All but Error is read once.
type NumberInputOptions struct {
	// Min and Max bound the value; equal bounds (the zero value) mean no bounds.
	Min, Max float64
	// Step is what Up, Down and the buttons add; zero means 1.
	Step float64
	// Precision is the decimals kept and shown; zero takes the decimals of Step.
	Precision int
	// AllowEmpty lets the field be empty, which sets the value to NaN.
	AllowEmpty bool
	// StepperOnly shows the value with step buttons and no typing; it needs bounds.
	StepperOnly bool
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
}

// NumberInputSpec is NumberInputOptions resolved.
type NumberInputSpec struct {
	// lo and hi are the bounds on the precision grid; min and max the original ones.
	Lo, Hi, min, max, Step float64
	Decimals               int
}

func (s NumberInputSpec) format(v float64) string {
	if math.IsNaN(v) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', s.Decimals, 64)
}

// Round rounds v to the precision.
func (s NumberInputSpec) Round(v float64) float64 {
	p := math.Pow(10, float64(s.Decimals))
	return math.Round(v*p)/p + 0 // + 0 turns -0 into 0
}

// clamp rounds v to the precision, then bounds it; the bounds sit on that grid.
func (s NumberInputSpec) clamp(v float64) float64 {
	return math.Max(s.Lo, math.Min(s.Hi, s.Round(v)))
}

// StepBy moves v n grid steps from Min, exactly checked against the original bounds.
func (s NumberInputSpec) StepBy(v float64, n int) float64 {
	if math.IsNaN(v) {
		// From empty, the first step lands next to zero.
		v = s.clamp(0)
	}
	base := s.Lo
	if math.IsInf(base, 0) {
		base = 0
	}
	at := func(k float64) float64 { return s.Round(base + k*s.Step) }
	k := math.Round((v - base) / s.Step)
	// Off the grid, the nearest point in the direction is the first step.
	if n > 0 && at(k) <= v || n < 0 && at(k) >= v {
		k += float64(n)
	}
	r := at(k)
	switch {
	case r > s.max:
		r = at(k - 1)
	case r < s.min:
		r = at(k + 1)
	}
	if r > s.max || r < s.min {
		return v
	}
	return r
}

// numberInputSame reports equal values, counting NaN (empty) as equal.
func numberInputSame(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }

func NumberInputResolve(opts NumberInputOptions) NumberInputSpec {
	s := NumberInputSpec{Lo: opts.Min, Hi: opts.Max, Step: opts.Step, Decimals: opts.Precision}
	if s.Lo > s.Hi {
		panic("mujica: NumberInput Min is above Max")
	}
	if s.Step < 0 || opts.Precision < 0 {
		panic("mujica: NumberInput Step and Precision cannot be negative")
	}
	if s.Lo == s.Hi {
		if opts.StepperOnly {
			panic("mujica: NumberInput StepperOnly needs Min < Max")
		}
		s.Lo, s.Hi = math.Inf(-1), math.Inf(1)
	}
	if s.Step == 0 {
		s.Step = 1
	}
	if s.Decimals == 0 {
		if t := strconv.FormatFloat(s.Step, 'f', -1, 64); strings.Contains(t, ".") {
			s.Decimals = len(t) - strings.IndexByte(t, '.') - 1
		}
	}
	// Bounds move inward onto the precision grid, compared exactly with the originals.
	s.min, s.max = s.Lo, s.Hi
	p := math.Pow(10, float64(s.Decimals))
	if s.Lo = s.Round(s.Lo); s.Lo < s.min {
		s.Lo = s.Round(s.Lo + 1/p)
	}
	if s.Hi = s.Round(s.Hi); s.Hi > s.max {
		s.Hi = s.Round(s.Hi - 1/p)
	}
	if s.Lo > s.Hi {
		panic("mujica: NumberInput has no value in range at this precision")
	}
	return s
}

// numberInput is the value of one NumberInput and what the user did to it.
type numberInput struct {
	NumberInputSpec
	value *ui.Signal[float64]
	root  ui.Element
}

// set applies an edit of the user, on the grid.
func (n *numberInput) set(v float64) {
	if !math.IsNaN(v) {
		v = n.clamp(v)
	}
	if numberInputSame(v, n.value.Peek()) {
		return
	}
	n.value.Set(v)
	slog.Debug("mujica: number_input change", "value", v)
	n.root.SetChanged()
}

func (n *numberInput) step(by int) { n.set(n.StepBy(n.value.Peek(), by)) }

// NumberInput edits value as a number; Up and Down step it. in is the part of root that takes the keys.
func NumberInput(value *ui.Signal[float64], opts NumberInputOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: NumberInput needs a value")
	}
	if opts.StepperOnly && opts.AllowEmpty {
		panic("mujica: NumberInput StepperOnly cannot be empty")
	}
	n := &numberInput{NumberInputSpec: NumberInputResolve(opts), value: value}
	ui.Effect(func() {
		if math.IsNaN(value.Get()) && !opts.AllowEmpty {
			panic("mujica: NumberInput value is NaN without AllowEmpty")
		}
	})
	if opts.StepperOnly {
		return n.stepper(opts)
	}
	text, invalid := ui.NewSignal(n.format(value.Peek())), ui.NewSignal("")
	show := func() {
		text.Set(n.format(value.Peek()))
		invalid.Set("")
	}
	// typed is the value the text already stands for, so that typing is not reformatted.
	typed := value.Peek()
	ui.WatchFunc(value.Get, func(v, _ float64) {
		if !numberInputSame(v, typed) {
			typed = v
			show()
		}
	}, numberInputSame)
	parse := numberInputParser(n.NumberInputSpec, opts.AllowEmpty)
	step := func(by int) func() {
		return func() {
			n.step(by)
			show()
		}
	}
	problem := func() string {
		if opts.Error != nil {
			if text := opts.Error(); text != "" {
				return text
			}
		}
		return invalid.Get()
	}
	return textInputFrame(textInputLook{err: problem}, func(root, _ ui.Element) ui.Element {
		n.root = root
		ed := ui.TextInputBase(text).Placeholder(opts.Placeholder)
		ed.OnChange(func() {
			v, why := parse(text.Peek())
			invalid.Set(why)
			if why == "" {
				if !math.IsNaN(v) {
					v = n.clamp(v)
				}
				typed = v
				n.set(v)
			}
			if now := value.Peek(); why == "" && !numberInputSame(now, typed) {
				// The caller answered the edit with another value.
				typed = now
				show()
			}
		})
		in := ed.Label(opts.Label).Style(textInputRoom(12)).OnShortcut(0, ui.KeyUp, step(1)).OnShortcut(0, ui.KeyDown, step(-1))
		in.OnFocus(func(on bool) {
			if !on && invalid.Peek() == "" {
				// Leaving shows the value rounded; invalid text stays to be fixed.
				show()
			}
		})
		button := func(icon, name string, by int, can func(v float64) bool) {
			NumberInputButton(icon, name, func() bool { return math.IsNaN(value.Get()) || can(value.Get()) }, func() {
				step(by)()
				in.Focus()
			})
		}
		button("minus", core.Msg("number_input.decrease"), -1, func(v float64) bool { return v > n.Lo })
		button("plus", core.Msg("number_input.increase"), 1, func(v float64) bool { return v < n.Hi })
		return in
	})
}

// numberInputParser reads typed text and says why it is invalid, if it is.
func numberInputParser(n NumberInputSpec, allowEmpty bool) func(text string) (float64, string) {
	invalid := core.Msg("number_input.invalid")
	outside := fmt.Sprintf(core.Msg("number_input.range"), n.format(n.Lo), n.format(n.Hi))
	return func(text string) (float64, string) {
		t := strings.TrimSpace(text)
		if t == "" && allowEmpty {
			return math.NaN(), ""
		}
		v, err := strconv.ParseFloat(t, 64)
		switch {
		case err != nil || math.IsNaN(v) || math.IsInf(v, 0):
			return 0, invalid
		case v < n.Lo || v > n.Hi:
			return 0, outside
		}
		return v, ""
	}
}

// NumberInputButton builds a pointer-only step button, off while can is false; Up and Down are its keys.
func NumberInputButton(icon, name string, can func() bool, onClick func()) ui.Element {
	if can == nil || onClick == nil {
		panic(fmt.Sprintf("mujica: NumberInputButton %q requires non-nil can and onClick", name))
	}
	k := core.Tokens()
	return ui.Box().Role(ui.RoleButton).Label(name).Disabled(func() bool { return !can() }).OnClick(onClick).
		Style(fieldButton(k), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text))).
		Children(func() { ui.Icon(icons.Must(icon)).Style(s.Size(14, 14)) })
}

// stepper shows the value beside up and down arrows; the part with the arrows takes the keys.
func (n *numberInput) stepper(opts NumberInputOptions) (root, in ui.Element) {
	k, d := core.Tokens(), core.Density()
	problem := optional(opts.Error)
	wrong, shown := func() bool { return problem() != "" }, func() string { return n.format(n.value.Get()) }
	root = ui.Column().Style(s.Gap(d.Unit()), s.NoShrink(true))
	n.root = root
	root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.MinHeight(d.ControlHeight())).Children(func() {
			ui.Text(shown).Style(s.FontFeatures("tnum"), s.MinWidth(d.Unit()*8), s.TextAlign(s.End))
			in = ui.Column().Focusable().Role(ui.RoleStepper).Label(opts.Label).Description(shown).Error(problem)
			in.Style(s.NoShrink(true), s.Width(d.Unit()*6), s.Radius(theme.ControlRadius), s.Overflow(s.Clip), s.Background(k.Surface),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.When(wrong, s.BorderColor(k.Danger)))
			in.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				switch ev.Key {
				case ui.KeyUp, ui.KeyRight:
					n.step(1)
				case ui.KeyDown, ui.KeyLeft:
					n.step(-1)
				case ui.KeyHome:
					n.set(n.Lo)
				case ui.KeyEnd:
					n.set(n.Hi)
				default:
					return false
				}
				return true
			})
			in.Children(func() {
				arrow := func(icon string, by int, can func() bool) ui.Element {
					return numberInputArrow(icon, can, func() {
						n.step(by)
						in.Focus()
					})
				}
				arrow("chevron-up", 1, func() bool { return n.value.Get() < n.Hi })
				arrow("chevron-down", -1, func() bool { return n.value.Get() > n.Lo }).
					Style(s.BorderWidth(theme.BorderWidth, 0, 0, 0), s.BorderColor(k.Border))
			})
		})
		ui.Show(wrong, func() {
			ui.Text(problem).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	})
	return root, in
}

// numberInputArrow builds one half of the stepper.
func numberInputArrow(icon string, can func() bool, onClick func()) ui.Element {
	k := core.Tokens()
	h := core.Density().ControlHeight()/2 - theme.BorderWidth
	return ui.Box().Role(ui.RoleNone).Disabled(func() bool { return !can() }).OnClick(onClick).
		Style(s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(k.TextMuted),
			s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text))).
		Children(func() { ui.Icon(icons.Must(icon)).Style(s.Size(12, 12)) })
}
