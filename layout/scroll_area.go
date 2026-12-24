package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ScrollDirection is the way a ScrollArea scrolls. The zero value is vertical.
type ScrollDirection int

const (
	ScrollVertical ScrollDirection = iota
	ScrollHorizontal
	ScrollBoth
)

// ScrollAreaOptions configure a ScrollArea.
type ScrollAreaOptions struct {
	Direction ScrollDirection
	// Label names the region for assistive technology.
	Label string
}

// ScrollArea scrolls children; state keeps and sets the offset, nil keeps it as long as the area lasts.
func ScrollArea(state *ui.ScrollState, opts ScrollAreaOptions, children func()) ui.Element {
	if children == nil {
		panic("mujica: ScrollArea needs children")
	}
	e := ui.ScrollView()
	switch opts.Direction {
	case ScrollVertical:
	case ScrollHorizontal:
		e.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Overflow(s.ScrollX))
	case ScrollBoth:
		e.Style(s.Overflow(s.ScrollBoth))
	default:
		panic("mujica: invalid ScrollDirection")
	}
	if state == nil {
		state = ui.NewScrollState()
	}
	focusable := false
	ui.Effect(func() {
		if over := state.MaxX() > 0 || state.MaxY() > 0; over || focusable {
			focusable = true
			e.TabStop(over)
		}
	})
	if opts.Label != "" {
		e.Label(opts.Label)
	}
	// The ring goes inside, past the focus gap: areas often fill a clipped pane.
	return e.TrackScroll(state).FocusRingOffset(-theme.FocusGap - theme.FocusWidth).Children(children)
}
