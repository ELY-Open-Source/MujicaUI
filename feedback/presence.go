package feedback

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PresenceKind is how content comes and goes.
type PresenceKind int

const (
	// PresenceFade fades in and out.
	PresenceFade PresenceKind = iota
	// PresenceSlide fades while moving up into place and down out.
	PresenceSlide
	// PresenceCollapse grows open and shrinks shut along the parent's direction.
	PresenceCollapse
)

// PresenceOptions configure a Presence.
type PresenceOptions struct {
	Kind PresenceKind
	// Duration is PopupDuration when zero.
	Duration time.Duration
}

// presenceMotion is where content comes from and goes.
func presenceMotion(kind PresenceKind) []s.Attr {
	switch kind {
	case PresenceFade:
		return []s.Attr{s.Opacity(0)}
	case PresenceSlide:
		return []s.Attr{s.Opacity(0), s.Y(8)}
	case PresenceCollapse:
		return []s.Attr{s.Collapse(true)}
	}
	panic("mujica: unknown PresenceKind")
}

// Presence builds content while show, entering and exiting with motion.
func Presence[V ui.BoolValue](show V, opts PresenceOptions, content func()) ui.Element {
	m := presenceMotion(opts.Kind)
	if opts.Duration < 0 {
		panic("mujica: Presence Duration is negative")
	}
	if core.IsNil(show) {
		panic("mujica: Presence requires non-nil show")
	}
	d := opts.Duration
	if d == 0 {
		d = theme.PopupDuration
	}
	on := boolOf(show)
	follow(show, on, func(v, prev bool) {
		if v != prev {
			slog.Debug("mujica: presence", "show", v)
		}
	})
	move := &ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: d}}
	c := ui.Current()
	return ui.Column().Style(s.Align(s.Stretch), s.Shrink(0)).Children(func() {
		// Reduce Motion drops the empty slot, and with it an exit still running.
		ui.Show(func() bool { return on() || !c.Preferences().ReduceMotion }, func() {
			ui.Column().Style(s.Align(s.Stretch)).Children(func() {
				ui.Show(on, func() {
					ui.Column().Style(s.Align(s.Stretch), s.Enter(m...), s.Exit(m...), core.Motion(move)).Children(content)
				})
			})
		})
	})
}
