package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Space is a spacing step scaled by the window's density. Zero picks the component's default.
type Space int

const (
	SpaceDefault Space = iota
	SpaceNone
	SpaceXS  // 1 unit, 4 DIPs at default density
	SpaceS   // 2 units
	SpaceM   // 3 units
	SpaceL   // 4 units
	SpaceXL  // 6 units
	SpaceXXL // 8 units
)

// containerSpace returns v in DIPs for density d, using def when v is SpaceDefault.
func containerSpace(d theme.Density, v, def Space) float32 {
	if v == SpaceDefault {
		v = def
	}
	var u float32
	switch v {
	case SpaceNone:
	case SpaceXS:
		u = 1
	case SpaceS:
		u = 2
	case SpaceM:
		u = 3
	case SpaceL:
		u = 4
	case SpaceXL:
		u = 6
	case SpaceXXL:
		u = 8
	default:
		panic("mujica: invalid Space value")
	}
	return u * d.Unit()
}

// ContainerOptions configure a Container.
type ContainerOptions struct {
	// Padding defaults to SpaceL.
	Padding Space
	// MaxWidth caps the width in DIPs; zero leaves it unbounded.
	MaxWidth float32
	// Center places the container in the middle of its parent's width.
	Center bool
	// Fill takes the parent's whole content box.
	Fill bool
	// Clip cuts content that overflows the padding box.
	Clip bool
}

// Container pads its children, caps their width and can center, fill and clip.
func Container(opts ContainerOptions, children func()) ui.Element {
	if !(opts.MaxWidth >= 0) {
		panic("mujica: Container MaxWidth must not be negative")
	}
	if children == nil {
		panic("mujica: Container needs children")
	}
	e := ui.Column().Style(s.Padding(containerSpace(core.Density(), opts.Padding, SpaceL)))
	if opts.MaxWidth > 0 {
		e.Style(s.MaxWidth(opts.MaxWidth))
	}
	if opts.Fill {
		e.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	if opts.Center {
		e.Style(s.Width(s.Fill), s.Margin(0, s.AutoMargin))
	}
	if opts.Clip {
		e.Style(s.Overflow(s.Clip))
	}
	return e.Children(children)
}
