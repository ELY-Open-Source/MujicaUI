package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PopoverOptions configure a Popover.
type PopoverOptions struct {
	// Title follows, shows in serif at the top and names the panel.
	Title func() string
	// Width fixes the panel width; zero fits the content, at least the anchor's width.
	Width float32
	// Label names an untitled panel for assistive technology.
	Label string
}

// popoverPlace is below the anchor; as the panel closes, it takes the press outside it.
var popoverPlace = ui.Placement{Offset: 6, SwallowOutside: true}

// Popover shows content below anchor, or above it, inside the window while open is true; content runs at each opening. A press on anchor is left to anchor, which toggles open.
func Popover(anchor ui.Element, open *ui.Signal[bool], opts PopoverOptions, content func()) {
	if !anchor.Valid() {
		panic("mujica: Popover needs an anchor")
	}
	title := optional(opts.Title)
	label := func() string {
		if text := title(); text != "" {
			return text
		}
		return opts.Label
	}
	name := named("Popover", ui.Untrack(label))
	need(open != nil, name, "open signal")
	need(content != nil, name, "content")
	u := core.Density().Unit()
	watchClose("popover", open)
	core.OverlaySite(open)
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Label(label).Style(core.OverlayStyle(), s.Padding(u*3), s.Gap(u*2), s.Align(s.Stretch),
			s.MinWidth(PopoverWide(anchor.LayoutBounds().W)), s.MaxHeight(PopoverRoom(anchor)))
		if opts.Width > 0 {
			panel.Style(s.Width(PopoverWide(opts.Width)))
		} else {
			panel.Style(s.MaxWidth(PopoverWide(360)))
		}
		showText(title, s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.BodySize+2)), s.FontWeight(600), s.NoShrink(true))
		ui.ScrollView().Style(s.Shrink(1)).Children(content)
	}, popoverPlace)
}

// watchClose logs that a popup closed.
func watchClose(name string, open *ui.Signal[bool]) {
	ui.Watch(open.Get, func(on, was bool) {
		if was && !on {
			slog.Debug("mujica: " + name + " close")
		}
	})
}

// PopoverRoom is the tallest a panel below or above anchor may be; it follows the window's size, not the anchor.
func PopoverRoom(anchor ui.Element) func() float32 {
	need(anchor.Valid(), "PopoverRoom", "anchor")
	size := ui.Current().Size()
	return func() float32 {
		b := anchor.Bounds()
		return max(b.Y, size.Get().Height-b.Y-b.H) - 16
	}
}

// PopoverWide caps a panel width w to the window, which it follows.
func PopoverWide(w float32) func() float32 {
	size := ui.Current().Size()
	return func() float32 { return min(w, size.Get().Width-8) }
}
