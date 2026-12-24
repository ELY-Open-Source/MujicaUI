package overlay

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// HoverCardOptions configure a HoverCard.
type HoverCardOptions struct {
	// OpenDelay is 500 ms and CloseDelay 300 ms when zero.
	OpenDelay  time.Duration
	CloseDelay time.Duration
	// Width is 280 DIPs when zero.
	Width float32
	// Label names the card for assistive technology.
	Label string
}

// HoverCard previews content by a hovered or focused anchor, which cannot be a Text; content runs at each opening.
func HoverCard(anchor ui.Element, opts HoverCardOptions, content func()) {
	if !anchor.Valid() {
		panic("mujica: HoverCard needs an anchor")
	}
	if opts.OpenDelay < 0 || opts.CloseDelay < 0 {
		panic("mujica: HoverCard delays must not be negative")
	}
	need(content != nil, named("HoverCard", opts.Label), "content")
	openDelay, closeDelay, width := opts.OpenDelay, opts.CloseDelay, opts.Width
	if openDelay == 0 {
		openDelay = 500 * time.Millisecond
	}
	if closeDelay == 0 {
		closeDelay = 300 * time.Millisecond
	}
	if width == 0 {
		width = 280
	}
	c, over, later := ui.Current(), hovering(anchor), newTimer()
	shown, inCard, focusIn := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	hot := func() bool { return over() || anchor.FocusVisible() || inCard.Get() || focusIn.Get() }
	// dismissed keeps a card the user closed away until the pointer and the focus leave.
	leaving, dismissed := false, false
	ui.Watch(hot, func(on, _ bool) {
		later.stop()
		switch {
		case on && !shown.Peek() && !dismissed:
			later.start(openDelay, func() {
				slog.Debug("mujica: hover_card open")
				shown.Set(true)
			})
		case !on && shown.Peek():
			later.start(closeDelay, func() {
				slog.Debug("mujica: hover_card close")
				leaving = true
				shown.Set(false)
			})
		case !on:
			// As the card goes, the focus is nowhere before it is back on anchor.
			c.Post(func() { dismissed = dismissed && ui.Untrack(hot) })
		}
	})
	ui.Watch(shown.Get, func(on, was bool) {
		if on || !was {
			return
		}
		later.stop()
		if !leaving {
			slog.Debug("mujica: hover_card dismiss")
			dismissed = true
		}
		leaving = false
	})
	u := core.Density().Unit()
	core.OverlaySite(shown)
	ui.PopoverBase(anchor, shown, func(panel ui.Element) {
		panel.OnHover(func(in bool) { inCard.Set(in) })
		ui.Watch(panel.FocusWithin, func(on, _ bool) { focusIn.Set(on) })
		ui.OnCleanup(func() {
			inCard.Set(false)
			focusIn.Set(false)
		})
		panel.Label(opts.Label).Style(core.OverlayStyle(), s.Width(PopoverWide(width)), s.Padding(u*4), s.Gap(u*2), s.Align(s.Stretch), s.MaxHeight(PopoverRoom(anchor)))
		ui.ScrollView().Style(s.Shrink(1)).Children(content)
	}, popoverPlace)
}
