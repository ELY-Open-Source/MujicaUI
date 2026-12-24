//go:build mujica_old

package overlay

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PopoverOptions configure a Popover.
type PopoverOptions struct {
	// Title shows in serif at the top and names the panel.
	Title string
	// Width fixes the panel width; zero fits the content, at least the anchor's width.
	Width float32
	// Label names an untitled panel for assistive technology.
	Label string
}

// Popover shows content below anchor, or above it, inside the window while *open is true.
func Popover(c *ui.Context, anchor ui.Element, open *bool, opts PopoverOptions, content func()) ui.Element {
	if !anchor.Valid() {
		panic("mujica: Popover needs an anchor")
	}
	if !*open {
		return ui.Element{}
	}
	core.OverlayLayer(c, open)
	u := core.Density(c).Unit()
	b := anchor.Bounds()
	label := opts.Label
	if opts.Title != "" {
		label = opts.Title
	}
	panel := ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		core.OverlayStyle(c, panel, OverlayAnchored(c, panel, b))
		panel.Margin(6, 0, 0, 0).Padding(u * 3).Gap(u * 2).MinWidth(PopoverWide(c, b.W)).MaxHeight(PopoverRoom(c, b)).Label(label)
		if opts.Width > 0 {
			panel.Width(PopoverWide(c, opts.Width))
		} else {
			panel.MaxWidth(PopoverWide(c, 360))
		}
		if opts.Title != "" {
			ui.Text(c, opts.Title).Font(theme.SerifFont).FontSize(core.FontSize(c, theme.BodySize+2)).FontWeight(600).Shrink(0)
		}
		ui.Scroll(c).Shrink(1).Children(content)
	})
	if !*open {
		slog.Debug("mujica: popover close")
	}
	return panel
}

// PopoverRoom is the tallest a panel below or above anchor b may be.
func PopoverRoom(c *ui.Context, b ui.Rect) float32 {
	_, h := c.Size()
	return max(b.Y, h-b.Y-b.H) - 16
}

// PopoverWide caps a panel width w to the window.
func PopoverWide(c *ui.Context, w float32) float32 {
	ww, _ := c.Size()
	return min(w, ww-8)
}
