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

// ButtonGroupItem is one button of a ButtonGroup. Give Label, Icon or both; icon-only needs Name.
type ButtonGroupItem struct {
	// ID is unique in the group.
	ID    string
	Label string
	Icon  *ui.SVG
	// Name names an icon-only item for assistive technology.
	Name     string
	Disabled bool
}

// ButtonGroupOptions configure a ButtonGroup.
type ButtonGroupOptions struct {
	Vertical bool
	// Label names the group for assistive technology.
	Label string
}

// ButtonGroup joins buttons in one bordered strip; arrows move between them, and onClick gets the ID of the one clicked.
func ButtonGroup[V ui.ListValue[ButtonGroupItem]](items V, onClick func(id string), opts ButtonGroupOptions) ui.Element {
	name := titled("ButtonGroup", opts.Label)
	list := core.List[ButtonGroupItem](items)
	if list == nil || len(ui.Untrack(list)) == 0 {
		panic("mujica: ButtonGroup needs items")
	}
	if onClick == nil {
		panic(fmt.Sprintf("mujica: ButtonGroup %q requires non-nil onClick", opts.Label))
	}
	of := byID(list, func(it ButtonGroupItem) string { return it.ID }, name, func(it ButtonGroupItem) {
		if it.Label == "" && it.Icon == nil {
			panic("mujica: ButtonGroupItem needs a Label or an Icon")
		}
		if it.Label == "" && it.Name == "" {
			panic("mujica: icon-only ButtonGroupItem needs a Name")
		}
	})
	ids := func() []string {
		var out []string
		for _, it := range list() {
			out = append(out, it.ID)
		}
		return out
	}
	k, d := core.Tokens(), core.Density()
	orient, dir := ui.Horizontal, s.Horizontal
	if opts.Vertical {
		orient, dir = ui.Vertical, s.Vertical
	}
	look := s.Of(s.MinHeight(d.ControlHeight()), s.MinWidth(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*2),
		s.TextColor(k.Text), s.Background(k.Surface), s.BorderColor(k.ControlBorder),
		s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.Selection)), core.ColorFade)
	g := ui.Row().Style(s.Direction(dir), s.Align(s.Stretch), s.NoShrink(true)).FocusGroup(orient).Role(ui.RoleToolbar).Label(opts.Label)
	return g.Children(func() {
		ui.For(ids, func(id string) string { return id }, func(id string) {
			it := func() ButtonGroupItem { return of.Get()[id] }
			b := ui.ButtonBase().Disabled(func() bool { return it().Disabled }).OnClick(func() {
				slog.Debug("mujica: button_group click", "item", id)
				onClick(id)
			})
			b.Label(func() string {
				if n := it().Name; n != "" {
					return n
				}
				return it().Label
			})
			b.Style(look, s.Dynamic(func() s.Attr {
				all := ids()
				i := slices.Index(all, id)
				return buttonGroupEdges(i == 0, i == len(all)-1, opts.Vertical)
			}))
			b.Children(func() {
				iconOf(func() *ui.SVG { return it().Icon }, 16)
				ui.Show(func() bool { return it().Label != "" }, func() {
					ui.Text(func() string { return it().Label }).Style(s.SingleLine(true))
				})
			})
		})
	})
}

// buttonGroupEdges rounds only the outer corners and draws each shared edge once: items after the first skip the leading one.
func buttonGroupEdges(first, last, vertical bool) s.Attr {
	var tl, tr, br, bl float32
	r, w := theme.ControlRadius, theme.BorderWidth
	if first {
		tl = r
		if vertical {
			tr = r
		} else {
			bl = r
		}
	}
	if last {
		br = r
		if vertical {
			bl = r
		} else {
			tr = r
		}
	}
	width := s.BorderWidth(w)
	switch {
	case first:
	case vertical:
		width = s.BorderWidth(0, w, w, w)
	default:
		width = s.BorderWidth(w, w, w, 0)
	}
	return s.Of(s.Radius(tl, tr, br, bl), width)
}
