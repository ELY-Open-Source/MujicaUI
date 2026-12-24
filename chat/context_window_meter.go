package chat

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ContextSegment describes one part of the context window.
type ContextSegment struct {
	// ID identifies the segment; required, unique.
	ID     string
	Label  string
	Tokens int
}

// ContextWindowMeterOptions configure a ContextWindowMeter.
type ContextWindowMeterOptions struct {
	// Warn sets the warning threshold; zero means 0.8.
	Warn float64
}

// ContextWindowMeter displays segmented usage and threshold warnings. Palette colors and shaped legend markers identify segments.
func ContextWindowMeter[V ui.ListValue[ContextSegment]](segments V, limit int, opts ContextWindowMeterOptions) ui.Element {
	if limit <= 0 || opts.Warn < 0 || opts.Warn > 1 {
		panic("mujica: ContextWindowMeter needs limit > 0 and 0 <= Warn <= 1")
	}
	if core.IsNil(segments) {
		panic("mujica: ContextWindowMeter requires non-nil segments")
	}
	read := core.List[ContextSegment](segments)
	key := func(sg ContextSegment) string { return sg.ID }
	segs := ui.NewMemoFunc(func() []ContextSegment {
		list := read()
		for _, sg := range list {
			if sg.Label == "" || sg.Tokens < 0 {
				panic("mujica: ContextSegment needs a Label and non-negative Tokens")
			}
		}
		core.Unique(list, key, "mujica: ContextWindowMeter")
		return list
	}, func(_, _ []ContextSegment) bool { return false })
	warn := opts.Warn
	if warn == 0 {
		warn = 0.8
	}
	used := func() int {
		total := 0
		for _, sg := range segs.Get() {
			total += sg.Tokens
		}
		return total
	}
	share := func() float64 { return float64(used()) / float64(limit) }
	pct := func() int { return int(math.Round(share() * 100)) }
	k := core.Tokens()
	u := core.Density().Unit()
	small := s.FontSize(core.FontSize(theme.CaptionSize))
	summary := func() string {
		return fmt.Sprintf(core.Msg("context_window_meter.used"), tokenThousands(used()), tokenThousands(limit), pct())
	}
	col := ui.Column().Style(s.Gap(u*2), s.MinWidth(200)).Role(ui.RoleMeter).Label(core.Msg("context_window_meter.label")).Description(summary)
	return col.Children(func() {
		ui.Row().Style(s.Gap(u * 2)).Children(func() {
			ui.Text(core.Msg("context_window_meter.label")).Style(s.FontWeight(600), s.Grow(1), s.SingleLine(true))
			ui.Text(summary).Style(small, s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
		bar := ui.Box().Style(s.Height(10), s.Radius(theme.ControlRadius), s.Background(k.Border), s.Overflow(s.Clip))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X
			all := ui.Untrack(segs.Get)
			for i, sg := range all {
				w := r.W * float32(min(float64(sg.Tokens)/float64(limit), 1))
				w = min(w, r.X+r.W-x)
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, internal.Palette(core.Resolved())[i%6], 0)
				x += w
				// A surface gap parts neighbouring segments.
				if i < len(all)-1 && w > 0 {
					p.Fill(ui.Rect{X: chatSnap(p, x-1), Y: r.Y, W: 1, H: r.H}, k.Surface, 0)
				}
			}
			mark := r.X + r.W*float32(warn)
			p.Fill(ui.Rect{X: chatSnap(p, mark), Y: r.Y, W: 1, H: r.H}, k.Text, 0)
		})
		ui.Effect(func() {
			segs.Get()
			bar.Repaint()
		})
		ui.Row().Style(s.Gap(u*4), s.Wrap(true)).Children(func() {
			ui.For(segs, key, func(first ContextSegment) {
				now := func() (int, ContextSegment) {
					for i, sg := range segs.Get() {
						if sg.ID == first.ID {
							return i, sg
						}
					}
					return 0, first
				}
				ui.Row().Style(s.Gap(u), s.Align(s.Center)).Children(func() {
					mark := ui.Box().Style(s.Size(10, 10))
					mark.Draw(func(p *ui.Painter, r ui.Rect) {
						i := ui.Untrack(func() int { i, _ := now(); return i })
						internal.Marker(p, i, r.X+r.W/2, r.Y+r.H/2, 9, internal.Palette(core.Resolved())[i%6])
					})
					ui.Effect(func() {
						now()
						mark.Repaint()
					})
					ui.Text(func() string { _, sg := now(); return sg.Label + " " + tokenThousands(sg.Tokens) }).
						Style(small, s.FontFeatures("tnum"), s.SingleLine(true))
				})
			})
			ui.Text(func() string {
				return core.Msg("context_window_meter.free") + " " + tokenThousands(max(limit-used(), 0))
			}).Style(small, s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
		ui.Show(func() bool { return share() >= warn }, func() {
			over := func() bool { return used() > limit }
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(k.Warning), s.When(over, s.TextColor(k.Danger))).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("triangle-alert")).Style(s.Size(14, 14))
				ui.Text(func() string { return fmt.Sprintf(core.Msg("context_window_meter.warn"), pct()) }).Style(small)
			})
		})
	})
}
