package files

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ShareMember is someone the item is shared with.
type ShareMember struct {
	ID, Name, Email string
	Permission      Permission
	// Owner cannot be changed or removed.
	Owner bool
}

// ShareInvite is a new person to share with.
type ShareInvite struct {
	Email      string
	Permission Permission
}

// ShareDialogOptions configure a ShareDialog.
type ShareDialogOptions struct {
	// Title names what is shared.
	Title string
	// Link is the item's address; empty hides the link row.
	Link string
	// Disabled follows and keeps the dialog closed.
	Disabled func() bool
	// OnCopy handles copying the link; nil uses the clipboard.
	OnCopy func(link string)
	// OnCopied runs after the link was copied.
	OnCopied func()
	// OnInvite requests membership.
	OnInvite func(i ShareInvite)
	// OnPermission and OnRemove identify changes already made to members.
	OnPermission, OnRemove func(id string)
	// OnClose runs as the user closes the dialog.
	OnClose func()
}

// ShareDialog manages invitations, permissions, members and copying links.
func ShareDialog(open *ui.Signal[bool], members *ui.Signal[[]ShareMember], opts ShareDialogOptions) {
	if open == nil || members == nil || opts.Title == "" {
		panic("mujica: ShareDialog needs open, members and a Title")
	}
	ui.Effect(func() { shareCheck(members.Get()) })
	site := ui.Box()
	email, perm := ui.NewSignal(""), ui.NewSignal(PermissionView)
	title := fmt.Sprintf(core.Msg("share_dialog.title"), opts.Title)
	u := core.Density().Unit()
	core.CloseBlocked(site, open, opts.Disabled, func() {
		overlay.Dialog(open, overlay.DialogOptions{Title: func() string { return title }, Width: 480, OnClose: opts.OnClose}, func() {
			ui.Column().Style(s.Gap(u * 3)).Children(func() {
				shareInvite(email, perm, opts.OnInvite)
				ui.Text(core.Msg("share_dialog.people")).Style(s.Font(theme.SerifFont), s.FontWeight(600))
				shareMembers(members, opts)
				if opts.Link != "" {
					shareLink(opts)
				}
			})
		})
	})
}

func shareCheck(members []ShareMember) {
	for _, m := range members {
		if m.ID == "" {
			panic("mujica: ShareMember needs an ID")
		}
	}
	core.Unique(members, func(m ShareMember) string { return m.ID }, "mujica: ShareDialog")
}

func shareInvite(email *ui.Signal[string], perm *ui.Signal[Permission], onInvite func(ShareInvite)) {
	u := core.Density().Unit()
	blank := func() bool { return strings.TrimSpace(email.Get()) == "" }
	send := func() {
		address := strings.TrimSpace(email.Peek())
		if address == "" {
			return
		}
		email.Set("")
		slog.Debug("mujica: share_dialog invite")
		if onInvite != nil {
			onInvite(ShareInvite{Email: address, Permission: perm.Peek()})
		}
	}
	ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
		root, _ := input.TextInput(email, input.TextInputOptions{Placeholder: core.Msg("share_dialog.placeholder"),
			Label: core.Msg("share_dialog.invite"), OnSubmit: send})
		root.Style(s.Grow(1), s.MinWidth(0))
		PermissionSelect(perm, PermissionSelectOptions{Label: core.Msg("share_dialog.invitePermission")})
		input.Button(core.Msg("share_dialog.send"), send, input.ButtonOptions{}).Disabled(blank)
	})
}

func shareLink(opts ShareDialogOptions) {
	c := ui.Current()
	u := core.Density().Unit()
	copied := core.Msg("share_dialog.copied")
	layout.Divider(layout.DividerOptions{})
	ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
		ui.Icon(icons.Must("external-link")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(core.Tokens().TextMuted))
		ui.Text(opts.Link).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Selectable()
		input.Button(core.Msg("share_dialog.copy"), func() {
			if opts.OnCopy != nil {
				opts.OnCopy(opts.Link)
			} else {
				c.WriteClipboard(opts.Link)
			}
			c.Announce(copied)
			slog.Debug("mujica: share_dialog copy link")
			if opts.OnCopied != nil {
				opts.OnCopied()
			}
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("copy") }})
	})
}

// shareMembers virtualizes membership permissions and removal actions.
func shareMembers(members *ui.Signal[[]ShareMember], opts ShareDialogOptions) {
	d := core.Density()
	size := ui.Current().Size()
	ids := ui.NewMemoFunc(func() []string {
		var out []string
		for _, m := range members.Get() {
			out = append(out, m.ID)
		}
		return out
	}, slices.Equal)
	byID := ui.NewMemoFunc(func() map[string]ShareMember {
		out := map[string]ShareMember{}
		for _, m := range members.Get() {
			out[m.ID] = m
		}
		return out
	}, nil)
	ui.List(ids, func(id string) string { return id }, func(id string, _ ui.ListRow) {
		shareRow(members, byID.Peek()[id], byID, opts)
	}).Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
		return s.Height(min(float32(len(ids.Get()))*(d.ControlHeight()+d.Unit()), max(28, size.Get().Height*0.4)))
	}))
}

// shareRow is one member; m is the member as the row is made.
func shareRow(members *ui.Signal[[]ShareMember], m ShareMember, byID *ui.Memo[map[string]ShareMember], opts ShareDialogOptions) {
	k, d := core.Tokens(), core.Density()
	id, last := m.ID, m
	now := func() ShareMember {
		// A row on its way out keeps what it showed.
		if v, ok := byID.Get()[id]; ok {
			last = v
		}
		return last
	}
	name := func() string { return now().Name }
	ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(d.ControlHeight())).Children(func() {
		display.Avatar(name, display.AvatarOptions{Size: 28})
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(name).Style(s.SingleLine(true))
			ui.Show(func() bool { return now().Email != "" }, func() {
				ui.Text(func() string { return now().Email }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			})
		})
		ui.DynamicOn(func() bool { return now().Owner }, func(owner bool) {
			if owner {
				ui.Text(core.Msg("share_dialog.owner")).Style(s.TextColor(k.TextMuted))
				return
			}
			shareActions(members, now, opts)
		})
	})
}

// shareActions change a member's permission or remove them.
func shareActions(members *ui.Signal[[]ShareMember], now func() ShareMember, opts ShareDialogOptions) {
	start := ui.Untrack(now)
	id := start.ID
	perm := ui.NewSignal(start.Permission)
	ui.Watch(func() Permission { return now().Permission }, func(p, _ Permission) { perm.Set(p) })
	ui.DynamicOn(func() string { return now().Name }, func(name string) {
		PermissionSelect(perm, PermissionSelectOptions{Label: name}).OnChange(func() {
			list := slices.Clone(members.Peek())
			if i := slices.IndexFunc(list, func(m ShareMember) bool { return m.ID == id }); i >= 0 {
				list[i].Permission = perm.Peek()
				members.Set(list)
				if opts.OnPermission != nil {
					opts.OnPermission(id)
				}
			}
		})
		core.IconAction(icons.Must("x"), fmt.Sprintf(core.Msg("share_dialog.remove"), name), func() {
			members.Set(slices.DeleteFunc(slices.Clone(members.Peek()), func(m ShareMember) bool { return m.ID == id }))
			slog.Debug("mujica: share_dialog remove")
			if opts.OnRemove != nil {
				opts.OnRemove(id)
			}
		})
	})
}
