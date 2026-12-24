package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// OverlayPlace is where an Overlay sits in the window. The zero value is OverlayCenter.
type OverlayPlace int

const (
	OverlayCenter OverlayPlace = iota
	OverlayTop
	OverlayBottom
	OverlayLeft
	OverlayRight
	OverlayTopLeft
	OverlayTopRight
	OverlayBottomLeft
	OverlayBottomRight
)

// OverlayOptions configure an Overlay.
type OverlayOptions struct {
	Place OverlayPlace
	// Inset keeps the panel from the window edges; 16 DIPs when zero.
	Inset float32
	// Modal traps the focus, makes the window inert and closes on a backdrop click.
	Modal bool
	// Dim darkens the window behind a modal overlay. It requires Modal.
	Dim bool
	// Label names the layer for assistive technology.
	Label string
	// OnClose runs as the user closes the layer; setting open again keeps it.
	OnClose func()
}

// Overlay shows content in a layer above the window while open is true; Escape closes it.
func Overlay(open *ui.Signal[bool], opts OverlayOptions, content func()) {
	if opts.Dim && !opts.Modal {
		panic("mujica: Overlay Dim requires Modal")
	}
	if opts.Place < OverlayCenter || opts.Place > OverlayBottomRight {
		panic("mujica: Overlay Place out of range")
	}
	name := named("Overlay", opts.Label)
	need(open != nil, name, "open signal")
	need(content != nil, name, "content")
	inset := opts.Inset
	if inset == 0 {
		inset = 16
	}
	across, down := overlayAligns(opts.Place)
	place := s.Of(s.Direction(s.Vertical), s.Padding(inset), s.Justify(down), s.Align(across))
	fill := func(panel ui.Element) {
		panel.Label(opts.Label).Style(core.OverlayStyle(), within(inset), s.Padding(core.Density().Unit()*4), s.Align(s.Stretch))
		panel.Children(func() { ui.ScrollView().Style(s.Shrink(1)).Children(content) })
	}
	l := newLayer("overlay", open, nil, opts.OnClose)
	if opts.Modal {
		l.dialog(func(back, panel ui.Element) {
			back.Style(place)
			if opts.Dim {
				back.Style(s.Background(OverlayScrim))
			}
			fill(panel)
		})
		return
	}
	l.floating(func() (panel ui.Element) {
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0), place).PassThrough(true).Children(func() {
			panel = ui.Column()
			fill(panel)
		})
		return panel
	})
}

func overlayAligns(p OverlayPlace) (across, down s.Alignment) {
	across, down = s.Center, s.Center
	switch p {
	case OverlayLeft, OverlayTopLeft, OverlayBottomLeft:
		across = s.Start
	case OverlayRight, OverlayTopRight, OverlayBottomRight:
		across = s.End
	}
	switch p {
	case OverlayTop, OverlayTopLeft, OverlayTopRight:
		down = s.Start
	case OverlayBottom, OverlayBottomLeft, OverlayBottomRight:
		down = s.End
	}
	return across, down
}
