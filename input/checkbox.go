package input

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CheckboxOptions configure a Checkbox.
type CheckboxOptions struct {
	// Indeterminate follows and shows the mixed mark; nil is false.
	Indeterminate func() bool
}

// checkboxSize is the box edge in DIPs.
const checkboxSize float32 = 16

// Checkbox toggles value by a click, Space or Enter.
func Checkbox[L ui.StringValue](value *ui.Signal[bool], label L, opts CheckboxOptions) ui.Element {
	if value == nil {
		panic("mujica: Checkbox needs a value")
	}
	if core.IsNil(label) {
		panic("mujica: Checkbox requires non-nil label")
	}
	name := core.Str(label)
	state := ui.NewMemo(func() ui.CheckState {
		switch {
		case opts.Indeterminate != nil && opts.Indeterminate():
			return ui.CheckMixed
		case value.Get():
			return ui.CheckOn
		}
		return ui.CheckOff
	})
	root := ui.CheckboxBase(value)
	root.OnChange(func() {
		if state.Peek() == ui.CheckMixed {
			// From mixed, a click always checks.
			value.Set(true)
		}
		slog.Debug("mujica: checkbox toggle", "label", name(), "checked", value.Peek())
	})
	return checkboxLook(root, state, label)
}

// checkboxLook gives a bare root its box and label.
func checkboxLook[L ui.StringValue](root ui.Element, state *ui.Memo[ui.CheckState], label L) ui.Element {
	k, d, name := core.Tokens(), core.Density(), core.Str(label)
	root.AccessMixed(func() bool { return state.Get() == ui.CheckMixed }).Label(label).Group().FocusRing(false)
	// The click area ends with the label.
	root.Style(s.Width(s.MaxContent), s.Gap(d.Unit()*2), s.MinHeight(d.ControlHeight()))
	return root.Children(func() {
		plain, filled := checkboxColors(k)
		box := ui.Box().Style(s.Size(checkboxSize), s.NoShrink(true), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth),
			plain, s.When(func() bool { return state.Get() != ui.CheckOff }, filled), core.ColorFade)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			switch state.Peek() {
			case ui.CheckMixed:
				p.Fill(ui.Rect{X: r.X + r.W*0.25, Y: r.Y + r.H/2 - 1, W: r.W * 0.5, H: 2}, k.OnAccent, 1)
			case ui.CheckOn:
				var path ui.Path
				path.MoveTo(r.X+r.W*0.24, r.Y+r.H*0.52)
				path.LineTo(r.X+r.W*0.42, r.Y+r.H*0.7)
				path.LineTo(r.X+r.W*0.77, r.Y+r.H*0.3)
				p.StrokePath(&path, 2, k.OnAccent)
			}
			if root.FocusVisible() {
				p.FocusRing(r, theme.ControlRadius)
			}
		})
		ui.Effect(func() {
			state.Get()
			root.FocusVisible()
			box.Repaint()
		})
		ui.Text(label).Hidden(func() bool { return name() == "" })
	})
}

// checkboxColors returns fill and edge, clear and filled.
func checkboxColors(k theme.Tokens) (plain, filled s.Attr) {
	look := func(bg, border s.Color) s.Attr { return s.Of(s.Background(bg), s.BorderColor(border)) }
	plain = s.Of(look(k.Surface, k.ControlBorder),
		s.GroupHover(look(k.SurfaceHover, k.AccentText)), s.GroupPressed(look(k.Selection, k.AccentText)))
	filled = s.Of(look(k.Accent, k.AccentText),
		s.GroupHover(look(k.AccentHover, k.Text)), s.GroupPressed(look(k.AccentPressed, k.Text)))
	return plain, filled
}

// CheckboxItem is one box of a CheckboxGroup.
type CheckboxItem struct {
	// ID is unique and stays as the label changes.
	ID    string
	Label string
	Value *ui.Signal[bool]
	// Disabled follows; nil is false.
	Disabled func() bool
}

func (it CheckboxItem) off() bool { return it.Disabled != nil && it.Disabled() }

// checkboxRow is what makes a row anew when it changes.
type checkboxRow struct {
	id    string
	value *ui.Signal[bool]
}

// CheckboxGroup shows a select-all box over items.
func CheckboxGroup[L ui.StringValue, V ui.ListValue[CheckboxItem]](label L, items V) ui.Element {
	if core.IsNil(label) {
		panic("mujica: CheckboxGroup requires non-nil label")
	}
	name, read := core.Str(label), core.List[CheckboxItem](items)
	if read == nil {
		panic(fmt.Sprintf("mujica: CheckboxGroup %q requires non-nil items", name()))
	}
	if fixed, ok := any(items).([]CheckboxItem); ok && len(fixed) == 0 {
		panic("mujica: CheckboxGroup needs items")
	}
	list := ui.NewMemoFunc(func() []CheckboxItem {
		all := read()
		for _, it := range all {
			if it.Value == nil {
				panic("mujica: CheckboxItem needs a Value")
			}
		}
		core.Unique(all, func(it CheckboxItem) string { return it.ID }, fmt.Sprintf("mujica: CheckboxGroup %q", name()))
		return all
	}, nil)
	state := ui.NewMemo(func() ui.CheckState {
		on := 0
		for _, it := range list.Get() {
			if it.Value.Get() {
				on++
			}
		}
		switch on {
		case 0:
			return ui.CheckOff
		case len(list.Get()):
			return ui.CheckOn
		}
		return ui.CheckMixed
	})
	root := ui.Column().Style(s.NoShrink(true))
	return root.Children(func() {
		head := ui.ButtonBase().Role(ui.RoleCheckBox).Checked(func() bool { return state.Get() == ui.CheckOn })
		head.Disabled(func() bool { return !slices.ContainsFunc(list.Get(), func(it CheckboxItem) bool { return !it.off() }) })
		head.OnClick(func() {
			// Select-all leaves disabled items alone.
			free := slices.DeleteFunc(slices.Clone(list.Peek()), CheckboxItem.off)
			target := slices.ContainsFunc(free, func(it CheckboxItem) bool { return !it.Value.Peek() })
			for _, it := range free {
				it.Value.Set(target)
			}
			slog.Debug("mujica: checkbox_group select_all", "label", name(), "checked", target)
			root.SetChanged()
		})
		checkboxLook(head, state, label)
		ui.Column().Style(s.PaddingLeft(checkboxSize + core.Density().Unit()*2)).Role(ui.RoleGroup).Label(label).Children(func() {
			ui.For(func() []checkboxRow {
				var rows []checkboxRow
				for _, it := range list.Get() {
					rows = append(rows, checkboxRow{it.ID, it.Value})
				}
				return rows
			}, func(r checkboxRow) string { return r.id }, func(r checkboxRow) {
				item := func() CheckboxItem {
					all := list.Get()
					return all[slices.IndexFunc(all, func(it CheckboxItem) bool { return it.ID == r.id })]
				}
				Checkbox(r.value, func() string { return item().Label }, CheckboxOptions{}).
					Disabled(func() bool { return item().off() }).
					OnChange(func() { root.SetChanged() })
			})
		})
	})
}
