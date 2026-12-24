package feedback

import (
	"log/slog"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// BlinkHighlightOptions configure a BlinkHighlight.
type BlinkHighlightOptions struct {
	// Format writes the value; nil uses two decimals.
	Format func(v float64) string
	// Duration of the fade; zero means StateDuration.
	Duration time.Duration
}

// BlinkHighlight tints value once on change and marks its direction.
func BlinkHighlight[V ui.FloatValue](value V, opts BlinkHighlightOptions) ui.Element {
	const invalid = "mujica: BlinkHighlight needs a finite value and a non-negative Duration"
	if core.IsNil(value) || opts.Duration < 0 {
		panic(invalid)
	}
	read := core.Num(value)
	at := ui.NewMemo(func() float64 {
		v := read()
		if math.IsNaN(v) || math.IsInf(v, 0) {
			panic(invalid)
		}
		return v
	})
	d := opts.Duration
	if d == 0 {
		d = theme.StateDuration
	}
	format := opts.Format
	if format == nil {
		format = func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	}
	c := ui.Current()
	k := core.Tokens()
	u := core.Density().Unit()
	dir := ui.NewSignal(0)
	var when time.Time
	last := ui.Untrack(at.Get)
	follow(value, at.Get, func(v, _ float64) {
		if v == last {
			return
		}
		way := 1
		if v < last {
			way = -1
		}
		slog.Debug("mujica: blink highlight", "from", last, "to", v)
		last, when = v, c.Now()
		if c.Preferences().ReduceMotion {
			when = time.Time{}
		}
		dir.Set(way)
	})
	look := func(way int) (s.Color, string) {
		if way < 0 {
			return k.Danger, "arrow-down"
		}
		return k.Success, "arrow-up"
	}
	up, down := core.Msg("blink_highlight.up"), core.Msg("blink_highlight.down")
	name := func() string {
		text := format(at.Get())
		switch dir.Get() {
		case 1:
			text += ", " + up
		case -1:
			text += ", " + down
		}
		return text
	}
	row := ui.Row().Style(s.Align(s.Center), s.Gap(u), s.PaddingX(u*1.5), s.Radius(theme.ControlRadius), s.Shrink(0)).Label(name)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if dir.Peek() == 0 || p.ReduceMotion() {
			return
		}
		if t := float32(p.Now().Sub(when)) / float32(d); t < 1 {
			col, _ := look(dir.Peek())
			p.Fill(r, col.Alpha(0.22*(1-t)), theme.ControlRadius)
			p.AnimationFrame()
		}
	})
	ui.Effect(func() {
		at.Get()
		dir.Get()
		// A highlight stopped by Reduce Motion does not come back.
		if c.Preferences().ReduceMotion {
			when = time.Time{}
		}
		row.Repaint()
	})
	return row.Children(func() {
		ui.Text(func() string { return format(at.Get()) }).Style(s.FontFeatures("tnum"), s.SingleLine(true))
		ui.DynamicOn(dir.Get, func(way int) {
			if way == 0 {
				return
			}
			col, icon := look(way)
			ui.Icon(icons.Must(icon)).Style(s.Size(12, 12), s.TextColor(col))
		})
	})
}
