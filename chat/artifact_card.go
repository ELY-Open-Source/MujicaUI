package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ArtifactCardOptions configure an ArtifactCard. Title is required.
type ArtifactCardOptions struct {
	Kind  agent.ArtifactKind
	Title string
	// Detail is a short fact, such as "Go, 120 lines".
	Detail func() string
	// Streaming shows the artifact is still being written.
	Streaming func() bool
}

var artifactKinds = [3]struct{ icon, name string }{
	{"file", "artifact_card.code"}, {"file-text", "artifact_card.document"}, {"layout-grid", "artifact_card.web"},
}

// ArtifactCard stands for an artifact; activating asks to open it with onOpen.
func ArtifactCard(onOpen func(), opts ArtifactCardOptions) ui.Element {
	if opts.Title == "" {
		panic("mujica: ArtifactCard needs a Title")
	}
	if opts.Kind < agent.ArtifactCode || opts.Kind > agent.ArtifactWeb {
		panic("mujica: ArtifactCard Kind out of range")
	}
	if onOpen == nil {
		panic(fmt.Sprintf("mujica: ArtifactCard %q requires non-nil onOpen", opts.Title))
	}
	k := core.Tokens()
	d := core.Density()
	kind := artifactKinds[opts.Kind]
	root := ui.Row().Style(s.NoShrink(true))
	return root.Children(func() {
		b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(260), s.MaxWidth(420), s.MinHeight(56), s.Padding(d.Unit()*2, d.Unit()*3),
			s.Gap(d.Unit()*3), s.Justify(s.Start), s.Radius(theme.CardRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
			s.BorderColor(k.ControlBorder), s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).Label(core.Msg(kind.name) + ": " + opts.Title)
		b.OnClick(func() {
			slog.Debug("mujica: artifact_card open", "kind", opts.Kind)
			onOpen()
		})
		b.Children(func() {
			ui.Box().Style(s.Size(36, 36), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius), s.Background(k.Selection)).Children(func() {
				ui.Icon(icons.Must(kind.icon)).Style(s.Size(18, 18), s.TextColor(k.AccentText))
			})
			caption := s.FontSize(core.FontSize(theme.CaptionSize))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(opts.Title).Style(s.SingleLine(true), s.FontWeight(700), s.TextColor(k.Text))
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Children(func() {
					ui.Text(func() string {
						detail := core.Msg(kind.name)
						if opts.Detail != nil {
							if more := opts.Detail(); more != "" {
								detail += " · " + more
							}
						}
						return detail
					}).Style(s.SingleLine(true), caption, s.TextColor(k.TextMuted))
					if opts.Streaming != nil {
						ui.Show(opts.Streaming, func() {
							core.Spinner(core.SpinnerOptions{Size: 12, Label: func() string { return core.Msg("artifact_card.writing") }})
						})
					}
				})
			})
			ui.Text(core.Msg("artifact_card.open")).Style(caption, s.TextColor(k.AccentText), s.NoShrink(true))
			ui.Icon(icons.Must("chevron-right")).Style(s.Size(14, 14), s.TextColor(k.AccentText))
		})
	})
}
