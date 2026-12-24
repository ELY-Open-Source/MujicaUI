package data

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AccordionItem is one section of an Accordion.
type AccordionItem struct {
	// ID identifies the section in the open list; required, unique.
	ID    string
	Title string
	// Content builds the section as it opens, and is read then.
	Content  func()
	Disabled bool
}

// AccordionOptions configure an Accordion.
type AccordionOptions struct {
	// Multiple lets several sections stay open; otherwise opening one closes the rest.
	Multiple bool
	// KeepOne stops the last open section from closing.
	KeepOne bool
}

// Accordion shows sections whose open IDs live in open, which the caller controls.
func Accordion[V ui.ListValue[AccordionItem]](open *ui.Signal[[]string], items V, opts AccordionOptions) ui.Element {
	if open == nil {
		panic("mujica: Accordion requires non-nil value signal")
	}
	need(items, "Accordion", "items")
	read := core.List[AccordionItem](items)
	all := ui.NewMemoFunc(func() []AccordionItem {
		seen, list := map[string]bool{}, read()
		for _, it := range list {
			if it.ID == "" || seen[it.ID] || it.Content == nil {
				panic("mujica: Accordion item needs a unique ID and Content: " + it.ID)
			}
			seen[it.ID] = true
		}
		return list
	}, nil)
	k := core.Tokens()
	root := ui.Column().Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius))
	heads := map[string]ui.Element{}
	return root.Children(func() {
		ui.For(func() []string {
			ids := make([]string, len(all.Get()))
			for i, it := range all.Get() {
				ids[i] = it.ID
			}
			return ids
		}, func(id string) string { return id }, func(id string) {
			accordionSection(id, all, open, heads, func() {
				on := !slices.Contains(open.Peek(), id)
				if accordionSet(open, id, on, opts) {
					root.SetChanged()
				}
			})
		})
	})
}

// accordionSection is the section of item id: its line, header and panel.
func accordionSection(id string, all *ui.Memo[[]AccordionItem], open *ui.Signal[[]string], heads map[string]ui.Element, toggle func()) {
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	item := func() AccordionItem {
		for _, it := range all.Get() {
			if it.ID == id {
				return it
			}
		}
		return AccordionItem{}
	}
	on := func() bool { return slices.Contains(open.Get(), id) }
	title := func() string { return item().Title }
	ui.Column().Children(func() {
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(k.Border)).Hidden(func() bool {
			now := all.Get()
			return len(now) == 0 || now[0].ID == id
		})
		head := ui.ButtonBase().Role(ui.RoleDisclosure).Expanded(on).Disabled(func() bool { return item().Disabled }).Label(title).
			Style(s.Gap(u*2), s.MinHeight(d.ControlHeight()+u*2), s.Padding(0, u*4), s.Justify(s.Start),
				s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).OnClick(toggle)
		heads[id] = head
		ui.OnCleanup(func() {
			if heads[id] == head {
				delete(heads, id)
			}
		})
		head.OnKey(func(e ui.KeyEvent) bool {
			to, ok := accordionKey(e, all.Peek(), id)
			if to != "" {
				heads[to].Focus()
			}
			return ok
		}).Children(func() {
			ui.Text(title).Style(s.FontWeight(600), s.Grow(1), s.MinWidth(0))
			ui.Icon(icons.Must("chevron-down")).Style(iconSize(16), s.TextColor(k.TextMuted), collapsibleMotion, s.When(on, s.Rotate(180)))
		})
		ui.Show(on, func() {
			ui.Column().Style(collapsiblePanel, s.Padding(0, u*4, u*4), s.Gap(u*2)).Children(ui.Untrack(item).Content)
		})
	})
}

// accordionKey returns the header the arrows, Home or End move to from header id, if any, and whether e is one of these keys.
func accordionKey(e ui.KeyEvent, items []AccordionItem, id string) (string, bool) {
	at := slices.IndexFunc(items, func(it AccordionItem) bool { return it.ID == id })
	step := 1
	switch {
	case e.Mods != 0:
		return "", false
	case e.Key == ui.KeyDown:
	case e.Key == ui.KeyUp:
		step = -1
	case e.Key == ui.KeyHome:
		at = -1
	case e.Key == ui.KeyEnd:
		step, at = -1, len(items)
	default:
		return "", false
	}
	for j := at + step; j >= 0 && j < len(items); j += step {
		if !items[j].Disabled {
			return items[j].ID, true
		}
	}
	return "", true
}

// accordionSet applies a header toggle under the options and reports a change.
func accordionSet(open *ui.Signal[[]string], id string, on bool, opts AccordionOptions) bool {
	was := open.Peek()
	switch {
	case on && opts.Multiple:
		open.Set(append(slices.Clone(was), id))
	case on:
		open.Set([]string{id})
	case opts.KeepOne && len(was) == 1:
		return false
	default:
		open.Set(slices.DeleteFunc(slices.Clone(was), func(o string) bool { return o == id }))
	}
	slog.Debug("mujica: accordion toggle", "id", id, "open", on)
	return true
}
