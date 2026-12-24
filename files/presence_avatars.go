package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Collaborator is someone working on the same document.
type Collaborator struct {
	ID, Name string
	Image    *ui.Bitmap
	// Away marks someone present but idle.
	Away bool
}

// PresenceAvatarsOptions configure PresenceAvatars.
type PresenceAvatarsOptions struct {
	// Max avatars show before the "+N" button; zero is 4.
	Max int
	// Following follows and identifies the followed collaborator, empty for none.
	Following func() string
	// Size is the avatar diameter; zero is 28.
	Size float32
	// OnFollow asks to follow a collaborator; OnUnfollow to stop.
	OnFollow   func(id string)
	OnUnfollow func()
}

// PresenceAvatars displays collaborators, overflow count and follow actions.
func PresenceAvatars[V ui.ListValue[Collaborator]](people V, opts PresenceAvatarsOptions) ui.Element {
	if opts.Max < 0 || opts.Size < 0 {
		panic("mujica: PresenceAvatars Max and Size must not be negative")
	}
	read := core.List[Collaborator](people)
	if read == nil {
		panic("mujica: PresenceAvatars requires non-nil people")
	}
	limit, size := opts.Max, opts.Size
	if limit == 0 {
		limit = 4
	}
	if size == 0 {
		size = 28
	}
	following := func(id string) bool { return opts.Following != nil && opts.Following() == id }
	all := ui.NewMemoFunc(func() []Collaborator {
		list := read()
		for _, p := range list {
			if p.ID == "" {
				panic("mujica: Collaborator needs an ID")
			}
		}
		core.Unique(list, collaboratorKey, "mujica: PresenceAvatars")
		return list
	}, nil)
	ui.Effect(func() { all.Get() })
	first := ui.NewMemoFunc(func() []Collaborator { return all.Get()[:min(limit, len(all.Get()))] }, nil)
	rest := ui.NewMemoFunc(func() []Collaborator { return all.Get()[min(limit, len(all.Get())):] }, nil)
	extra := func() int { return len(rest.Get()) }
	label, more := core.Msg("presence_avatars.label"), core.Msg("presence_avatars.more")
	open := ui.NewSignal(false)
	ui.Watch(func() bool { return extra() == 0 }, func(none, _ bool) {
		if none {
			open.Set(false)
		}
	})
	pick := func(id string) {
		unfollow := opts.Following != nil && opts.Following() == id
		open.Set(false)
		slog.Debug("mujica: presence_avatars follow", "id", id, "unfollow", unfollow)
		switch {
		case unfollow && opts.OnUnfollow != nil:
			opts.OnUnfollow()
		case !unfollow && opts.OnFollow != nil:
			opts.OnFollow(id)
		}
	}
	u := core.Density().Unit()
	side := max(size+4, theme.MinHitSize)
	root := ui.Row().Style(s.Align(s.Center), s.Gap(u)).Role(ui.RoleGroup).FocusGroup(ui.Horizontal).
		Label(func() string { return fmt.Sprintf(label, len(all.Get())) })
	return root.Children(func() {
		ui.For(first, collaboratorKey, func(p Collaborator) {
			presenceAvatar(p, size, func() bool { return following(p.ID) }, pick)
		})
		ui.Show(func() bool { return extra() > 0 }, func() {
			b := ui.ButtonBase().Style(s.Size(s.Length(side), s.Length(side)), s.Radius((size+4)/2), presenceStyle()).
				Label(func() string { return fmt.Sprintf(more, extra()) }).OnClick(func() { open.Set(!open.Peek()) })
			b.Children(func() {
				ui.Text(func() string { return fmt.Sprintf("+%d", extra()) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600))
			})
			presenceRing(b, size, func() bool { return false })
			core.CloseBlocked(b, open, nil, func() {
				overlay.Popover(b, open, overlay.PopoverOptions{Label: core.Msg("presence_avatars.others")}, func() {
					row := core.Density().ControlHeight()
					ui.List(rest, collaboratorKey, func(p Collaborator, _ ui.ListRow) {
						ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
							presenceAvatar(p, 24, func() bool { return following(p.ID) }, pick)
							ui.Text(p.Name).Style(s.SingleLine(true))
						})
					}).Style(s.Width(260), s.Dynamic(func() s.Attr { return s.Height(min(240, float32(extra())*row)) }))
				})
			})
		})
	})
}

func collaboratorKey(p Collaborator) string { return p.ID }

// presenceAvatar builds a collaborator button with presence status.
func presenceAvatar(p Collaborator, size float32, following func() bool, pick func(id string)) {
	k := core.Tokens()
	follow, unfollow := core.Msg("presence_avatars.follow"), core.Msg("presence_avatars.unfollow")
	side := max(size+4, theme.MinHitSize)
	b := ui.ButtonBase().Style(s.Size(s.Length(side), s.Length(side)), s.Radius((size+4)/2), presenceStyle()).Tooltip(p.Name).
		Label(func() string {
			if following() {
				return fmt.Sprintf(unfollow, p.Name)
			}
			return fmt.Sprintf(follow, p.Name)
		}).OnClick(func() { pick(p.ID) })
	if p.Away {
		b.Description(core.Msg("presence_avatars.away"))
	}
	b.Children(func() {
		var image func() *ui.Bitmap
		if p.Image != nil {
			image = func() *ui.Bitmap { return p.Image }
		}
		display.Avatar(p.Name, display.AvatarOptions{Image: image, Size: size})
		dot := ui.Box().Style(s.Size(9, 9), s.Radius(4.5), s.Position(s.Absolute), s.Right(0), s.Bottom(0)).Role(ui.RoleNone)
		if p.Away {
			dot.Style(s.Background(k.Surface), s.BorderWidth(1.5), s.BorderColor(k.TextMuted))
		} else {
			dot.Style(s.Background(k.Success), s.BorderWidth(1.5), s.BorderColor(k.Surface))
		}
	})
	presenceRing(b, size, following)
}

// presenceStyle styles the surface and hover of an avatar button.
func presenceStyle() s.Attr {
	k := core.Tokens()
	return s.Of(s.NoShrink(true), s.Background(k.Surface), s.Hover(s.Background(k.SurfaceHover)))
}

// presenceRing draws the focus and following rings.
func presenceRing(b ui.Element, size float32, following func() bool) {
	k := core.Tokens()
	on := ui.NewMemo(following)
	b.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if on.Peek() {
			p.Border(r, k.AccentText, 2, r.W/2)
		}
		if b.FocusVisible() {
			p.FocusRing(r, r.W/2)
		}
	})
	ui.Effect(func() {
		on.Get()
		b.FocusVisible()
		b.Repaint()
	})
}
