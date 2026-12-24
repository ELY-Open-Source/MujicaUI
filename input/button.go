package input

import (
	"fmt"
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ButtonVariant is a button's emphasis. The zero value is Primary.
type ButtonVariant int

const (
	Primary ButtonVariant = iota
	Secondary
	Outline
	Ghost
	Danger
)

// ButtonOptions configure a Button.
type ButtonOptions struct {
	// Variant follows; nil is Primary.
	Variant func() ButtonVariant
	// Icon follows and goes before the label; nil shows none.
	Icon func() *ui.SVG
	// Loading follows: it shows a spinner, keeps the size and blocks clicks.
	Loading func() bool
	// Label names an icon-only button for assistive technology; required without a label.
	Label string
}

// buttonSpinnerSize is the leading icon slot, which the spinner takes while loading.
const buttonSpinnerSize float32 = 16

// Button is a push button; a click, Enter or Space runs onClick.
func Button[L ui.StringValue](label L, onClick func(), opts ButtonOptions) ui.Element {
	fixed := reflect.TypeOf(label).Kind() == reflect.String
	if core.IsNil(label) || fixed && core.Str(label)() == "" && opts.Label == "" {
		panic("mujica: Button without a label needs Label to name it")
	}
	text := core.Str(label)
	name := func() string {
		if opts.Label != "" {
			return opts.Label
		}
		return text()
	}
	if onClick == nil {
		panic(fmt.Sprintf("mujica: Button %q requires non-nil onClick", ui.Untrack(name)))
	}
	icon, loading := optional(opts.Icon), optional(opts.Loading)
	variant := ui.NewMemo(func() ButtonVariant {
		v := optional(opts.Variant)()
		if v < Primary || v > Danger {
			panic(fmt.Sprintf("mujica: Button %q invalid Variant %d", name(), v))
		}
		return v
	})
	k, d := core.Tokens(), core.Density()
	pad, gap := d.Unit()*4, d.Unit()*2
	b := ui.ButtonBase().Busy(loading).OnClick(func() {
		if !loading() {
			onClick()
		}
	})
	if opts.Label != "" {
		b.Label(opts.Label)
	}
	b.Style(s.MinHeight(d.ControlHeight()), s.MinWidth(theme.MinHitSize), s.Gap(gap), s.Radius(theme.ControlRadius),
		s.PaddingX(func() float32 {
			if loading() && icon() == nil && text() != "" {
				// The spinner slot comes out of the padding, so the width holds.
				return pad - (buttonSpinnerSize+gap)/2
			}
			return pad
		}),
		s.Dynamic(func() s.Attr { return ButtonColors(k, variant.Get(), !loading()) }),
		// Dimmed as a disabled button, which would drop the focus.
		s.When(loading, s.Opacity(0.5)))
	return b.Children(func() {
		ui.Show(loading, func() {
			ui.DynamicOn(variant.Get, func(v ButtonVariant) {
				core.Spinner(core.SpinnerOptions{Size: buttonSpinnerSize, Color: buttonInk(k, v)}).Style(s.NoShrink(true))
			})
		}, func() { iconOf(icon, buttonSpinnerSize) })
		ui.Show(func() bool { return text() != "" }, func() { ui.Text(text).Style(s.SingleLine(true)) })
	})
}

func iconSize(size float32) s.Attr {
	return s.Of(s.Size(s.Length(size), s.Length(size)), s.NoShrink(true))
}

// buttonInk is the color of a variant's text and spinner.
func buttonInk(k theme.Tokens, v ButtonVariant) s.Color {
	switch v {
	case Secondary:
		return k.Text
	case Outline, Ghost:
		return k.AccentText
	case Danger:
		return k.OnDanger
	}
	return k.OnAccent
}

// ButtonColors is the look of a variant; without press, a press looks like hover.
func ButtonColors(k theme.Tokens, v ButtonVariant, press bool) s.Attr {
	bg, hover, pressed, border := s.Transparent, k.SurfaceHover, k.Selection, s.Transparent
	switch v {
	case Secondary:
		bg, border = k.Surface, k.ControlBorder
	case Outline:
		border = k.AccentText
	case Ghost:
	case Danger:
		black := s.RGB(0, 0, 0)
		bg, hover, pressed = k.DangerFill, k.DangerFill.Mix(black, 0.12), k.DangerFill.Mix(black, 0.25)
	default:
		bg, hover, pressed = k.Accent, k.AccentHover, k.AccentPressed
	}
	if !press {
		pressed = hover
	}
	look := []s.Attr{s.Background(bg), s.TextColor(buttonInk(k, v)), s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed))}
	if border != s.Transparent {
		look = append(look, s.BorderWidth(theme.BorderWidth), s.BorderColor(border))
	}
	return s.Of(look...)
}
