package input

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BannerOptions configure a Banner.
type BannerOptions struct {
	// Severity follows; nil is SeverityInfo.
	Severity func() core.Severity
	// Action follows and labels a button after the message; empty shows none.
	Action func() string
	// OnAction runs on a click of that button.
	OnAction func()
}

// Banner is a full-width notice for the top of a page; a non-nil open adds a close button, which OnChange hears.
func Banner[M ui.StringValue](open *ui.Signal[bool], message M, opts BannerOptions) ui.Element {
	const wordless = "mujica: Banner needs a message"
	if core.IsNil(message) {
		panic(wordless)
	}
	read := core.Str(message)
	text := ui.NewMemo(func() string {
		if read() == "" {
			panic(wordless)
		}
		return read()
	})
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	severity, action := ui.NewMemo(optional(opts.Severity)), optional(opts.Action)
	tone := func() s.Color {
		c, _ := core.SeverityLook(k, severity.Get())
		return c
	}
	icon := func() *ui.SVG {
		_, svg := core.SeverityLook(k, severity.Get())
		return svg
	}
	name := func() string { return core.Msg("alert." + severity.Get().String()) }
	shown := func() bool { return open == nil || open.Get() }
	bannerAnnounce(shown, severity.Get, func() string { return name() + ": " + text.Get() })
	bar := ui.Row().Style(s.Width(s.Fill), s.MinHeight(d.ControlHeight()+2*u), s.Gap(u*3), s.Padding(u*2, u*3, u*2, u*4), s.Background(k.Surface)).
		Role(ui.RoleGroup).Label(name).Hidden(func() bool { return !shown() })
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		c := ui.Untrack(tone)
		p.Fill(r, c.Alpha(0.08), 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: r.W, H: 2}, c, 0)
	})
	ui.Effect(func() {
		severity.Get()
		bar.Repaint()
	})
	return bar.Children(func() {
		ui.Icon(icon).Style(iconSize(20), s.TextColor(tone))
		ui.Text(text).Style(s.TextColor(k.Text), s.Grow(1), s.MinWidth(0), s.LineHeight(theme.LineHeight))
		ui.Show(func() bool { return action() != "" }, func() {
			Button(action, func() {
				slog.Debug("mujica: banner action", "severity", severity.Peek())
				if opts.OnAction != nil {
					opts.OnAction()
				}
			}, ButtonOptions{Variant: func() ButtonVariant { return Outline }})
		})
		if open != nil {
			core.IconAction(icons.Must("x"), core.Msg("alert.close"), func() {
				slog.Debug("mujica: banner closed", "severity", severity.Peek())
				open.Set(false)
				bar.SetChanged()
			})
		}
	})
}

// bannerAnnounce tells assistive technology a warning or an error once for each time the banner shows.
func bannerAnnounce(shown func() bool, severity func() core.Severity, news func() string) {
	type state struct {
		shown bool
		news  string
	}
	c, said := ui.Current(), ""
	ui.Watch(func() state {
		if !shown() || severity() < core.SeverityWarning {
			return state{shown: shown()}
		}
		return state{true, news()}
	}, func(now, _ state) {
		switch {
		case !now.shown:
			said = ""
		case now.news != "" && now.news != said:
			said = now.news
			c.Announce(said)
		}
	})
}
