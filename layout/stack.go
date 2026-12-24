package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// StackAlign places children across a Stack's direction. Zero stretches a vertical stack and centers a horizontal one.
type StackAlign int

const (
	StackAlignAuto StackAlign = iota
	StackAlignStart
	StackAlignCenter
	StackAlignEnd
	StackAlignStretch
)

// StackOptions configure a Stack.
type StackOptions struct {
	// Horizontal lays children left to right; otherwise top to bottom.
	Horizontal bool
	// Gap defaults to SpaceS.
	Gap   Space
	Align StackAlign
	// Justify places children along the direction; zero is s.Start.
	Justify s.Alignment
	// Wrap moves children of a horizontal stack onto more lines.
	Wrap bool
}

// Stack arranges children in a row or column. A child not built takes no room and no gap.
func Stack(opts StackOptions, children func()) ui.Element {
	if children == nil {
		panic("mujica: Stack needs children")
	}
	if opts.Wrap && !opts.Horizontal {
		panic("mujica: Stack Wrap needs Horizontal")
	}
	box := ui.Column
	if opts.Horizontal {
		box = ui.Row
	}
	e := box().Style(s.Gap(containerSpace(core.Density(), opts.Gap, SpaceS)), s.Justify(opts.Justify))
	switch opts.Align {
	case StackAlignAuto:
	case StackAlignStart:
		e.Style(s.Align(s.Start))
	case StackAlignCenter:
		e.Style(s.Align(s.Center))
	case StackAlignEnd:
		e.Style(s.Align(s.End))
	case StackAlignStretch:
		e.Style(s.Align(s.Stretch))
	default:
		panic("mujica: invalid StackAlign")
	}
	if opts.Wrap {
		e.Style(s.Wrap(true))
	}
	return e.Children(children)
}
