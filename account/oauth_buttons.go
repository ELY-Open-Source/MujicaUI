package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// OAuthProvider is a sign-in provider; icons are plain, not trademarks.
type OAuthProvider struct {
	ID, Name string
	Icon     *ui.SVG
}

// OAuthButtonsOptions configure OAuthButtons.
type OAuthButtonsOptions struct {
	// Pending follows: the provider signing in; the others are blocked.
	Pending func() string
}

// OAuthButtons offers a button per provider; the caller signs in.
func OAuthButtons[V ui.ListValue[OAuthProvider]](providers V, onChoose func(id string), opts OAuthButtonsOptions) ui.Element {
	if core.IsNil(providers) {
		panic("mujica: OAuthButtons needs providers")
	}
	if onChoose == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "OAuthButtons", "onChoose"))
	}
	read := core.List[OAuthProvider](providers)
	if len(ui.Untrack(read)) == 0 {
		panic("mujica: OAuthButtons needs providers")
	}
	id := func(p OAuthProvider) string { return p.ID }
	pending := func() string {
		if opts.Pending == nil {
			return ""
		}
		return opts.Pending()
	}
	d, k := core.Density(), core.Tokens()
	continueWith := core.Msg("oauth_buttons.continue")
	return ui.Column().Style(s.Gap(d.Unit()*2), s.Width(340), s.Align(s.Stretch)).Children(func() {
		ui.For(func() []OAuthProvider {
			all := read()
			for _, p := range all {
				if p.ID == "" || p.Name == "" {
					panic("mujica: OAuthProvider needs an ID and a Name")
				}
			}
			core.Unique(all, id, "mujica: OAuthButtons")
			return all
		}, id, func(p OAuthProvider) {
			blocked := func() bool { return pending() != "" && pending() != p.ID }
			o := input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary },
				Loading: func() bool { return pending() == p.ID }}
			if p.Icon != nil {
				o.Icon = func() *ui.SVG { return p.Icon }
			}
			input.Button(fmt.Sprintf(continueWith, p.Name), func() {
				if pending() == "" {
					slog.Debug("mujica: oauth_buttons chosen", "provider", p.ID)
					onChoose(p.ID)
				}
			}, o).AccessDisabled(blocked).
				Style(s.When(blocked, s.Opacity(0.5), s.Hover(s.Background(k.Surface)), s.Pressed(s.Background(k.Surface))))
		})
	})
}
