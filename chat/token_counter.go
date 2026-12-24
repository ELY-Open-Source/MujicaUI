package chat

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// tokenWarnShare sets the warning threshold.
const tokenWarnShare = 0.9

// tokenState is what a TokenCounter shows.
type tokenState struct{ used, limit int }

// TokenCounter displays estimates, limits and threshold warnings.
func TokenCounter(used, limit func() int) ui.Element {
	if used == nil {
		panic("mujica: TokenCounter requires non-nil used")
	}
	if limit == nil {
		panic("mujica: TokenCounter requires non-nil limit")
	}
	at := ui.NewMemo(func() tokenState {
		t := tokenState{used(), limit()}
		if t.used < 0 || t.limit <= 0 {
			panic("mujica: TokenCounter needs used >= 0 and limit > 0")
		}
		return t
	})
	k := core.Tokens()
	u := core.Density().Unit()
	over := func() bool { t := at.Get(); return t.used > t.limit }
	near := func() bool { t := at.Get(); return float64(t.used) >= tokenWarnShare*float64(t.limit) }
	label := func() string {
		t := at.Get()
		text := fmt.Sprintf(core.Msg("token_counter.label"), tokenThousands(t.used), tokenThousands(t.limit))
		if over() {
			text += ", " + fmt.Sprintf(core.Msg("token_counter.over"), tokenThousands(t.used-t.limit))
		}
		return text
	}
	row := ui.Row().Style(s.Gap(u), s.Align(s.Center), s.NoShrink(true), s.TextColor(k.TextMuted),
		s.When(near, s.TextColor(k.Warning)), s.When(over, s.TextColor(k.Danger))).Role(ui.RoleStatus).Label(label)
	return row.Children(func() {
		ui.Show(near, func() {
			ui.Icon(func() *ui.SVG {
				if over() {
					return icons.Must("circle-alert")
				}
				return icons.Must("triangle-alert")
			}).Style(s.Size(12, 12))
		})
		ui.Text(func() string { t := at.Get(); return "≈ " + tokenThousands(t.used) + " / " + tokenThousands(t.limit) }).
			Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
	})
}

// tokenThousands writes n with comma thousands separators.
func tokenThousands(n int) string {
	t := strconv.Itoa(n)
	for i := len(t) - 3; i > 0; i -= 3 {
		t = t[:i] + "," + t[i:]
	}
	return t
}
