package code

import (
	"fmt"
	"log/slog"
	"path"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Breakpoint stops at File:Line when Condition holds.
type Breakpoint struct {
	ID        string
	File      string
	Line      int
	Enabled   bool
	Condition string
}

// BreakpointListOptions configure a BreakpointList.
type BreakpointListOptions struct {
	// OnToggle, OnEdit and OnOpen get the breakpoint's ID.
	OnToggle, OnEdit, OnOpen func(id string)
}

// breakpointEditor is the condition being typed, one at a time.
type breakpointEditor struct {
	open      *ui.Signal[bool]
	id, draft *ui.Signal[string]
}

// BreakpointList lists breakpoints with toggles and conditions.
func BreakpointList(bps *ui.Signal[[]Breakpoint], opts BreakpointListOptions) ui.Element {
	if bps == nil {
		panic("mujica: BreakpointList needs breakpoints")
	}
	ids := ui.NewMemoFunc(func() []string {
		seen := map[string]bool{}
		var out []string
		for _, b := range bps.Get() {
			if b.ID == "" || seen[b.ID] {
				panic("mujica: Breakpoint IDs must be set and unique")
			}
			seen[b.ID] = true
			out = append(out, b.ID)
		}
		return out
	}, slices.Equal)
	ui.Effect(func() { ids.Get() })
	k := core.Tokens()
	u := core.Density().Unit()
	edit := breakpointEditor{ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal("")}
	root := CodePanel().Label(core.Msg("breakpoint_list.label"))
	root.Children(func() {
		ui.Show(func() bool { return len(ids.Get()) == 0 }, func() {
			CodeCaption(core.Msg("breakpoint_list.empty")).Style(s.Padding(u * 4))
		}, func() {
			layout.ScrollArea(nil, layout.ScrollAreaOptions{}, func() {
				ui.For(ids, func(id string) string { return id }, func(id string) {
					ui.Column().Style(s.NoShrink(true), s.Padding(u, u*2), s.Gap(u), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
						breakpointRow(root, bps, id, edit, opts)
					})
				})
			}).Style(s.Grow(1))
		})
	})
	// A list that is turned off drops the editor.
	core.CloseBlocked(root, edit.open, nil, func() {})
	return root
}

// breakpointRow is one breakpoint's controls and condition.
func breakpointRow(root ui.Element, bps *ui.Signal[[]Breakpoint], id string, edit breakpointEditor, opts BreakpointListOptions) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	at := ui.NewMemo(func() Breakpoint {
		all := bps.Get()
		if i := slices.IndexFunc(all, func(b Breakpoint) bool { return b.ID == id }); i >= 0 {
			return all[i]
		}
		return Breakpoint{ID: id}
	})
	change := func(fn func(b *Breakpoint)) {
		all := slices.Clone(bps.Peek())
		i := slices.IndexFunc(all, func(b Breakpoint) bool { return b.ID == id })
		if i < 0 {
			return
		}
		old := all[i]
		fn(&all[i])
		if all[i] != old {
			bps.Set(all)
			root.SetChanged()
		}
	}
	named := func(key string) func() string {
		format := core.Msg(key)
		return func() string { return fmt.Sprintf(format, path.Base(at.Get().File), at.Get().Line) }
	}
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(u*2), s.Align(s.Center)).Children(func() {
		on := ui.NewSignal(at.Peek().Enabled)
		ui.Watch(func() bool { return at.Get().Enabled }, func(now, _ bool) { on.Set(now) })
		input.Checkbox(on, "", input.CheckboxOptions{}).Label(named("breakpoint_list.enable")).OnChange(func() {
			now := on.Peek()
			change(func(b *Breakpoint) { b.Enabled = now })
			slog.Debug("mujica: breakpoint_list toggle", "id", id, "enabled", now)
			if opts.OnToggle != nil {
				opts.OnToggle(id)
			}
		})
		breakpointLocation(at, func() {
			slog.Debug("mujica: breakpoint_list open", "id", id)
			if opts.OnOpen != nil {
				opts.OnOpen(id)
			}
		})
		core.IconAction(icons.Must("funnel"), named("breakpoint_list.edit"), func() {
			edit.id.Set(id)
			edit.draft.Set(at.Peek().Condition)
			edit.open.Set(true)
		})
	})
	ui.Show(func() bool { return edit.open.Get() && edit.id.Get() == id }, func() {
		_, in := input.TextInput(edit.draft, input.TextInputOptions{Placeholder: core.Msg("breakpoint_list.placeholder"), Label: core.Msg("breakpoint_list.condition"),
			OnSubmit: func() {
				text := edit.draft.Peek()
				change(func(b *Breakpoint) { b.Condition = text })
				edit.open.Set(false)
				slog.Debug("mujica: breakpoint_list condition", "id", id)
				if opts.OnEdit != nil {
					opts.OnEdit(id)
				}
			}})
		in.AutoFocus()
		in.OnShortcut(0, ui.KeyEscape, func() { edit.open.Set(false) })
	}, func() {
		ui.Show(func() bool { return at.Get().Condition != "" }, func() {
			format := core.Msg("breakpoint_list.when")
			CodeMono(func() string { return fmt.Sprintf(format, at.Get().Condition) }).Style(s.TextColor(k.Warning), s.Padding(0, 0, 0, 28))
		})
	})
}

// breakpointLocation is a button opening the location.
func breakpointLocation(at *ui.Memo[Breakpoint], open func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.ButtonBase().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(theme.MinHitSize), s.Justify(s.Start), s.Gap(u*2), s.Padding(0, u),
		s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover))).
		Label(func() string { return fmt.Sprintf("%s:%d", at.Get().File, at.Get().Line) }).OnClick(open).Children(func() {
		// A filled dot is enabled, a ring disabled.
		dot := ui.Box().Style(s.Size(10, 10), s.Radius(5), s.NoShrink(true), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Danger)).Role(ui.RoleNone)
		name := ui.Text(func() string { return path.Base(at.Get().File) }).Style(s.SingleLine(true))
		ui.Effect(func() {
			fill, fg := s.Transparent, k.Text
			if at.Get().Enabled {
				fill = k.Danger
			} else {
				fg = k.TextMuted
			}
			dot.Style(s.Background(fill))
			name.Style(s.TextColor(fg))
		})
		CodeCaption(func() string { return fmt.Sprintf("%s:%d", path.Dir(at.Get().File), at.Get().Line) }).Style(s.MinWidth(0))
	})
}
