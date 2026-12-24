package chat

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScrollToBottomButton shows while away is true, with the unread count; onClick returns to the end.
func ScrollToBottomButton(away func() bool, unread func() int, onClick func()) ui.Element {
	if away == nil {
		panic("mujica: ScrollToBottomButton requires non-nil away")
	}
	if unread == nil {
		panic("mujica: ScrollToBottomButton requires non-nil unread")
	}
	if onClick == nil {
		panic("mujica: ScrollToBottomButton requires non-nil onClick")
	}
	count := ui.NewMemo(func() int {
		n := unread()
		if n < 0 {
			panic("mujica: ScrollToBottomButton unread must not be negative")
		}
		return n
	})
	k := core.Tokens()
	u := core.Density().Unit()
	label := func() string {
		if n := count.Get(); n > 0 {
			return fmt.Sprintf(core.Msg("scroll_to_bottom_button.unread"), n)
		}
		return core.Msg("scroll_to_bottom_button.label")
	}
	wrap := ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(u*3), s.Justify(s.Center)).PassThrough(true)
	return wrap.Children(func() {
		ui.Show(away, func() {
			ui.Box().Style(s.Enter(s.Opacity(0)), core.Motion(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration, Ease: ui.EaseOut}})).Children(func() {
				b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize),
					s.Padding(0, u*3), s.Gap(u*2), s.Radius(theme.MinHitSize/2), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
					s.TextColor(k.Text), s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.14)}), s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).Label(label)
				b.OnClick(onClick)
				b.Children(func() {
					ui.Icon(icons.Must("arrow-down")).Style(s.Size(16, 16))
					ui.Show(func() bool { return count.Get() > 0 }, func() {
						ui.Text(func() string { return fmt.Sprint(count.Get()) }).Style(s.FontFeatures("tnum"), s.FontWeight(600), s.TextColor(k.AccentText), s.SingleLine(true))
					})
				})
			})
		})
	})
}
