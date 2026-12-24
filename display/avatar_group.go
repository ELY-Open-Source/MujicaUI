package display

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AvatarItem is one person of an AvatarGroup.
type AvatarItem struct {
	// ID is unique and stays as the name changes.
	ID    string
	Name  string
	Image *ui.Bitmap
}

func (it AvatarItem) avatar(size float32) {
	Avatar(it.Name, AvatarOptions{Image: func() *ui.Bitmap { return it.Image }, Size: size})
}

// AvatarGroupOptions configure an AvatarGroup.
type AvatarGroupOptions struct {
	// Max avatars show before the "+N" button; zero means 4. It is read once.
	Max int
	// Size is each avatar's diameter; zero means 32. It is read once.
	Size float32
	// OnToggle hears the full list open and close.
	OnToggle func(open bool)
}

// avatarRing is the gap of background around each avatar.
const avatarRing float32 = 2

// avatarCell is a shown person; the first overlaps nobody.
type avatarCell struct {
	AvatarItem
	first bool
}

// AvatarGroup overlaps avatars; "+N" opens the full list.
func AvatarGroup[V ui.ListValue[AvatarItem]](items V, opts AvatarGroupOptions) ui.Element {
	limit := opts.Max
	if limit < 0 {
		panic("mujica: AvatarGroup Max must not be negative")
	}
	if limit == 0 {
		limit = 4
	}
	size := opts.Size
	if size < 0 {
		panic("mujica: AvatarGroup Size must not be negative")
	}
	if size == 0 {
		size = 32
	}
	read := core.List[AvatarItem](items)
	if read == nil {
		panic("mujica: AvatarGroup requires non-nil items")
	}
	all := ui.NewMemoFunc(func() []AvatarItem {
		people := read()
		core.Unique(people, func(it AvatarItem) string { return it.ID }, "mujica: AvatarGroup")
		return people
	}, nil)
	rest := func() int { return max(0, len(all.Get())-limit) }
	open := ui.NewSignal(false)
	ui.Watch(open.Get, func(on, was bool) {
		if on == was {
			return // the first run
		}
		slog.Debug("mujica: avatargroup toggle", "open", on)
		if opts.OnToggle != nil {
			opts.OnToggle(on)
		}
	})
	return ui.Row().Role(ui.RoleGroup).Children(func() {
		ui.For(func() []avatarCell {
			var cells []avatarCell
			for i, it := range all.Get()[:len(all.Get())-rest()] {
				cells = append(cells, avatarCell{it, i == 0})
			}
			return cells
		}, func(it avatarCell) string { return it.ID }, func(it avatarCell) {
			cell := ui.Box().Style(s.Padding(avatarRing), s.Radius(size/2+avatarRing), s.Background(s.Palette.Background), s.NoShrink(true))
			if !it.first {
				cell.Style(s.MarginLeft(-size / 4))
			}
			cell.Children(func() { it.avatar(size) })
		})
		name, text := core.Msg("avatar_group.more"), func() string { return fmt.Sprintf("+%d", rest()) }
		label := func() string { return fmt.Sprintf(name, len(all.Get())) }
		none := func() bool { return rest() == 0 }
		ui.Box().Style(s.MarginLeft(-size/4), s.NoShrink(true)).Hidden(none).Children(func() {
			more := avatarGroupMore(open, size, label, text)
			core.CloseBlocked(more, open, none, func() {
				ui.PopoverBase(more, open, func(panel ui.Element) { avatarGroupList(panel, all, label) }, ui.Placement{Offset: core.Density().Unit()})
			})
		})
	})
}

// avatarGroupMore is the "+N" disclosure toggling open.
func avatarGroupMore(open *ui.Signal[bool], size float32, label, text func() string) ui.Element {
	hit := max(size+2*avatarRing, theme.MinHitSize)
	more := ui.CollapsibleBase(open).Trigger.Label(label).Group()
	return more.Style(s.Size(hit), s.Justify(s.Center), s.Radius(hit/2)).Children(func() {
		ui.Box().Style(s.Padding(avatarRing), s.Radius(size/2+avatarRing), s.Background(s.Palette.Background)).Children(func() {
			ui.Box().Style(s.Size(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(size/2), s.TextColor(s.Palette.Text),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
				s.GroupHover(s.Background(s.Palette.SurfaceHover)), s.GroupPressed(s.Background(s.Palette.Selection)), core.ColorFade).
				Children(func() { ui.Text(text).Style(s.FontSize(size*0.36), s.FontWeight(600), s.SingleLine(true)) })
		})
	})
}

func avatarGroupList(panel ui.Element, all *ui.Memo[[]AvatarItem], label func() string) {
	u := core.Density().Unit()
	panel.Style(s.Padding(u*2), s.Radius(theme.PopupRadius), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.LineHeight(theme.LineHeight), s.BorderWidth(theme.BorderWidth), s.BorderColor(core.Tokens().Border), s.MinWidth(200),
		s.Enter(s.Y(-4), s.Opacity(0)), core.Motion(&ui.Transition{Animation: ui.Animation{Duration: theme.PopupDuration}}))
	ui.ScrollView().Style(s.MaxHeight(240)).Focusable().Label(label).Children(func() {
		ui.Column().Style(s.Gap(u * 2)).Role(ui.RoleList).Children(func() {
			ui.For(all, func(it AvatarItem) string { return it.ID }, func(it AvatarItem) {
				ui.Row().Style(s.Gap(u * 2)).Role(ui.RoleListItem).Children(func() {
					it.avatar(24)
					ui.Text(it.Name).Style(s.SingleLine(true))
				})
			})
		})
	})
}
