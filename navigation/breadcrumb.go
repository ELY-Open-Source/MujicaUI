package navigation

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BreadcrumbItem is one level of a Breadcrumb path; ID is unique in it.
type BreadcrumbItem struct {
	ID    string
	Label string
	Icon  *ui.SVG
}

// BreadcrumbOptions configure a Breadcrumb.
type BreadcrumbOptions struct {
	// MaxItems shown before middle items fold into a menu; zero means 4, minimum 3.
	MaxItems int
	// MaxItemWidth cuts longer labels with an ellipsis; zero means 160 DIPs.
	MaxItemWidth float32
	// Label names the path for assistive technology; empty uses the built-in name.
	Label string
}

type breadcrumbKind int

const (
	breadcrumbLink breadcrumbKind = iota
	breadcrumbCurrent
	breadcrumbFold
)

// breadcrumbPart is what one place of the row shows.
type breadcrumbPart struct {
	id   string
	kind breadcrumbKind
}

// Breadcrumb shows a path whose last item is the current one; earlier items are links handing their ID to onChoose.
func Breadcrumb[V ui.ListValue[BreadcrumbItem]](items V, onChoose func(id string), opts BreadcrumbOptions) ui.Element {
	name := titled("Breadcrumb", opts.Label)
	list := followed[BreadcrumbItem](items, name, "items", "mujica: Breadcrumb needs at least one item")
	if onChoose == nil {
		panic(name + " requires non-nil onChoose")
	}
	limit := opts.MaxItems
	if limit == 0 {
		limit = 4
	}
	if limit < 3 {
		panic("mujica: Breadcrumb MaxItems must be at least 3")
	}
	width := opts.MaxItemWidth
	if width == 0 {
		width = 160
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("breadcrumb.label")
	}
	id := func(it BreadcrumbItem) string { return it.ID }
	of := byID(list, id, name, func(it BreadcrumbItem) {
		if it.Label == "" {
			panic("mujica: BreadcrumbItem needs a Label")
		}
	})
	ids := idsOf(list, id)
	choose := func(id string) {
		slog.Debug("mujica: breadcrumb choose", "id", id, "label", of.Peek()[id].Label)
		onChoose(id)
	}
	u := core.Density().Unit()
	return ui.Row().Style(s.Gap(u), s.MinWidth(0)).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.For(func() []breadcrumbPart {
			of.Get()
			return breadcrumbParts(ids(), limit)
		}, func(p breadcrumbPart) breadcrumbPart { return p }, func(p breadcrumbPart) {
			ui.Show(func() bool { return p.kind == breadcrumbFold || slices.Index(ids(), p.id) > 0 }, breadcrumbSeparator)
			it := func() BreadcrumbItem { return of.Get()[p.id] }
			switch p.kind {
			case breadcrumbFold:
				breadcrumbMore(func() []string {
					all := ids()
					from, to := breadcrumbHidden(len(all), limit)
					return all[from:to]
				}, of, choose)
			case breadcrumbCurrent:
				ui.Row().Style(s.Gap(u), s.Padding(u, u*1.5), s.MinWidth(0), s.FontWeight(s.Semibold), s.TextColor(core.Tokens().Text)).
					Tooltip(func() string { return it().Label }).
					Label(func() string { return it().Label + ", " + core.Msg("breadcrumb.current") }).
					Children(func() { breadcrumbContent(it, width) })
			default:
				breadcrumbButton().Style(s.Shrink(1), s.MinWidth(0)).Role(ui.RoleLink).
					Tooltip(func() string { return it().Label }).Label(func() string { return it().Label }).
					OnClick(func() { choose(p.id) }).
					Children(func() { breadcrumbContent(it, width) })
			}
		})
	})
}

// breadcrumbHidden returns the folded places: those between the first and the last limit-2.
func breadcrumbHidden(n, limit int) (from, to int) {
	if n <= limit {
		return 0, 0
	}
	return 1, n - (limit - 2)
}

func breadcrumbParts(ids []string, limit int) []breadcrumbPart {
	var parts []breadcrumbPart
	from, to := breadcrumbHidden(len(ids), limit)
	for i, id := range ids {
		switch {
		case i == from && from < to:
			parts = append(parts, breadcrumbPart{kind: breadcrumbFold})
		case i > from && i < to:
		case i == len(ids)-1:
			parts = append(parts, breadcrumbPart{id, breadcrumbCurrent})
		default:
			parts = append(parts, breadcrumbPart{id, breadcrumbLink})
		}
	}
	return parts
}

// breadcrumbButton is a muted button of the path, still without content.
func breadcrumbButton() ui.Element {
	k, u := core.Tokens(), core.Density().Unit()
	return ui.ButtonBase().Style(s.Gap(u), s.Padding(u, u*1.5), s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer),
		s.TextColor(k.TextMuted), s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), core.Ease())
}

func breadcrumbContent(it func() BreadcrumbItem, width float32) {
	iconOf(func() *ui.SVG { return it().Icon }, s.Size(14, 14), s.NoShrink(true))
	ui.Text(func() string { return it().Label }).Style(s.SingleLine(true), s.MaxWidth(width), s.MinWidth(0))
}

func breadcrumbSeparator() {
	ui.Icon(icons.Must("chevron-right")).Style(s.Size(12, 12), s.NoShrink(true), s.TextColor(core.Tokens().Ornament)).Role(ui.RoleNone)
}

// breadcrumbMore is the ellipsis button listing the folded items.
func breadcrumbMore(hidden func() []string, of *ui.Memo[map[string]BreadcrumbItem], choose func(id string)) {
	k, d, open := core.Tokens(), core.Density(), ui.NewSignal(false)
	u, name := d.Unit(), core.Msg("breadcrumb.more")
	b := breadcrumbButton().Style(s.MinWidth(theme.MinHitSize), s.When(open, steady(s.Background(k.SurfaceHover), s.TextColor(k.Text)))).
		Label(name).Tooltip(name).OnClick(func() { open.Set(!open.Peek()) }).
		Children(func() { ui.Icon(icons.Must("ellipsis")).Style(s.Size(16, 16)) })
	core.OverlaySite(open)
	ui.PopoverBase(b, open, func(panel ui.Element) {
		panel.Style(core.OverlayStyle(), s.Padding(u), s.Gap(u*0.5), s.MinWidth(160), s.MaxWidth(320))
		rows := map[string]ui.Element{}
		ui.For(hidden, self, func(id string) {
			it := func() BreadcrumbItem { return of.Get()[id] }
			item := ui.ButtonBase().Role(ui.RoleLink).Label(func() string { return it().Label }).OnClick(func() {
				open.Set(false)
				choose(id)
			}).Style(s.Justify(s.Start), s.Gap(u*2), s.Padding(u*1.5, u*2), s.Radius(theme.ControlRadius),
				s.MinHeight(d.ControlHeight()-u*2), s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)), core.Ease())
			rows[id] = item
			item.Children(func() {
				iconOf(func() *ui.SVG { return it().Icon }, s.Size(14, 14), s.NoShrink(true))
				ui.Text(func() string { return it().Label }).Style(s.SingleLine(true), s.MinWidth(0))
			})
		})
		first := func() ui.Element {
			if ids := ui.Untrack(hidden); len(ids) > 0 {
				return rows[ids[0]]
			}
			return ui.Element{}
		}
		first().AutoFocus()
		keepKeys(panel, first)
	}, ui.Placement{Offset: u})
}
