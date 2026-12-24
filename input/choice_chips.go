package input

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChoiceChipsOptions configure ChoiceChips.
type ChoiceChipsOptions struct {
	// Multiple lets several chips be on; otherwise one or none. It is read once.
	Multiple bool
	// Label names the chip set for assistive technology.
	Label string
}

// ChoiceChips are wrapping filter chips toggling values in value; arrows move between them.
func ChoiceChips[T comparable, V ui.ListValue[ToggleItem[T]]](value *ui.Signal[[]T], items V, opts ChoiceChipsOptions) ui.Element {
	if value == nil {
		panic("mujica: ChoiceChips needs a value")
	}
	list := core.List[ToggleItem[T]](items)
	if list == nil {
		panic(fmt.Sprintf("mujica: ChoiceChips %q requires non-nil items", opts.Label))
	}
	ui.Effect(func() {
		if len(value.Get()) > 1 && !opts.Multiple {
			panic("mujica: single ChoiceChips holds more than one value")
		}
	})
	k, d := core.Tokens(), core.Density()
	root := ui.Row().Style(s.Wrap(true), s.Gap(d.Unit()*2)).Role(ui.RoleGroup).FocusGroup(ui.Horizontal)
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	look := s.Of(s.MinHeight(max(theme.MinHitSize, d.ControlHeight()-4)), s.MinWidth(theme.MinHitSize), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*1.5),
		s.Radius(theme.PopupRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Background(k.Surface), toggleStates(k),
		s.Checked(s.BorderColor(k.AccentText)), core.ColorFade)
	pick := func(v T) {
		toggleGroupPick(value, v, ToggleGroupOptions{Multiple: opts.Multiple, AllowEmpty: true})
		slog.Debug("mujica: choice_chips changed", "label", opts.Label, "value", value.Peek())
		root.SetChanged()
	}
	check := icons.Must("check")
	return root.Children(func() {
		toggleItems(value, list, titled("ChoiceChips", opts.Label), pick, func(b ui.Element, on func() bool, it func() ToggleItem[T]) {
			b.Style(look).Children(func() {
				iconOf(func() *ui.SVG {
					if on() {
						return check
					}
					return it().Icon
				}, 14)
				toggleText(func() string { return it().Label })
			})
		})
	})
}
