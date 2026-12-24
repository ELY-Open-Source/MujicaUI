package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// ShimmerTextOptions configure a ShimmerText.
type ShimmerTextOptions struct {
	// Active follows: it sweeps the light; false shows plain muted text.
	Active func() bool
}

// ShimmerText sweeps light across a status such as "Thinking".
func ShimmerText[V ui.StringValue](text V, opts ShimmerTextOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: ShimmerText needs text")
	}
	read := core.Str(text)
	shown := func() string {
		v := read()
		if v == "" {
			panic("mujica: ShimmerText needs text")
		}
		return v
	}
	k := core.Tokens()
	c := ui.Current()
	active := option(opts.Active)
	sweep := ui.NewMemo(func() bool { return active() && !c.Preferences().ReduceMotion })
	// The text keeps layout and name; the sweep paints over.
	e := ui.Text(shown).Style(s.SingleLine(true), s.TextColor(func() s.Color {
		if sweep.Get() {
			return s.Transparent
		}
		return k.TextMuted
	}))
	follow(opts.Active, active, func(on, _ bool) {
		if on {
			e.Role(ui.RoleStatus)
		} else {
			e.Role(ui.RoleText)
		}
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !sweep.Peek() {
			return
		}
		p.AnimationFrame()
		runes := []rune(read())
		t := float32(p.Now().UnixMilli()%1800) / 1800
		at := t*float32(len(runes)+6) - 3
		th := p.Theme()
		muted, bright := th.Resolve(k.TextMuted), th.Resolve(k.Text)
		spans := make([]ui.Span, len(runes))
		for i, ch := range runes {
			d := max(0, 1-core.Abs32(float32(i)-at)/3)
			spans[i] = ui.Span{Text: string(ch), Style: s.Of(s.FontSize(th.FontSize), s.TextColor(muted.Mix(bright, d)))}
		}
		p.Clip(r, 0, func() { p.RichText(r.X, r.Y, 0, spans...) })
	})
	ui.Effect(func() {
		sweep.Get()
		read()
		e.Repaint()
	})
	return e
}
