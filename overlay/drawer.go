package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DrawerSide is the window edge a Drawer comes from. The zero value is DrawerRight.
type DrawerSide int

const (
	DrawerRight DrawerSide = iota
	DrawerLeft
	DrawerTop
	DrawerBottom
)

// DrawerOptions configure a Drawer. Title is required.
type DrawerOptions struct {
	// Title follows.
	Title func() string
	Side  DrawerSide
	// Size is the width or height (360 or 280 when zero), kept within 160 DIPs and 90% of the window.
	Size float32
	// NonModal leaves the window usable and the focus free.
	NonModal bool
	// Actions builds the footer, aligned to the end.
	Actions func()
	// OnClose runs as the user closes the drawer; setting open again keeps it.
	OnClose func()
}

// Drawer shows a panel along a window edge while open is true; Escape closes it. content may be nil and runs at each opening.
func Drawer(open *ui.Signal[bool], opts DrawerOptions, content func()) {
	if opts.Title == nil {
		panic("mujica: Drawer needs a Title")
	}
	if opts.Side < DrawerRight || opts.Side > DrawerBottom {
		panic("mujica: Drawer Side out of range")
	}
	if opts.Size < 0 {
		panic("mujica: Drawer Size is negative")
	}
	need(open != nil, named("Drawer", ui.Untrack(opts.Title)), "open signal")
	l := newLayer("drawer", open, nil, opts.OnClose)
	fill := func(panel ui.Element) {
		panel.Label(opts.Title).Style(drawerLook(opts.Side, drawerSize(opts))).Children(func() {
			dialogHeader(opts.Title, false, func() bool { return true }, "drawer.close", l)
			if content != nil {
				ui.ScrollView().Style(s.Grow(1), s.Shrink(1)).Children(content)
			}
			if opts.Actions != nil {
				dialogActions(opts.Actions)
			}
		})
	}
	if opts.NonModal {
		l.floating(func() ui.Element {
			panel := ui.Column().Style(s.Position(s.Absolute), drawerPlace(opts.Side))
			fill(panel)
			return panel
		})
		return
	}
	l.dialog(func(back, panel ui.Element) {
		direction, justify := s.Vertical, s.Start
		if drawerHorizontal(opts.Side) {
			direction = s.Horizontal
		}
		if opts.Side == DrawerRight || opts.Side == DrawerBottom {
			justify = s.End
		}
		back.Style(s.Background(OverlayScrim), s.Direction(direction), s.Align(s.Stretch), s.Justify(justify))
		fill(panel)
	})
}

// drawerSize follows the window.
func drawerSize(opts DrawerOptions) func() float32 {
	window, size, across := ui.Current().Size(), opts.Size, drawerHorizontal(opts.Side)
	if size == 0 {
		size = 280
		if across {
			size = 360
		}
	}
	return func() float32 {
		extent := window.Get().Height
		if across {
			extent = window.Get().Width
		}
		return max(min(size, extent*0.9), min(160, extent))
	}
}

func drawerHorizontal(side DrawerSide) bool { return side == DrawerLeft || side == DrawerRight }

// drawerPlace puts a non-modal panel against its edge.
func drawerPlace(side DrawerSide) s.Attr {
	switch side {
	case DrawerLeft:
		return s.Of(s.Left(0), s.Top(0), s.Bottom(0))
	case DrawerTop:
		return s.Of(s.Left(0), s.Top(0), s.Right(0))
	case DrawerBottom:
		return s.Of(s.Left(0), s.Bottom(0), s.Right(0))
	}
	return s.Of(s.Right(0), s.Top(0), s.Bottom(0))
}

// drawerLook styles the panel, sliding in from its edge.
func drawerLook(side DrawerSide, size func() float32) s.Attr {
	const bw = theme.BorderWidth
	u, from := core.Density().Unit(), ui.Untrack(size)
	var edge s.Attr
	switch side {
	case DrawerRight:
		edge = s.Of(s.Width(size), s.BorderWidth(0, 0, 0, bw), enterFrom(s.X(from)))
	case DrawerLeft:
		edge = s.Of(s.Width(size), s.BorderWidth(0, bw, 0, 0), enterFrom(s.X(-from)))
	case DrawerTop:
		edge = s.Of(s.Height(size), s.BorderWidth(0, 0, bw, 0), enterFrom(s.Y(-from)))
	case DrawerBottom:
		edge = s.Of(s.Height(size), s.BorderWidth(bw, 0, 0, 0), enterFrom(s.Y(from)))
	}
	return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.LineHeight(theme.LineHeight), s.Padding(u*6), s.Gap(u*3), s.NoShrink(true), s.Align(s.Stretch),
		s.Shadow(s.BoxShadow{Blur: 24, Color: s.RGBA(0, 0, 0, 0.18)}), s.BorderColor(core.Tokens().Border), edge)
}
