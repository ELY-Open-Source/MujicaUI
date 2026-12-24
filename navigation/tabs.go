package navigation

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Tab is one tab of Tabs; ID is unique in them.
type Tab struct {
	ID string
	// Label is required; it names the tab and its panel.
	Label    string
	Icon     *ui.SVG
	Disabled bool
	// Panel builds the tab's content as it is chosen, and is read then; nil shows none.
	Panel func()
}

// TabsOptions configure Tabs.
type TabsOptions struct {
	// Vertical stacks the tabs at the start with the panel beside them.
	Vertical bool
	// Label names the tab list for assistive technology.
	Label string
}

// Tabs shows tabs choosing an ID into selected and the chosen tab's panel. Disabled tabs are skipped by the arrows.
func Tabs[V ui.ListValue[Tab]](selected *ui.Signal[string], tabs V, opts TabsOptions) ui.Element {
	name := titled("Tabs", opts.Label)
	if selected == nil {
		panic(name + " requires non-nil selected signal")
	}
	list := followed[Tab](tabs, name, "tabs", "mujica: Tabs needs at least one tab")
	id := func(t Tab) string { return t.ID }
	of := byID(list, id, name, func(t Tab) {
		if t.Label == "" {
			panic(tabUnnamed)
		}
	})
	ids := idsOf(list, id)
	at := choicePlace(selected, ids, "mujica: Tabs selected index out of range")
	ui.Effect(func() {
		if of.Get()[selected.Get()].Disabled {
			panic("mujica: Tabs selected tab is disabled")
		}
	})
	k, u := core.Tokens(), core.Density().Unit()
	const pad = theme.FocusGap + theme.FocusWidth
	way, strip, line := s.Vertical, s.Of(s.Overflow(s.ScrollX), s.MinWidth(0), s.Padding(pad, pad, 0, pad)), s.Direction(s.Horizontal)
	if opts.Vertical {
		way, strip, line = s.Horizontal, s.Of(s.Overflow(s.Scroll), s.Padding(pad)), s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
	}
	root := ui.Box().Style(s.Direction(way), s.Align(s.Stretch))
	return root.Children(func() {
		ui.Box().Role(ui.RoleScroll).Style(strip, s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			if opts.Vertical {
				p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y, W: 1, H: r.H}, k.Border, 0)
			} else {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, k.Border, 0)
			}
		}).Children(func() {
			base := ui.TabsBase(at)
			row := base.List.Style(line, s.Gap(u))
			if opts.Label != "" {
				row.Label(opts.Label)
			}
			built := map[string]ui.Element{}
			row.OnChange(func() {
				prev, to := selected.Peek(), ui.Untrack(ids)[at.Peek()]
				selected.Set(to)
				built[to].ScrollIntoView(ui.ScrollIntoViewOptions{})
				slog.Debug("mujica: tabs change", "from", prev, "to", to)
				root.SetChanged()
			})
			row.Children(func() {
				ui.For(func() []string {
					of.Get()
					return ids()
				}, self, func(id string) {
					tab := base.Tab().Disabled(func() bool { return of.Get()[id].Disabled })
					TabsStyle(tab, func() Tab { return of.Get()[id] }, func() bool { return selected.Get() == id }, opts.Vertical)
					built[id] = tab
				})
			})
		})
		panel := ui.Column().Style(s.MinWidth(0), s.Padding(u*4)).Role(ui.RoleGroup).Label(func() string { return of.Get()[selected.Get()].Label })
		if opts.Vertical {
			panel.Style(s.Grow(1))
		}
		panel.Children(func() {
			ui.DynamicOn(func() tabsPanel {
				id := selected.Get()
				return tabsPanel{id, of.Get()[id].Panel != nil}
			}, func(p tabsPanel) {
				if p.shown {
					of.Peek()[p.id].Panel()
				}
			})
		})
	})
}

// tabsPanel is what makes the panel anew when it changes; shown is off for a tab without one, or gone.
type tabsPanel struct {
	id    string
	shown bool
}

const tabUnnamed = "mujica: Tab needs a Label"

// TabsStyle fills tab, an element without a look, with t and gives it the look of a tab, chosen while on.
func TabsStyle(tab ui.Element, t func() Tab, on func() bool, vertical bool) {
	if !tab.Valid() {
		panic("mujica: TabsStyle requires non-empty tab element")
	}
	if t == nil {
		panic("mujica: TabsStyle requires non-nil t")
	}
	if on == nil {
		panic("mujica: TabsStyle requires non-nil on")
	}
	if ui.Untrack(t).Label == "" {
		panic(tabUnnamed)
	}
	k, d := core.Tokens(), core.Density()
	u, chosen := d.Unit(), ui.NewMemo(on)
	corners := s.Radius(theme.ControlRadius, theme.ControlRadius, 0, 0)
	if vertical {
		corners = s.Radius(theme.ControlRadius, 0, 0, theme.ControlRadius)
	}
	tab.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*4), s.Gap(u*2), s.Align(s.Center), corners,
		s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorNotAllowed)), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text)),
		s.When(chosen, steady(s.Background(k.Selection), s.FontWeight(s.Semibold), s.TextColor(k.Text))), core.Ease())
	tab.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if chosen.Peek() {
			if vertical {
				p.Fill(ui.Rect{X: r.X + r.W - 2, Y: r.Y, W: 2, H: r.H}, k.AccentText, 0)
			} else {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, k.AccentText, 0)
			}
		}
		if tab.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		chosen.Get()
		tab.Repaint()
	})
	tab.Label(func() string { return t().Label }).Children(func() {
		iconOf(func() *ui.SVG { return t().Icon }, s.Size(16, 16))
		ui.Text(func() string { return t().Label }).Style(s.SingleLine(true))
	})
}
