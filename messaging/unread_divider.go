package messaging

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// UnreadDivider marks where unread messages begin; count zero shows "New".
func UnreadDivider(count func() int) ui.Element {
	if count == nil {
		panic("mujica: UnreadDivider requires non-nil count")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	fresh, many := core.Msg("unread_divider.new"), core.Msg("unread_divider.count")
	text := ui.NewMemo(func() string {
		n := count()
		if n < 0 {
			panic("mujica: UnreadDivider count must not be negative")
		}
		if n == 0 {
			return fresh
		}
		return fmt.Sprintf(many, n)
	})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(u*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize)).Role(ui.RoleStatus).Label(text)
	return row.Children(func() {
		line := func() { ui.Box().Style(s.Height(1), s.Grow(1), s.Background(k.Danger)) }
		line()
		ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.TextColor(k.Danger), s.SingleLine(true),
			s.Padding(0, u*2), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Danger))
		line()
	})
}
