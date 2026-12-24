package code

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TerminalTab is one terminal of a TerminalTabs.
type TerminalTab struct {
	ID, Title string
	// Busy asks for confirmation before closing.
	Busy bool
}

// TerminalTabsOptions configure TerminalTabs.
type TerminalTabsOptions struct {
	// OnRename and OnClose run with the ID of the tab the user renamed or closed.
	OnRename func(id string)
	OnClose  func(id string)
}

// terminalTabsState is what the tabs share: the rename and the close asked for.
type terminalTabsState struct {
	editing, draft, closing *ui.Signal[string]
	confirm                 *ui.Signal[bool]
}

// TerminalTabs shows renamable, closable terminal tabs.
func TerminalTabs(tabs *ui.Signal[[]TerminalTab], active *ui.Signal[string], opts TerminalTabsOptions, content func(id string)) ui.Element {
	if tabs == nil || active == nil || content == nil {
		panic("mujica: TerminalTabs needs tabs, active and content")
	}
	id := func(t TerminalTab) string { return t.ID }
	of := ui.NewMemoFunc(func() map[string]TerminalTab {
		all := tabs.Get()
		core.Unique(all, id, "mujica: TerminalTabs")
		out := make(map[string]TerminalTab, len(all))
		for _, t := range all {
			out[t.ID] = t
		}
		return out
	}, nil)
	ids := func() []string {
		of.Get()
		var out []string
		for _, t := range tabs.Get() {
			out = append(out, t.ID)
		}
		return out
	}
	// The place among the tabs of the chosen one, which TabsBase chooses by.
	place := func(all []string, chosen string) int {
		i := slices.Index(all, chosen)
		if i < 0 && len(all) > 0 {
			panic("mujica: TerminalTabs active is not a tab ID")
		}
		return i
	}
	at := ui.NewSignal(place(ui.Untrack(ids), active.Peek()))
	ui.Watch(func() [2]int { return [2]int{place(ids(), active.Get()), at.Get()} }, func(v, _ [2]int) { at.Set(v[0]) })
	st := terminalTabsState{ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false)}
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Column().Style(s.MinHeight(0))
	disabled := core.Disabled(root)
	remove := func(gone string) {
		all := slices.Clone(tabs.Peek())
		i := slices.IndexFunc(all, func(t TerminalTab) bool { return t.ID == gone })
		if i < 0 {
			return
		}
		all = slices.Delete(all, i, i+1)
		if active.Peek() == gone && len(all) > 0 {
			active.Set(all[min(i, len(all)-1)].ID)
		}
		tabs.Set(all)
		root.SetChanged()
		slog.Debug("mujica: terminal_tabs close", "id", gone)
		if opts.OnClose != nil {
			opts.OnClose(gone)
		}
	}
	askClose := func(t TerminalTab) {
		if t.Busy {
			st.closing.Set(t.ID)
			st.confirm.Set(true)
			return
		}
		remove(t.ID)
	}
	rename := func(tab, title string) {
		all := slices.Clone(tabs.Peek())
		i := slices.IndexFunc(all, func(t TerminalTab) bool { return t.ID == tab })
		if i < 0 {
			return
		}
		if all[i].Title != title {
			all[i].Title = title
			tabs.Set(all)
			root.SetChanged()
		}
		slog.Debug("mujica: terminal_tabs rename", "id", tab)
		if opts.OnRename != nil {
			opts.OnRename(tab)
		}
	}
	const pad = theme.FocusGap + theme.FocusWidth
	return root.Children(func() {
		ui.Box().Role(ui.RoleScroll).Style(s.Overflow(s.ScrollX), s.NoShrink(true), s.MinWidth(0), s.Padding(pad, pad, 0, pad)).
			Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, k.Border, 0) }).Children(func() {
			base := ui.TabsBase(at)
			row := base.List.Style(s.Direction(s.Horizontal), s.Gap(u)).Label(core.Msg("terminal_tabs.label"))
			row.OnChange(func() {
				all := tabs.Peek()
				if i := at.Peek(); i >= 0 && i < len(all) {
					active.Set(all[i].ID)
					root.SetChanged()
					slog.Debug("mujica: terminal_tabs select", "id", all[i].ID)
				}
			})
			row.Children(func() {
				ui.For(ids, func(tab string) string { return tab }, func(tab string) {
					terminalTabsTab(base.Tab(), func() TerminalTab { return of.Get()[tab] }, func() bool { return active.Get() == tab }, st, rename, askClose)
				})
			})
		})
		ui.Show(func() bool { return len(tabs.Get()) == 0 }, func() {
			CodeCaption(core.Msg("terminal_tabs.empty")).Style(s.Padding(u * 4))
		}, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(u*2, 0, 0, 0)).Children(func() {
				ui.DynamicOn(active.Get, content)
			})
		})
		core.CloseBlocked(root, st.confirm, nil, func() {
			overlay.AlertDialog(st.confirm, overlay.AlertDialogOptions{
				Title:        func() string { return fmt.Sprintf(core.Msg("terminal_tabs.confirm"), of.Get()[st.closing.Get()].Title) },
				Description:  func() string { return core.Msg("terminal_tabs.busy") },
				ConfirmLabel: func() string { return core.Msg("terminal_tabs.close") },
				OnAction: func(string) {
					if !disabled() {
						remove(st.closing.Peek())
					}
				},
			})
		})
	})
}

// terminalTabsTab fills one tab with title and close.
func terminalTabsTab(tab ui.Element, get func() TerminalTab, on func() bool, st terminalTabsState, rename func(id, title string), askClose func(TerminalTab)) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	chosen := ui.NewMemo(on)
	selected := s.Of(s.Background(k.Selection), s.FontWeight(600), s.TextColor(k.Text))
	tab.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u, 0, u*3), s.Gap(u), s.Align(s.Center),
		s.Radius(theme.ControlRadius, theme.ControlRadius, 0, 0), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.When(chosen, s.Of(selected, s.Hover(selected))), core.Ease())
	tab.Label(func() string { return get().Title })
	tab.Description(func() string {
		if get().Busy {
			return core.Msg("terminal_tabs.running")
		}
		return ""
	})
	tab.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if chosen.Peek() {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, k.AccentText, 0)
		}
		if tab.FocusVisible() {
			p.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		chosen.Get()
		tab.Repaint()
	})
	begin := func() {
		if st.editing.Peek() == "" {
			t := get()
			st.draft.Set(t.Title)
			st.editing.Set(t.ID)
		}
	}
	tab.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			begin()
		}
	})
	tab.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || st.editing.Peek() != "" {
			return false
		}
		switch ev.Key {
		case ui.KeyF2:
			begin()
			return true
		case ui.KeyDelete:
			askClose(ui.Untrack(get))
			return true
		}
		return false
	})
	tab.Children(func() {
		ui.Show(func() bool { return st.editing.Get() == get().ID }, func() {
			box, in := input.TextInput(st.draft, input.TextInputOptions{Label: core.Msg("terminal_tabs.rename"), OnSubmit: func() {
				title := strings.TrimSpace(st.draft.Peek())
				if title == "" {
					return
				}
				rename(st.editing.Peek(), title)
				st.editing.Set("")
				tab.Focus()
			}})
			box.Style(s.Width(u * 36))
			in.AutoFocus()
			in.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key != ui.KeyEscape {
					return false
				}
				st.editing.Set("")
				return true
			})
		}, func() {
			ui.Text(func() string { return get().Title }).Style(s.SingleLine(true))
			ui.Show(func() bool { return get().Busy }, func() {
				ui.Box().Style(s.Size(6, 6), s.NoShrink(true), s.Background(k.AccentText), s.Radius(3)).Role(ui.RoleNone)
			})
			core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(core.Msg("terminal_tabs.closeTab"), get().Title) }, func() {
				askClose(ui.Untrack(get))
			})
		})
	})
}
