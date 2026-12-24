package navigation

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PaginationOptions configure a Pagination.
type PaginationOptions struct {
	// Total is the number of records and follows; nil is none, and it must not be negative.
	Total func() int
	// PageSizes lists the page sizes offered; nil hides the choice.
	PageSizes []int
	// Jump shows a field going to a typed page.
	Jump bool
	// Siblings is how many pages show each side of the current; zero means 1.
	Siblings int
}

// Pagination pages page (from 1) through Total records, clamping it when Total shrinks.
func Pagination(page, pageSize *ui.Signal[int], opts PaginationOptions) ui.Element {
	if page == nil {
		panic("mujica: Pagination requires non-nil page signal")
	}
	if pageSize == nil {
		panic("mujica: Pagination requires non-nil pageSize signal")
	}
	sib := opts.Siblings
	if sib == 0 {
		sib = 1
	}
	if sib < 0 {
		panic("mujica: Pagination Siblings is negative")
	}
	total := ui.NewMemo(func() int {
		if opts.Total == nil {
			return 0
		}
		n := opts.Total()
		if n < 0 {
			panic("mujica: Pagination Total is negative")
		}
		return n
	})
	pages := ui.NewMemo(func() int {
		size := pageSize.Get()
		if size <= 0 {
			panic("mujica: Pagination pageSize must be positive")
		}
		if opts.PageSizes != nil && !slices.Contains(opts.PageSizes, size) {
			panic("mujica: Pagination pageSize is not one of PageSizes")
		}
		return paginationPages(total.Get(), size)
	})
	k, u := core.Tokens(), core.Density().Unit()
	row := ui.Row().Style(s.Gap(u*3), s.Wrap(true)).Role(ui.RoleGroup).Label(core.Msg("pagination.label"))
	ui.Watch(func() [2]int { return [2]int{page.Get(), pages.Get()} }, func(v, _ [2]int) {
		if p := max(1, min(v[0], v[1])); p != v[0] {
			slog.Debug("mujica: pagination correct", "from", v[0], "to", p, "pages", v[1])
			page.Set(p)
			row.SetChanged()
		}
	})
	set := func(p int) {
		if from := page.Peek(); p != from {
			slog.Debug("mujica: pagination page", "from", from, "to", p)
			page.Set(p)
			row.SetChanged()
		}
	}
	return row.Children(func() {
		ui.Text(func() string { return fmt.Sprintf(core.Msg("pagination.total"), total.Get()) }).
			Style(s.TextColor(k.TextMuted), s.SingleLine(true))
		ui.Row().Style(s.Gap(u)).FocusGroup(ui.Horizontal).Children(func() {
			paginationArrow("chevron-left", core.Msg("pagination.prev"), func() { set(page.Peek() - 1) }).
				Disabled(func() bool { return page.Get() <= 1 })
			ui.For(func() []int { return paginationKeys(paginationItems(page.Get(), pages.Get(), sib)) }, func(p int) int { return p }, func(p int) {
				if p < 0 {
					ui.Text("…").Style(s.TextColor(k.TextMuted), s.Padding(0, u)).Role(ui.RoleNone)
					return
				}
				paginationNumber(p, func() bool { return page.Get() == p }, func() { set(p) })
			})
			paginationArrow("chevron-right", core.Msg("pagination.next"), func() { set(page.Peek() + 1) }).
				Disabled(func() bool { return page.Get() >= pages.Get() })
		})
		if opts.PageSizes != nil {
			paginationSizes(row, page, pageSize, opts.PageSizes)
		}
		if opts.Jump {
			paginationJump(pages, set)
		}
	})
}

func paginationPages(total, size int) int { return max(1, (total+size-1)/size) }

// paginationItems lists the page numbers to show, 0 standing for an ellipsis.
func paginationItems(cur, pages, sib int) []int {
	var out []int
	if pages <= 2*sib+5 {
		for p := 1; p <= pages; p++ {
			out = append(out, p)
		}
		return out
	}
	start := max(min(cur-sib, pages-2*sib-2), 3)
	end := min(max(cur+sib, 2*sib+3), pages-2)
	out = append(out, 1)
	if start > 3 {
		out = append(out, 0)
	} else {
		out = append(out, 2)
	}
	for p := start; p <= end; p++ {
		out = append(out, p)
	}
	if end < pages-2 {
		out = append(out, 0)
	} else {
		out = append(out, pages-1)
	}
	return append(out, pages)
}

// paginationKeys tells the ellipses apart: -1 is the one after page 1, -2 the other.
func paginationKeys(items []int) []int {
	for i, p := range items {
		if p == 0 && i == 1 {
			items[i] = -1
		} else if p == 0 {
			items[i] = -2
		}
	}
	return items
}

// paginationButton is a bordered button without content.
func paginationButton(onClick func()) ui.Element {
	k, d := core.Tokens(), core.Density()
	h := d.ControlHeight()
	return ui.ButtonBase().OnClick(onClick).Style(s.MinHeight(h), s.MinWidth(h), s.Padding(0, d.Unit()*2), s.Radius(theme.ControlRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.TextColor(k.Text),
		s.Hover(s.Background(k.SurfaceHover), s.BorderColor(k.ControlBorder)),
		s.Pressed(s.Background(k.Selection), s.BorderColor(k.ControlBorder)), core.Ease())
}

func paginationArrow(icon, name string, onClick func()) ui.Element {
	return paginationButton(onClick).Label(name).Tooltip(name).Children(func() { ui.Icon(icons.Must(icon)).Style(s.Size(16, 16)) })
}

func paginationNumber(p int, on func() bool, onClick func()) {
	k, name := core.Tokens(), fmt.Sprintf(core.Msg("pagination.page"), p)
	paginationButton(onClick).Style(s.When(on, steady(s.Background(k.Accent), s.BorderColor(k.Accent), s.FontWeight(s.Semibold), s.TextColor(k.OnAccent)))).
		Label(func() string {
			if on() {
				return name + ", " + core.Msg("pagination.current")
			}
			return name
		}).
		Children(func() { ui.Text(strconv.Itoa(p)).Style(s.SingleLine(true), s.FontFeatures("tnum")) })
}

func paginationSizes(row ui.Element, page, pageSize *ui.Signal[int], sizes []int) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	text := func(size int) string { return fmt.Sprintf(core.Msg("pagination.per_page"), size) }
	old, open := 0, ui.NewSignal(false)
	ui.Watch(pageSize.Get, func(size, _ int) { old = size })
	sel := ui.SelectBaseOpen(pageSize, open)
	sel.Trigger.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*3), s.Gap(u*2), s.Radius(theme.ControlRadius), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.TextColor(k.Text), s.Hover(s.Background(k.SurfaceHover)), core.Ease()).
		Label(core.Msg("pagination.size")).Value(func() string { return strconv.Itoa(pageSize.Get()) }).
		OnChange(func() {
			// Keep the first record of the old page in view.
			size, first := pageSize.Peek(), (page.Peek()-1)*old+1
			page.Set((first-1)/size + 1)
			slog.Debug("mujica: pagination size", "from", old, "to", size, "page", page.Peek())
			row.SetChanged()
		}).
		Children(func() {
			ui.Text(func() string { return text(pageSize.Get()) }).Style(s.SingleLine(true))
			ui.Icon(icons.Must("chevron-down")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
		})
	core.CloseBlocked(sel.Trigger, open, nil, func() {
		sel.Popup(func(panel ui.Element) {
			panel.Style(core.OverlayStyle(), s.Padding(u), s.MinWidth(sel.Trigger.LayoutBounds().W)).FocusRing(false)
			for _, size := range sizes {
				sel.Item(size).FocusRing(false).Label(text(size)).Style(s.Padding(u*1.5, u*3), s.Radius(theme.ControlRadius), s.Gap(u*2),
					s.TextColor(k.Text), s.Focused(s.Background(k.Selection)), core.Ease()).Children(func() {
					ui.Text(text(size)).Style(s.SingleLine(true), s.Grow(1))
					ui.Show(func() bool { return pageSize.Get() == size }, func() {
						ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(k.AccentText))
					})
				})
			}
		}, ui.Placement{Offset: u})
	})
}

func paginationJump(pages *ui.Memo[int], set func(int)) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	text, bad := ui.NewSignal(""), ui.NewSignal(false)
	ui.Row().Style(s.Gap(u * 2)).Children(func() {
		ui.Text(core.Msg("pagination.jump")).Style(s.TextColor(k.TextMuted), s.SingleLine(true))
		danger := s.BorderColor(k.Danger)
		var in ui.Element
		ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Width(64), s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.Background(k.Surface),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.FocusWithin(s.BorderColor(k.Focus)),
			s.When(bad, danger, s.FocusWithin(danger)), s.TextColor(k.Text), core.Ease()).Children(func() {
			in = ui.TextInputBase(text).OnSubmit(func() {
				p, err := strconv.Atoi(strings.TrimSpace(text.Peek()))
				if err != nil || p < 1 || p > pages.Peek() {
					bad.Set(true)
					slog.Debug("mujica: pagination jump rejected", "text", text.Peek(), "pages", pages.Peek())
					return
				}
				text.Set("")
				bad.Set(false)
				set(p)
			}).OnChange(func() { bad.Set(false) }).Label(core.Msg("pagination.field")).Invalid(bad).Style(s.Width(s.Fill))
		})
		in.ErrorMessage(ui.Text(func() string { return fmt.Sprintf(core.Msg("pagination.range"), pages.Get()) }).
			Style(s.TextColor(k.Danger), s.SingleLine(true)).Hidden(func() bool { return !bad.Get() }))
	})
}
