package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LayoutTransitionOptions configure a LayoutTransition.
type LayoutTransitionOptions struct {
	// Duration of a change; zero means StateDuration.
	Duration time.Duration
	// Row lays the content in a row.
	Row bool
	// Clip hides content outside the box while it resizes.
	Clip bool
}

// LayoutTransition animates its size and place when they change.
func LayoutTransition(opts LayoutTransitionOptions, content func()) ui.Element {
	if opts.Duration < 0 {
		panic("mujica: LayoutTransition Duration is negative")
	}
	d := opts.Duration
	if d == 0 {
		d = theme.StateDuration
	}
	box := ui.Column().Style(s.Align(s.Stretch))
	if opts.Row {
		box.Style(s.Direction(s.Horizontal))
	}
	if opts.Clip {
		box.Style(s.Overflow(s.Clip))
	}
	box.Style(core.Motion(&ui.Transition{Position: true, Size: true, Animation: ui.Animation{Duration: d}}))
	if content != nil {
		box.Children(content)
	}
	return box
}
