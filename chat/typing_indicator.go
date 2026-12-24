package chat

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// typingPeriod is one cycle of the dots, in milliseconds.
const typingPeriod = 1200

// TypingIndicator shows that name is typing: three fading dots, or static text under reduced motion.
func TypingIndicator[N ui.StringValue](name N) ui.Element {
	if core.IsNil(name) {
		panic("mujica: TypingIndicator requires non-nil name")
	}
	read := core.Str(name)
	who := ui.NewMemo(func() string {
		n := read()
		if n == "" {
			panic("mujica: TypingIndicator needs a name")
		}
		return n
	})
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	label := func() string { return fmt.Sprintf(core.Msg("typing_indicator.label"), who.Get()) }
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Padding(u, u*3), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.AlignSelf(s.Start)).Role(ui.RoleStatus).Label(label)
	return row.Children(func() {
		ui.Show(func() bool { return c.Preferences().ReduceMotion }, func() {
			ui.Text(label).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		}, func() {
			ui.Box().Style(s.Size(30, 12)).Draw(func(p *ui.Painter, r ui.Rect) {
				// Repaints only while shown: the painter asks for the next frame.
				p.AnimationFrame()
				phase := float64(p.Now().UnixMilli()%typingPeriod) / typingPeriod
				for i := range 3 {
					a := 0.35 + 0.65*(0.5+0.5*math.Cos(2*math.Pi*(phase-float64(i)/6)))
					cx := chatSnap(p, r.X+5+float32(i)*10)
					p.Fill(ui.Rect{X: cx - 3, Y: r.Y + r.H/2 - 3, W: 6, H: 6}, k.TextMuted.Alpha(float32(a)), 3)
				}
			})
		})
	})
}
