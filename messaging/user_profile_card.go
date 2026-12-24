package messaging

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// UserProfile is the person a UserProfileCard shows.
type UserProfile struct {
	// Name is required.
	Name     string
	Image    *ui.Bitmap
	Presence PresenceStatus
	// Status is a custom status line, as "In a rehearsal".
	Status string
	// Role, as "Admin"; empty shows none.
	Role string
	// About is a short description.
	About string
}

// UserProfileCardOptions configure a UserProfileCard.
type UserProfileCardOptions struct {
	// Actions builds buttons at the bottom, as Message or Call.
	Actions func()
	// Width is the card's width; zero means 300.
	Width float32
}

// UserProfileCard displays identity, presence, role and action slots.
func UserProfileCard(prof func() UserProfile, opts UserProfileCardOptions) ui.Element {
	if prof == nil {
		panic("mujica: UserProfileCard requires non-nil prof")
	}
	if opts.Width < 0 {
		panic("mujica: UserProfileCard Width must not be negative")
	}
	w := opts.Width
	if w == 0 {
		w = 300
	}
	at := ui.NewMemo(func() UserProfile {
		p := prof()
		if p.Name == "" {
			panic("mujica: UserProfileCard needs a Name")
		}
		return p
	})
	k := core.Tokens()
	u := core.Density().Unit()
	heading := core.Msg("user_profile_card.label")
	name := func() string { return at.Get().Name }
	presence := func() PresenceStatus { return at.Get().Presence }
	card := ui.Column().Style(s.Width(w), s.Padding(u*4), s.Gap(u*3), s.Radius(theme.CardRadius), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleGroup).Label(func() string { return heading + ": " + name() })
	return card.Children(func() {
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.NoShrink(true)).Children(func() {
				display.Avatar(name, display.AvatarOptions{Image: func() *ui.Bitmap { return at.Get().Image }, Size: 56})
				ui.Box().Style(s.Position(s.Absolute), s.Right(-1), s.Bottom(-1), s.Padding(2), s.Radius(8), s.Background(k.Surface)).Children(func() {
					OnlineStatus(presence, OnlineStatusOptions{HideText: true, Size: 12})
				})
			})
			ui.Column().Style(s.Gap(u), s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text(name).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.SingleLine(true))
				ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					OnlineStatus(presence, OnlineStatusOptions{})
					ui.Show(func() bool { return at.Get().Role != "" }, func() {
						display.Badge(display.BadgeOptions{Text: func() string { return at.Get().Role }, Tone: display.BadgeNeutral}, nil)
					})
				})
			})
		})
		ui.Show(func() bool { return at.Get().Status != "" }, func() {
			ui.Text(func() string { return at.Get().Status }).Style(s.MaxLines(2))
		})
		ui.Show(func() bool { return at.Get().About != "" }, func() {
			ui.Text(func() string { return at.Get().About }).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.MaxLines(4))
		})
		if opts.Actions != nil {
			ui.Box().Style(s.Height(1), s.Background(k.Border))
			ui.Row().Style(s.Gap(u*2), s.Wrap(true)).Children(opts.Actions)
		}
	})
}
