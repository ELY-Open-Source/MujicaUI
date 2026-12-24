package messaging

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// QuotedText folds or expands one level of quoted text.
func QuotedText[V ui.StringValue](text V, open *ui.Signal[bool]) ui.Element {
	if core.IsNil(text) {
		panic("mujica: QuotedText requires non-nil text")
	}
	if open == nil {
		panic("mujica: QuotedText requires non-nil open")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	read, hide, one, many := core.Str(text), core.Msg("quoted_text.hide"), core.Msg("quoted_text.showOne"), core.Msg("quoted_text.show")
	body := ui.NewMemo(func() string { return QuoteStrip(read()) })
	title := func() string {
		n := strings.Count(body.Get(), "\n") + 1
		switch {
		case open.Get():
			return hide
		case n == 1:
			return one
		}
		return fmt.Sprintf(many, n)
	}
	return data.Collapsible(open, data.CollapsibleOptions{Title: title}, func() {
		ui.Text(body).Selectable().FocusRing(false).Style(s.TextColor(k.TextMuted), s.LineHeight(theme.LineHeight),
			s.Padding(0, 0, 0, u*3), s.BorderWidth(0, 0, 0, 2), s.BorderColor(k.Border))
	})
}

// QuoteStrip removes one quote prefix from each line.
func QuoteStrip(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, l := range lines {
		l = strings.TrimPrefix(l, ">")
		lines[i] = strings.TrimPrefix(l, " ")
	}
	return strings.Join(lines, "\n")
}
