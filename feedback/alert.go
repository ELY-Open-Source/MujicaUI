package feedback

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AlertOptions configure an Alert.
type AlertOptions struct {
	Severity core.Severity
	// Title goes above the message in bold; empty shows none.
	Title string
	// Action labels a button at the end; empty shows none.
	Action string
	// OnAction runs as the user clicks the Action button.
	OnAction func()
}

// Alert shows an inline message; a non-nil open adds a dismiss button that clears it, which OnChange hears.
func Alert[M ui.StringValue](open *ui.Signal[bool], message M, opts AlertOptions) ui.Element {
	if core.IsNil(message) {
		panic("mujica: Alert needs a message")
	}
	text := core.Str(message)
	said := func() string {
		m := text()
		if m == "" {
			panic("mujica: Alert needs a message")
		}
		return m
	}
	k := core.Tokens()
	u := core.Density().Unit()
	tone, icon := core.SeverityLook(k, opts.Severity)
	name := core.Msg("alert." + opts.Severity.String())
	shown := func() bool { return open == nil || open.Get() }
	c := ui.Current()
	// Warnings and errors are read out when they appear or change.
	var src any = message
	if open != nil {
		src = open
	}
	follow(src, func() string {
		if !shown() {
			return ""
		}
		return name + ": " + said()
	}, func(news, _ string) {
		if news != "" && opts.Severity >= core.SeverityWarning {
			c.Announce(news)
		}
	})
	box := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(u*3), s.Padding(u*3, u*3, u*3, u*4),
		s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Overflow(s.Clip)).
		Role(ui.RoleGroup).Label(name)
	box.Hidden(func() bool { return !shown() })
	// A bar in the severity color along the leading edge.
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, tone, 0)
	})
	return box.Children(func() {
		ui.Icon(icon).Style(s.Size(20, 20), s.TextColor(tone), s.Margin(1, 0, 0, 0), s.AlignSelf(s.Start))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u)).Children(func() {
			if opts.Title != "" {
				ui.Text(opts.Title).Style(s.FontWeight(s.Bold), s.TextColor(k.Text))
			}
			ui.Text(said).Style(s.TextColor(k.Text), s.LineHeight(theme.LineHeight))
			if opts.Action != "" {
				ui.Row().Style(s.Margin(u, 0, 0, 0)).Children(func() {
					input.Button(opts.Action, func() {
						slog.Debug("mujica: alert action", "severity", opts.Severity, "action", opts.Action)
						if opts.OnAction != nil {
							opts.OnAction()
						}
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Outline }})
				})
			}
		})
		if open != nil {
			core.IconAction(icons.Must("x"), core.Msg("alert.close"), func() {
				slog.Debug("mujica: alert closed", "severity", opts.Severity)
				open.Set(false)
				box.SetChanged()
			}).Style(s.Margin(-u, -u, -u, 0))
		}
	})
}
