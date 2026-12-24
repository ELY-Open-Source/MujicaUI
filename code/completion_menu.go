package code

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Completion is one candidate of a CompletionMenu.
type Completion struct {
	ID     string
	Label  string
	Kind   SymbolKind
	Detail string
	// Doc describes the chosen candidate below the list.
	Doc string
}

// CompletionMenuOptions configure a CompletionMenu.
type CompletionMenuOptions struct {
	// Disabled follows and keeps the menu closed.
	Disabled func() bool
}

// completionRows is how many candidates show before the list scrolls.
const completionRows = 8

// CompletionMenu shows candidates under the editor anchor; chosen is the highlighted ID and onAccept gets the accepted one.
func CompletionMenu[V ui.ListValue[Completion]](anchor ui.Element, open *ui.Signal[bool], items V, chosen *ui.Signal[string], onAccept func(Completion), opts CompletionMenuOptions) {
	if !anchor.Valid() || open == nil || chosen == nil {
		panic("mujica: CompletionMenu needs an anchor, open and a state")
	}
	read := core.List[Completion](items)
	if read == nil {
		panic("mujica: CompletionMenu requires non-nil items")
	}
	if onAccept == nil {
		panic("mujica: CompletionMenu requires non-nil onAccept")
	}
	id := func(it Completion) string { return it.ID }
	all := ui.NewMemoFunc(func() []Completion {
		list := read()
		for _, it := range list {
			if it.Kind < SymbolFunction || it.Kind > SymbolModule {
				panic("mujica: Completion kind out of range")
			}
		}
		core.Unique(list, id, "mujica: CompletionMenu")
		return list
	}, nil)
	at := func(list []Completion, key string) int {
		return slices.IndexFunc(list, func(it Completion) bool { return it.ID == key })
	}
	// A highlight no candidate has goes to the first.
	fit := func() [2]string {
		list, have := all.Get(), chosen.Get()
		if len(list) > 0 && at(list, have) < 0 {
			return [2]string{list[0].ID, have}
		}
		return [2]string{have, have}
	}
	ui.Watch(fit, func(now, _ [2]string) {
		if now[0] != now[1] {
			chosen.Set(now[0])
		}
	})
	if start := ui.Untrack(fit); start[0] != start[1] {
		// A body writes no signal.
		ui.Current().Post(func() { chosen.Set(start[0]) })
	}
	accept := func() {
		list := all.Peek()
		i := at(list, chosen.Peek())
		if i < 0 {
			return
		}
		open.Set(false)
		slog.Debug("mujica: completion_menu accept", "index", i)
		onAccept(list[i])
	}
	blocked := func() bool { return opts.Disabled != nil && opts.Disabled() || len(all.Get()) == 0 }
	// Take the menu keys before the editor does.
	anchor.OnKey(func(ev ui.KeyEvent) bool {
		list := all.Peek()
		if ev.Mods != 0 || !open.Peek() || len(list) == 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp:
			by := 1
			if ev.Key == ui.KeyUp {
				by = len(list) - 1
			}
			chosen.Set(list[(max(at(list, chosen.Peek()), 0)+by)%len(list)].ID)
		case ui.KeyTab, ui.KeyEnter:
			accept()
		case ui.KeyEscape:
			open.Set(false)
			slog.Debug("mujica: completion_menu close")
		default:
			return false
		}
		return true
	})
	k, d := core.Tokens(), core.Density()
	core.CloseBlocked(anchor, open, blocked, func() {
		ui.PopoverBase(anchor, open, func(panel ui.Element) {
			panel.Style(core.OverlayStyle(), s.Padding(d.Unit()), s.Width(overlay.PopoverWide(360)), s.MaxHeight(overlay.PopoverRoom(anchor))).
				Label(core.Msg("completion_menu.label")).Role(ui.RoleList)
			panel.Children(func() {
				list := ui.List(all, id, func(it Completion, _ ui.ListRow) {
					ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
						CodeSelectMark(func() bool { return chosen.Get() == it.ID })
						CodeBadge(symbolBadges[it.Kind], k.AccentText)
						CodeMono(it.Label).Style(s.Grow(1), s.MinWidth(0))
						if it.Detail != "" {
							CodeCaption(it.Detail).Style(s.MinWidth(0), s.Shrink(1))
						}
					})
				})
				list.Select(chosen).KeepFocus().KeepAccent().SelectionColor(k.Selection).SelectionTextColor(s.Palette.Text).
					RowLabel(func(it Completion) string { return it.Label }).
					Style(s.MaxHeight(d.ControlHeight()*completionRows), s.Shrink(1))
				list.OnChange(accept)
				ui.Watch(chosen.Get, func(now, _ string) { list.ScrollTo(at(all.Peek(), now), 0) })
				list.ScrollTo(at(all.Peek(), chosen.Peek()), 0)
				doc := func() string {
					rows := all.Get()
					if i := at(rows, chosen.Get()); i >= 0 {
						return rows[i].Doc
					}
					return ""
				}
				ui.Text(doc).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Padding(d.Unit()*2),
					s.BorderWidth(theme.BorderWidth, 0, 0, 0), s.BorderColor(k.Border), s.NoShrink(true)).
					Hidden(func() bool { return doc() == "" })
			})
		}, ui.Placement{Offset: 4})
	})
}
