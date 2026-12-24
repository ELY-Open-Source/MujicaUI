package feedback

import (
	"log/slog"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// TypewriterOptions configure a Typewriter.
type TypewriterOptions struct {
	// Speed is characters per second; zero means 40.
	Speed float64
	// Skippable adds a Skip button.
	Skippable bool
	// OnDone runs each time the whole text shows.
	OnDone func()
}

// Typewriter reveals text one character at a time.
func Typewriter[V ui.StringValue](text V, opts TypewriterOptions) ui.Element {
	speed := opts.Speed
	if speed == 0 {
		speed = 40
	}
	// From 2^63 ns up, an interval overflows a Duration.
	interval := float64(time.Second) / speed
	if !(interval >= 1 && interval < float64(math.MaxInt64)) {
		panic("mujica: Typewriter Speed must give a finite positive interval")
	}
	if core.IsNil(text) {
		panic("mujica: Typewriter requires non-nil text")
	}
	step := time.Duration(interval)
	read := core.Str(text)
	c := ui.Current()
	var runes []rune
	shown, last := 0, c.Now()
	skipped, done := false, false
	visible := ui.NewSignal("")
	typing := ui.NewSignal(false)
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var tick func()
	tick = func() {
		stop()
		now := c.Now()
		switch {
		case c.Preferences().ReduceMotion || skipped:
			shown = len(runes)
		case shown < len(runes):
			if n := int(now.Sub(last) / step); n > 0 {
				shown = min(len(runes), shown+n)
				last = last.Add(time.Duration(n) * step)
			}
			if shown < len(runes) {
				stop = c.After(last.Add(step).Sub(now), tick)
			}
		default:
			last = now
		}
		visible.Set(string(runes[:shown]))
		typing.Set(shown < len(runes))
		if shown == len(runes) && !done {
			done = true
			if opts.OnDone != nil {
				c.Post(opts.OnDone)
			}
		}
	}
	follow(text, read, func(v, _ string) {
		next := []rune(v)
		if !strings.HasPrefix(v, string(runes)) {
			shown, skipped, done, last = 0, false, false, c.Now()
			slog.Debug("mujica: typewriter restart")
		}
		if len(next) > len(runes) && done {
			// Appended text continues at the typing speed.
			done, skipped, last = false, false, c.Now()
		}
		runes = next
		shown = min(shown, len(runes))
		tick()
	})
	col := ui.Column().Style(s.Align(s.Start), s.Gap(core.Density().Unit()*2)).Role(ui.RoleGroup).Label(read)
	skip := core.Msg("typewriter.skip")
	return col.Children(func() {
		ui.Text(visible)
		if opts.Skippable {
			ui.Show(typing, func() {
				input.Button(skip, func() {
					skipped = true
					slog.Debug("mujica: typewriter skip")
					tick()
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
			})
		}
	})
}
