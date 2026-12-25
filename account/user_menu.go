package account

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

// UserStatus is the presence a user shows to others.
type UserStatus int

const (
	UserStatusOnline UserStatus = iota
	UserStatusAway
	UserStatusBusy
	UserStatusInvisible
)

// UserMenuOptions configure a UserMenu. Name is required.
type UserMenuOptions struct {
	Name, Email string
	// Avatar follows; nil shows initials.
	Avatar func() *ui.Bitmap
	// OnSettings runs as the user asks for the settings.
	OnSettings func()
	// OnSignOut runs as the user asks to sign out.
	OnSignOut func()
}

// UserMenu opens presence, settings and sign-out actions.
func UserMenu(status *ui.Signal[UserStatus], opts UserMenuOptions) ui.Element {
	if opts.Name == "" {
		panic("mujica: UserMenu needs a Name")
	}
	if status == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "UserMenu", opts.Name, "status signal"))
	}
	shown := ui.NewMemo(func() UserStatus {
		v := status.Get()
		if v < UserStatusOnline || v > UserStatusInvisible {
			panic(fmt.Sprintf("mujica: UserMenu status %d is unknown", v))
		}
		return v
	})
	k := core.Tokens()
	words := map[UserStatus]string{}
	for v := UserStatusOnline; v <= UserStatusInvisible; v++ {
		words[v] = core.Msg(fmt.Sprintf("user_menu.status%d", v))
	}
	label := core.Msg("user_menu.label")
	open := ui.NewSignal(false)
	b := ui.ButtonBase().Role(ui.RoleMenuButton).Style(s.Size(36, 36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center)).
		Label(func() string { return fmt.Sprintf(label, opts.Name, words[shown.Get()]) })
	show := func() { open.Set(true) }
	b.OnClick(show).OnShortcut(0, ui.KeyDown, show)
	b.Children(func() { display.Avatar(opts.Name, display.AvatarOptions{Image: opts.Avatar, Size: 32}) })
	b.DrawOver(func(p *ui.Painter, rect ui.Rect) { userMenuDot(p, k, rect.X+rect.W-6, rect.Y+rect.H-6, status.Peek()) })
	ui.Effect(func() { shown.Get(); b.Repaint() })
	run := func(choice string, fn func()) func() {
		return func() {
			slog.Debug("mujica: user_menu chose", "choice", choice)
			if fn != nil {
				fn()
			}
		}
	}
	overlay.PopupMenuOpen(b, open, func(m *overlay.PopupMenu) {
		head := opts.Name
		if opts.Email != "" {
			head += " · " + opts.Email
		}
		m.Group(head, func() {
			for v := UserStatusOnline; v <= UserStatusInvisible; v++ {
				on := ui.NewSignal(v == status.Peek())
				ui.Watch(shown.Get, func(now, _ UserStatus) { on.Set(v == now) })
				m.Check(words[v], on, overlay.PopupMenuItemOptions{}).OnChange(func() {
					if v != status.Peek() {
						status.Set(v)
						b.SetChanged()
						slog.Debug("mujica: user_menu status", "status", v)
					}
				})
			}
		})
		m.Separator()
		m.Item(core.Msg("user_menu.settings"), overlay.PopupMenuItemOptions{}, run("settings", opts.OnSettings))
		m.Item(core.Msg("user_menu.sign_out"), overlay.PopupMenuItemOptions{}, run("sign_out", opts.OnSignOut))
	})
	return b
}

// userMenuDot distinguishes presence using shapes and colors.
func userMenuDot(p *ui.Painter, k theme.Tokens, cx, cy float32, v UserStatus) {
	const d = 11
	r := ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}
	p.Fill(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: d + 4, H: d + 4}, k.Surface, d)
	switch v {
	case UserStatusOnline:
		p.Fill(r, k.Success, d)
	case UserStatusAway:
		p.Border(r, k.Warning, 3, d)
	case UserStatusBusy:
		p.Fill(r, k.Danger, d)
		p.Fill(ui.Rect{X: r.X + 2.5, Y: cy - 1, W: d - 5, H: 2}, k.Surface, 0)
	default:
		p.Border(r, k.TextMuted, 1.5, d)
	}
}
