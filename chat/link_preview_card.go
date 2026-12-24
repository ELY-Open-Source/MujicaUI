package chat

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LinkPreview is a link's metadata, fetched by the caller.
type LinkPreview struct {
	// URL is the link; required.
	URL string
	// Title is required; Description, Site and Thumbnail may be empty.
	Title, Description, Site string
	Thumbnail                ui.ImageSource
}

// LinkPreviewCard shows a link's site, title, description and thumbnail; onOpen opens it.
func LinkPreviewCard(p LinkPreview, onOpen func()) ui.Element {
	if p.URL == "" || p.Title == "" {
		panic("mujica: LinkPreviewCard needs URL and Title")
	}
	if onOpen == nil {
		panic(fmt.Sprintf("mujica: LinkPreviewCard %q requires non-nil onOpen", p.Title))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.MaxWidth(420), s.Gap(u*3), s.Padding(u*2), s.Align(s.Start), s.Justify(s.Start),
		s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).Label(p.Title).Tooltip(p.URL)
	b.OnClick(onOpen)
	return b.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(u)).Children(func() {
			site := p.Site
			if site == "" {
				site = p.URL
			}
			caption := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			ui.Text(site).Style(caption, s.SingleLine(true))
			ui.Text(p.Title).Style(s.FontWeight(600), s.TextColor(k.AccentText), s.MaxLines(2))
			if p.Description != "" {
				ui.Text(p.Description).Style(caption, s.MaxLines(2))
			}
		})
		if p.Thumbnail != nil {
			ui.Image(func() ui.ImageSource { return p.Thumbnail }).Fit(ui.Cover).Style(s.Size(64, 64), s.Radius(theme.ControlRadius), s.NoShrink(true))
		}
	})
}
