package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ToggleItem is one button of a ToggleGroup; Value is unique in it.
type ToggleItem[T comparable] struct {
	Value T
	Label string
	Icon  *ui.SVG
	// Name names an icon-only item for assistive technology.
	Name     string
	Disabled bool
}

// ToggleGroupOptions configure a ToggleGroup; all are read once.
type ToggleGroupOptions struct {
	// Multiple lets several items be pressed at once.
	Multiple bool
	// AllowEmpty lets the user release the last pressed item.
	AllowEmpty bool
	Vertical   bool
	// Label names the group for assistive technology.
	Label string
}

// ToggleGroup is a joined row of toggles choosing one item of value, or several with Multiple.
func ToggleGroup[T comparable, V ui.ListValue[ToggleItem[T]]](value *ui.Signal[[]T], items V, opts ToggleGroupOptions) ui.Element {
	name := titled("ToggleGroup", opts.Label)
	if value == nil {
		panic(name + " requires non-nil value signal")
	}
	list := core.List[ToggleItem[T]](items)
	if list == nil {
		panic(fmt.Sprintf("mujica: ToggleGroup %q requires non-nil items", opts.Label))
	}
	ui.Effect(func() {
		if len(value.Get()) > 1 && !opts.Multiple {
			panic("mujica: single ToggleGroup holds more than one value")
		}
	})
	k, d := core.Tokens(), core.Density()
	orient, dir := ui.Horizontal, s.Horizontal
	if opts.Vertical {
		orient, dir = ui.Vertical, s.Vertical
	}
	root := ui.Row().Style(s.Direction(dir), s.NoShrink(true), s.AlignSelf(s.Start), s.Align(s.Stretch), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Background(k.Surface)).
		Dividers(s.Rule{Width: theme.BorderWidth, Color: k.ControlBorder}).Role(ui.RoleGroup).FocusGroup(orient)
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	look := s.Of(s.MinHeight(d.ControlHeight()-2), s.MinWidth(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), toggleStates(k))
	pick := func(v T) {
		if toggleGroupPick(value, v, opts) {
			slog.Debug("mujica: toggle group changed", "label", opts.Label, "value", value.Peek())
			root.SetChanged()
		}
	}
	return root.Children(func() {
		toggleItems(value, list, name, pick, func(b ui.Element, on func() bool, it func() ToggleItem[T]) {
			b.Style(look)
			toggleMark(b, on)
			// The item has no rounded corners of its own.
			b.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
				if b.FocusVisible() {
					p.FocusRing(r, theme.ControlRadius)
				}
			})
			b.Children(func() {
				iconOf(func() *ui.SVG { return it().Icon }, 16)
				toggleText(func() string { return it().Label })
			})
		})
	})
}

// toggleItems makes a toggle for each item, by value so that the focus stays with the item; look fills it.
func toggleItems[T comparable](value *ui.Signal[[]T], list func() []ToggleItem[T], name string, pick func(v T), look func(b ui.Element, on func() bool, it func() ToggleItem[T])) {
	of := choicesByValue(list, func(it ToggleItem[T]) T { return it.Value }, name)
	ui.For(func() []T {
		of.Get()
		values := []T{}
		for _, it := range list() {
			values = append(values, it.Value)
		}
		return values
	}, func(v T) T { return v }, func(v T) {
		it := func() ToggleItem[T] { return of.Get()[v] }
		on := func() bool { return slices.Contains(value.Get(), v) }
		b := ui.ButtonBase().Role(ui.RoleToggleButton).Checked(on).Disabled(func() bool { return it().Disabled }).OnClick(func() { pick(v) })
		b.Label(func() string { return cmp.Or(it().Name, it().Label) })
		look(b, on, it)
	})
}

func toggleText(text func() string) {
	ui.Show(func() bool { return text() != "" }, func() { ui.Text(text).Style(s.SingleLine(true)) })
}

// toggleGroupPick presses or releases v by the group's rules and reports a change.
func toggleGroupPick[T comparable](value *ui.Signal[[]T], v T, opts ToggleGroupOptions) bool {
	now := slices.Clone(value.Peek())
	switch i := slices.Index(now, v); {
	case i < 0 && opts.Multiple:
		value.Set(append(now, v))
	case i < 0:
		value.Set([]T{v})
	case len(now) == 1 && !opts.AllowEmpty:
		return false
	default:
		value.Set(slices.Delete(now, i, i+1))
	}
	return true
}
