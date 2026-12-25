package finance

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LeverageSliderOptions configure a LeverageSlider.
type LeverageSliderOptions struct {
	// Levels are the rising leverages; nil means 1× to 100×.
	Levels []float64
	// Warning and Danger start the risk zones; zero omits one.
	Warning, Danger float64
	// Label names the slider; empty uses the built-in "Leverage".
	Label string
}

// LeverageSlider drafts a leverage; Apply sets value.
func LeverageSlider(value *ui.Signal[float64], opts LeverageSliderOptions) ui.Element {
	label := opts.Label
	if label == "" {
		label = core.Msg("leverage_slider.label")
	}
	if value == nil {
		panic(fmt.Sprintf("mujica: LeverageSlider %q requires non-nil value", label))
	}
	levels := opts.Levels
	if levels == nil {
		levels = []float64{1, 2, 3, 5, 10, 20, 50, 100}
	}
	check := func(v float64) {
		if len(levels) < 2 || !slices.IsSorted(levels) || slices.Index(levels, v) < 0 {
			panic(fmt.Sprintf("mujica: LeverageSlider value %v must be one of at least two rising Levels", v))
		}
	}
	check(value.Peek())
	if opts.Warning < 0 || opts.Danger < 0 || opts.Danger != 0 && opts.Danger <= opts.Warning {
		panic("mujica: LeverageSlider Danger must be above Warning")
	}
	draft := ui.NewSignal(value.Peek())
	ui.Watch(value.Get, func(v, _ float64) {
		check(v)
		draft.Set(v)
	})
	k := core.Tokens()
	d := core.Density()
	words := [3]string{"", core.Msg("leverage_slider.warning"), core.Msg("leverage_slider.danger")}
	cols := [3]s.Color{k.TextMuted, k.Warning, k.Danger}
	marks := [3]string{"circle-check", "triangle-alert", "circle-alert"}
	zone := func(v float64) int {
		switch {
		case opts.Danger > 0 && v >= opts.Danger:
			return 2
		case opts.Warning > 0 && v >= opts.Warning:
			return 1
		}
		return 0
	}
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.MinWidth(260))
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.TextColor(k.TextMuted), s.Grow(1))
			ui.Text(func() string { return leverageText(draft.Get()) }).
				Style(s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.FontFeatures("tnum"))
		})
		leverageTrack(draft, levels, func(v float64) (s.Color, bool) { z := zone(v); return cols[z], z > 0 })
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center), s.MinHeight(d.ControlHeight())).Children(func() {
			col := func() s.Color { return cols[zone(draft.Get())] }
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(col), s.Grow(1)).Children(func() {
				ui.Show(func() bool { return zone(draft.Get()) > 0 }, func() {
					ui.Icon(func() *ui.SVG { return icons.Must(marks[zone(draft.Get())]) }).Style(s.Size(14, 14))
					ui.Text(func() string { return words[zone(draft.Get())] }).
						Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600)).Role(ui.RoleStatus)
				})
			})
			apply := input.Button(core.Msg("leverage_slider.apply"), func() {
				if v := draft.Peek(); v != value.Peek() {
					value.Set(v)
					root.SetChanged()
					slog.Debug("mujica: leverage_slider applied", "leverage", v)
				}
			}, input.ButtonOptions{})
			// A focused button only looks off: Disabled drops focus.
			off := func() bool { return draft.Get() == value.Get() }
			held := func() bool { return off() && apply.Focused() }
			apply.Disabled(func() bool { return off() && !apply.Focused() }).AccessDisabled(off).
				Style(s.When(held, s.Opacity(0.5), s.Hover(s.Background(k.Accent)), s.Pressed(s.Background(k.Accent))))
		})
	})
}

func leverageText(v float64) string { return data.StatisticFormat(v, 0) + "×" }

// leverageTrack is the slider with zones, ticks and thumb.
func leverageTrack(draft *ui.Signal[float64], levels []float64, zone func(float64) (s.Color, bool)) {
	k := core.Tokens()
	n := len(levels)
	at := func() int { return slices.Index(levels, draft.Peek()) }
	set := func(i int) {
		i = max(0, min(n-1, i))
		if levels[i] != draft.Peek() {
			draft.Set(levels[i])
			slog.Debug("mujica: leverage_slider draft", "leverage", levels[i])
		}
	}
	const pad = 10
	t := ui.Box().Style(s.Height(theme.MinHitSize+16), s.Width(s.Fill), s.Padding(0, pad)).Focusable().Role(ui.RoleSlider).
		Label(core.Msg("leverage_slider.label")).Description(func() string { return leverageText(draft.Get()) })
	t.FocusRing(false)
	t.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyRight, ui.KeyUp:
			set(at() + 1)
		case ui.KeyLeft, ui.KeyDown:
			set(at() - 1)
		case ui.KeyHome:
			set(0)
		case ui.KeyEnd:
			set(n - 1)
		default:
			return false
		}
		return true
	})
	t.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove {
			return
		}
		if w := t.Bounds().W - 2*pad; w > 0 {
			set(int(math.Round(float64((ev.X - pad) / w * float32(n-1)))))
		}
	})
	size := core.FontSize(theme.CaptionSize)
	t.Draw(func(p *ui.Painter, r ui.Rect) {
		x0, w := r.X+pad, r.W-2*pad
		y := r.Y + 14
		now := slices.Index(levels, draft.Peek())
		xs := func(i int) float32 { return x0 + w*float32(i)/float32(n-1) }
		// Zone bands run under the track.
		for i := 0; i < n-1; i++ {
			if col, risky := zone(levels[i+1]); risky {
				p.Fill(ui.Rect{X: xs(i), Y: y + 4, W: xs(i+1) - xs(i), H: 3}, col, 0)
			}
		}
		p.Line(x0, y, x0+w, y, 2, k.ControlBorder)
		p.Line(x0, y, xs(now), y, 2, k.AccentText)
		shape := func(v float64) *ui.TextLayout { return p.ShapeText(leverageText(v), s.FontSize(size), 0) }
		widest := shape(levels[n-1]).Width
		// Crowded labels skip levels, counted back from the last.
		every := max(1, int(math.Ceil(float64((widest+8)/(w/float32(n-1))))))
		for i, v := range levels {
			p.Line(xs(i), y+4, xs(i), y+8, 1, k.TextMuted)
			if (n-1-i)%every == 0 {
				text := shape(v)
				p.Text(text, xs(i)-text.Width/2, y+11, k.TextMuted)
			}
		}
		p.FillPath(internal.Diamond(xs(now), y, 16), k.Surface)
		p.FillPath(internal.Diamond(xs(now), y, 13), k.AccentText)
		if t.FocusVisible() {
			p.FocusRing(ui.Rect{X: xs(now) - 8, Y: y - 8, W: 16, H: 16}, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		draft.Get()
		t.Repaint()
	})
}
