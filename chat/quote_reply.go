package chat

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// QuoteReply shows the author and a one-line excerpt of a quoted message; onJump jumps to it.
func QuoteReply(author, excerpt string, onJump func()) ui.Element {
	if author == "" {
		panic("mujica: QuoteReply needs an author")
	}
	if onJump == nil {
		panic(fmt.Sprintf("mujica: QuoteReply %q requires non-nil onJump", author))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	line := strings.Join(strings.Fields(excerpt), " ")
	b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(theme.MinHitSize), s.MaxWidth(420), s.Gap(u*2), s.Padding(u, u*3, u, u*2),
		s.Justify(s.Start), s.Radius(theme.ControlRadius), s.Background(k.SurfaceHover), s.BorderWidth(0, 0, 0, 3), s.BorderColor(k.AccentText),
		s.Hover(s.Background(k.Selection)), core.ColorFade).Label(fmt.Sprintf(core.Msg("quote_reply.label"), author, line))
	b.OnClick(onJump)
	return b.Children(func() {
		ui.Text(author).Style(s.FontWeight(600), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true), s.NoShrink(true))
		ui.Text(line).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
	})
}
