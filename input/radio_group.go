package input

import (
	"log/slog"
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RadioItem is one choice of a RadioGroup; Value is its stable identity.
type RadioItem[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// RadioGroupOptions configure a RadioGroup.
type RadioGroupOptions struct {
	// Horizontal lays the choices in a row; the default is a column.
	Horizontal bool
	// Label names the group for assistive technology.
	Label string
}

// RadioGroup chooses one item's Value into value; arrows move the choice.
func RadioGroup[T comparable, V ui.ListValue[RadioItem[T]]](value *ui.Signal[T], items V, opts RadioGroupOptions) ui.Element {
	if value == nil {
		panic("mujica: RadioGroup needs a value")
	}
	read := core.List[RadioItem[T]](items)
	if fixed, ok := any(items).([]RadioItem[T]); read == nil || ok && len(fixed) == 0 {
		panic("mujica: RadioGroup needs items")
	}
	list := func() []RadioItem[T] {
		all := read()
		for i, it := range all {
			// core.Unique refuses what Go cannot compare.
			if reflect.ValueOf(it.Value).Comparable() && slices.ContainsFunc(all[:i], func(o RadioItem[T]) bool { return o.Value == it.Value }) {
				panic("mujica: RadioGroup has a duplicate value")
			}
		}
		return all
	}
	of := choicesByValue(list, func(it RadioItem[T]) T { return it.Value }, titled("RadioGroup", opts.Label))
	var root ui.Element
	root = ui.RadioGroup(func() {
		ui.For(func() []T {
			of.Get()
			values := []T{}
			for _, it := range read() {
				values = append(values, it.Value)
			}
			return values
		}, func(v T) T { return v }, func(v T) {
			radioGroupItem(value, v, func() RadioItem[T] { return of.Get()[v] }).OnChange(func() {
				slog.Debug("mujica: radio_group choose", "label", of.Peek()[v].Label)
				root.SetChanged()
			})
		})
	}).Label(opts.Label).Style(s.Gap(0))
	if opts.Horizontal {
		root.Style(s.Direction(s.Horizontal), s.Gap(core.Density().Unit()*6))
	}
	return root
}

// radioGroupItem is the radio that chooses v.
func radioGroupItem[T comparable](value *ui.Signal[T], v T, it func() RadioItem[T]) ui.Element {
	k, d, label := core.Tokens(), core.Density(), func() string { return it().Label }
	on := ui.NewMemo(func() bool { return value.Get() == v })
	row := ui.RadioBase(value, v).Disabled(func() bool { return it().Disabled }).Label(label).Group().FocusRing(false)
	row.Style(s.Gap(d.Unit()*2), s.MinHeight(d.ControlHeight()))
	return row.Children(func() {
		plain, filled := checkboxColors(k)
		dot := ui.Box().Style(s.Size(checkboxSize), s.NoShrink(true), s.Radius(checkboxSize/2), s.BorderWidth(theme.BorderWidth),
			plain, s.When(on, filled), core.ColorFade)
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if on.Peek() {
				size := r.W * 0.375
				p.Fill(ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, k.OnAccent, size/2)
			}
			if row.FocusVisible() {
				p.FocusRing(r, checkboxSize/2)
			}
		})
		ui.Effect(func() {
			on.Get()
			row.FocusVisible()
			dot.Repaint()
		})
		ui.Text(label)
	})
}
