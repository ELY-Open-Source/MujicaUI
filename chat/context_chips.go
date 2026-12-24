package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ContextChipsOptions configure ContextChips.
type ContextChipsOptions struct {
	// Max sets visible chips before folding; zero means four.
	Max int
}

// ContextChips displays removable context with folded overflow; onRemove takes the ID whose remove button was pressed.
func ContextChips[V ui.ListValue[ContextItem]](items V, onRemove func(id string), opts ContextChipsOptions) ui.Element {
	if core.IsNil(items) {
		if _, fixed := any(items).([]ContextItem); !fixed {
			panic("mujica: ContextChips requires non-nil items")
		}
	}
	if onRemove == nil {
		panic("mujica: ContextChips requires non-nil onRemove")
	}
	if opts.Max < 0 {
		panic("mujica: ContextChips Max must not be negative")
	}
	limit := opts.Max
	if limit == 0 {
		limit = 4
	}
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	read := core.List[ContextItem](items)
	key := func(it ContextItem) string { return it.ID }
	all := ui.NewMemoFunc(func() []ContextItem {
		list := read()
		core.Unique(list, key, "mujica: ContextChips")
		return list
	}, func(_, _ []ContextItem) bool { return false })
	expanded := ui.NewSignal(false)
	shown := ui.NewMemoFunc(func() []ContextItem {
		list := all.Get()
		if !expanded.Get() {
			list = list[:min(len(list), limit)]
		}
		return list
	}, func(_, _ []ContextItem) bool { return false })
	root := ui.Row().Style(s.Gap(u*2), s.Wrap(true), s.Align(s.Center)).Role(ui.RoleList).Label(core.Msg("context_chips.label"))
	return root.Children(func() {
		ui.For(shown, key, func(it ContextItem) {
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Padding(0, 0, 0, u*2), s.MinHeight(d.ControlHeight()), s.Radius(theme.ControlRadius),
				s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleListItem).
				Children(func() {
					ui.Icon(icons.Must(it.Kind.icon())).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.AccentText))
					ui.Text(it.Label).Style(s.SingleLine(true), s.MaxWidth(180), s.FontSize(core.FontSize(theme.CaptionSize)))
					core.IconAction(icons.Must("x"), fmt.Sprintf(core.Msg("context_chips.remove"), it.Label), func() {
						slog.Debug("mujica: context_chips remove", "id", it.ID)
						onRemove(it.ID)
					})
				})
		})
		ui.Show(func() bool { return len(all.Get()) > limit }, func() {
			label := func() string {
				if expanded.Get() {
					return core.Msg("context_chips.less")
				}
				return fmt.Sprintf(core.Msg("context_chips.more"), len(all.Get())-limit)
			}
			b := ui.ButtonBase().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*2), s.Radius(theme.ControlRadius),
				s.TextColor(k.AccentText), s.Hover(s.Background(k.SurfaceHover))).Label(label)
			b.OnClick(func() {
				expanded.Set(!expanded.Peek())
				slog.Debug("mujica: context_chips fold", "expanded", expanded.Peek())
			})
			b.Children(func() { ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true)) })
		})
	})
}
