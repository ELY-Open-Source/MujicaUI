package display

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TagOptions configure a Tag; zero is a plain label.
type TagOptions struct {
	// Icon names an icon shown before the label.
	Icon string
	// OnClick, when set, makes the label a button that runs it.
	OnClick func()
	// OnClose, when set, adds a remove button; Delete and Backspace on a clickable label run it too.
	OnClose func()
}

var tagCloseLook = s.Of(
	s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	s.Pressed(s.Background(s.Palette.Selection), s.TextColor(s.Palette.Text)))

// Tag shows a label; click and remove are separate stops.
func Tag[L ui.StringValue](label L, opts TagOptions) ui.Element {
	needsLabel(label, "mujica: Tag needs a label")
	name, u := core.Str(label), core.Density().Unit()
	remove := func() {
		slog.Debug("mujica: tag close", "label", ui.Untrack(name))
		opts.OnClose()
	}
	return ui.Row().Style(s.MinHeight(theme.MinHitSize), s.Radius(theme.ControlRadius), s.Background(s.Palette.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(core.Tokens().Border), s.NoShrink(true)).Children(func() {
		main := ui.Row()
		if opts.OnClick != nil {
			main = ui.ButtonBase().Label(label).OnClick(func() {
				slog.Debug("mujica: tag click", "label", ui.Untrack(name))
				opts.OnClick()
			}).Style(s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.Selection)), core.ColorFade)
		}
		main.Style(s.Gap(u*1.5), s.Padding(0, u*2), s.Height(s.Fill), s.Radius(theme.ControlRadius), s.TextColor(s.Palette.Text))
		if opts.OnClose != nil {
			main.Style(s.Padding(0, u, 0, u*2))
		}
		main.Children(func() {
			if opts.Icon != "" {
				Icon(opts.Icon, IconOptions{Size: 14})
			}
			ui.Text(label).Style(s.FontSize(core.FontSize(theme.BodySize-1)), s.SingleLine(true))
		})
		if opts.OnClose == nil {
			return
		}
		if opts.OnClick != nil {
			main.OnShortcut(0, ui.KeyDelete, remove).OnShortcut(0, ui.KeyBackspace, remove)
		}
		text := core.Msg("tag.remove")
		ui.ButtonBase().Style(tagCloseLook, core.ColorFade).Label(func() string { return fmt.Sprintf(text, name()) }).
			OnClick(remove).Children(func() { Icon("x", IconOptions{Size: 12}) })
	})
}
