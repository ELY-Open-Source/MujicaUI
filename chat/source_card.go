package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SourceCard displays source metadata; a click runs onOpen. Selection and an edge mark identify active or hovered sources.
func SourceCard(n int, src Source, st *CitationState, onOpen func()) ui.Element {
	if n < 1 || st == nil || src.Title == "" || src.URL == "" {
		panic("mujica: SourceCard needs n >= 1, a state and a Source with Title and URL")
	}
	if onOpen == nil {
		panic(fmt.Sprintf("mujica: SourceCard %q requires non-nil onOpen", src.Title))
	}
	k := core.Tokens()
	u := core.Density().Unit()
	lit := func() bool { return st.lit(n) }
	b := ui.ButtonBase().Label(fmt.Sprintf(core.Msg("source_card.open"), src.Title)).Tooltip(src.URL)
	b.Style(s.Padding(u*2, u*3), s.Align(s.Start), s.Justify(s.Start), s.Radius(theme.CardRadius), core.ColorFade,
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.When(lit, s.Background(k.Selection), s.BorderWidth(theme.BorderWidth, theme.BorderWidth, theme.BorderWidth, 3), s.BorderColor(k.AccentText)))
	st.track(b, n)
	b.OnClick(func() {
		slog.Debug("mujica: source_card open", "n", n)
		onOpen()
	})
	return b.Children(func() { sourceSummary(n, src) })
}
