package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// InputGroupButton is a button joined to an InputGroup's border.
type InputGroupButton struct {
	// ID is unique in the group.
	ID string
	// Label is shown, or names an icon-only button for assistive technology.
	Label string
	Icon  *ui.SVG
	// IconOnly hides Label on screen; Icon is then required.
	IconOnly bool
	// Leading puts the button before the input.
	Leading bool
	// Disabled follows.
	Disabled func() bool
}

// InputGroupOptions configure an InputGroup.
type InputGroupOptions struct {
	// Prefix and Suffix are fixed text beside the input, such as "https://".
	Prefix, Suffix string
	Buttons        []InputGroupButton
	Placeholder    string
	// Label names the input when it is not inside a FormField.
	Label string
	// ReadOnly follows and shows the value as selectable text that cannot change.
	ReadOnly func() bool
	// Invalid follows and draws the border in the danger color.
	Invalid func() bool
	// OnAction gets the ID of a button clicked.
	OnAction func(id string)
	// OnSubmit runs on Enter in the input.
	OnSubmit func()
}

// InputGroup joins an input, fixed text and buttons, each its own Tab stop, in one border; in is the input inside root.
func InputGroup(value *ui.Signal[string], opts InputGroupOptions) (root, in ui.Element) {
	name := titled("InputGroup", opts.Label)
	if value == nil {
		panic(name + " requires non-nil value signal")
	}
	for _, b := range opts.Buttons {
		if b.IconOnly && b.Icon == nil {
			panic("mujica: InputGroupButton IconOnly needs an Icon")
		}
		if b.Label == "" {
			panic("mujica: InputGroupButton needs a Label")
		}
	}
	core.Unique(opts.Buttons, func(b InputGroupButton) string { return b.ID }, name)
	k, d := core.Tokens(), core.Density()
	readOnly, invalid := optional(opts.ReadOnly), optional(opts.Invalid)
	var parts []func(edge s.Attr) ui.Element
	buttons := func(leading bool) {
		for _, b := range opts.Buttons {
			if b.Leading == leading {
				parts = append(parts, func(edge s.Attr) ui.Element { return inputGroupButton(b, opts.OnAction).Style(edge) })
			}
		}
	}
	addon := func(text string) {
		if text != "" {
			parts = append(parts, func(edge s.Attr) ui.Element {
				return ui.Row().Style(s.Padding(0, d.Unit()*3), s.Background(k.Background), s.NoShrink(true), edge).Children(func() {
					ui.Text(text).Style(s.TextColor(k.TextMuted), s.SingleLine(true))
				})
			})
		}
	}
	buttons(true)
	addon(opts.Prefix)
	parts = append(parts, func(edge s.Attr) ui.Element {
		box := ui.Row().Style(s.Grow(1), s.MinWidth(d.Unit()*12), s.Padding(0, d.Unit()*3), edge)
		return box.OnClick(func() { in.Focus() }).Children(func() {
			ed := ui.TextInputBase(value).ReadOnly(readOnly).OnChange(func() { root.SetChanged() }).OnSubmit(func() {
				if opts.OnSubmit != nil && !readOnly() {
					opts.OnSubmit()
				}
			}).Placeholder(func() string {
				if readOnly() {
					return ""
				}
				return opts.Placeholder
			})
			in = ed.FocusRing(false).Style(textInputRoom(0))
			if opts.Label != "" {
				in.Label(opts.Label)
			}
		})
	})
	addon(opts.Suffix)
	buttons(false)

	root = ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Align(s.Stretch), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth), s.Padding(theme.BorderWidth), s.Background(k.Surface))
	root.Children(func() {
		for i, part := range parts {
			part(inputGroupEdge(i == 0, i == len(parts)-1, k))
		}
	})
	root.Style(s.Dynamic(func() s.Attr {
		switch {
		case invalid():
			return s.BorderColor(k.Danger)
		case in.Focused():
			return s.BorderColor(k.Focus)
		}
		now := core.Resolved()
		return s.Of(s.BorderColor(k.ControlBorder), s.Hover(s.BorderColor(now.ControlBorder.Mix(now.Text, 0.25))))
	}))
	textInputRing(root, in.Focused)
	return root, in
}

// inputGroupEdge rounds a segment's outer corners and parts it from the one before.
func inputGroupEdge(first, last bool, k theme.Tokens) s.Attr {
	r := theme.ControlRadius - theme.BorderWidth
	var left, right float32
	if first {
		left = r
	}
	if last {
		right = r
	}
	edge := s.Radius(left, right, right, left)
	if first {
		return edge
	}
	return s.Of(edge, s.BorderWidth(0, 0, 0, theme.BorderWidth), s.BorderColor(k.ControlBorder))
}

func inputGroupButton(b InputGroupButton, onAction func(id string)) ui.Element {
	k, d := core.Tokens(), core.Density()
	e := ui.ButtonBase().Label(b.Label).Disabled(optional(b.Disabled)).OnClick(func() {
		if onAction != nil {
			onAction(b.ID)
		}
	})
	return e.Style(s.MinHeight(theme.MinHitSize), s.MinWidth(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2), s.TextColor(k.AccentText),
		s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection))).Children(func() {
		if b.Icon != nil {
			ui.Icon(b.Icon).Style(iconSize(16))
		}
		if !b.IconOnly {
			ui.Text(b.Label).Style(s.SingleLine(true))
		}
	})
}
