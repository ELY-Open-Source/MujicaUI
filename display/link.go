package display

import (
	"fmt"
	"log/slog"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LinkOptions configure a Link; nil or empty URL means in-app action.
type LinkOptions struct {
	// URL follows and opens in the browser; paths go to the router.
	URL func() string
	// Error follows: the caller's open failure, shown below the link.
	Error func() string
	// OnClick runs on each activation, except on a path: MyGo's router takes that one.
	OnClick func()
}

// linkTarget is a checked URL; one that is not ok opens nothing.
type linkTarget struct {
	url          string
	external, ok bool
}

// Link is underlined text; malformed URLs show an error instead.
func Link[L ui.StringValue](label L, opts LinkOptions) ui.Element {
	needsLabel(label, "mujica: Link needs a label")
	c, k, u, invalid := ui.Current(), core.Tokens(), core.Density().Unit(), core.Msg("link.invalid")
	address, failure := optional(opts.URL), optional(opts.Error)
	to := ui.NewMemo(func() linkTarget {
		raw := address()
		external, ok := linkCheck(raw)
		return linkTarget{raw, external && ok, ok}
	})
	problem := ui.NewMemo(func() string {
		if text := failure(); text != "" {
			return text
		}
		if t := to.Get(); t.url != "" && !t.ok {
			return fmt.Sprintf(invalid, t.url)
		}
		return ""
	})
	// Only MyGo's own handler reaches the router, so a path makes the link anew.
	path := func() string {
		if t := to.Get(); t.ok && !t.external {
			return t.url
		}
		return ""
	}
	open := func() {
		t := to.Peek()
		if t.external {
			c.OpenURL(t.url)
		}
		slog.Debug("mujica: link activate", "url", t.url, "opened", t.external)
		if opts.OnClick != nil {
			opts.OnClick()
		}
	}
	lit := s.TextColor(k.Text)
	return ui.Column().Style(s.Gap(u), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(u)).Children(func() {
			ui.DynamicOn(path, func(path string) {
				l := ui.Link(label, path).Error(problem)
				if path == "" {
					l.OnClick(open)
				}
				l.Style(s.Underline(true), s.DecorationThickness(1), s.Radius(theme.ControlRadius), s.TextColor(k.AccentText),
					s.Hover(lit), s.Pressed(lit))
			})
			ui.Show(func() bool { return to.Get().external }, func() {
				Icon("external-link", IconOptions{Size: 12, Tone: IconAccent})
			})
		})
		ui.Text(problem).Hidden(func() bool { return problem.Get() == "" }).
			Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)))
	})
}

// linkCheck reports whether raw has a scheme and is openable.
func linkCheck(raw string) (external, ok bool) {
	p, err := url.Parse(raw)
	if err != nil {
		return false, false
	}
	switch p.Scheme {
	case "":
		return false, p.Path != "" || p.RawQuery != ""
	case "http", "https":
		return true, p.Host != ""
	}
	return true, p.Opaque != "" || p.Host != "" || p.Path != ""
}
