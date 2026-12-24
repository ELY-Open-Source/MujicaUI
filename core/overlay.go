package core

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OverlayStyle gives a popup's panel the surface, edge, shadow and entrance of the theme.
func OverlayStyle() s.Attr {
	return s.Of(
		s.Background(s.Palette.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(Tokens().Border), s.Radius(theme.PopupRadius),
		s.TextColor(s.Palette.Text), s.LineHeight(theme.LineHeight), s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.RGBA(0, 0, 0, 0.16)}),
		s.Enter(s.Opacity(0)),
		Motion(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration, Ease: ui.EaseOut}}))
}

// OverlaySite, called before the layer that open shows, takes the focus as the layer closes and its opener is gone, so that Tab goes on from there.
func OverlaySite(open *ui.Signal[bool]) {
	if open == nil {
		panic("mujica: OverlaySite requires non-nil open signal")
	}
	c := ui.Current()
	site := ui.Box().Style(s.Position(s.Absolute), s.Size(0, 0)).TabStop(false).FocusRing(false)
	ui.Watch(open.Get, func(on, was bool) {
		if on || !was || !c.FocusInOverlay() {
			return
		}
		// MyGo gives the focus back as it closes the layer, which is after this.
		c.Post(func() {
			if !c.Root().FocusWithin() && !c.FocusInOverlay() {
				slog.Debug("mujica: overlay focus fallback")
				site.Focus()
			}
		})
	})
}

// Disabled puts a probe of no size in el, after what is there, and returns whether el is disabled now, itself or by an element around it. No signal tells this, and el cannot be a Text or RichText.
func Disabled(el ui.Element) func() bool {
	if !el.Valid() {
		panic("mujica: Disabled requires live el element")
	}
	var probe ui.Element
	el.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(0, 0), s.Disabled(s.Width(1))).PassThrough(true)
	})
	ui.OnCleanup(probe.Remove)
	return func() bool {
		w, _ := probe.MeasureWithin(1, 1)
		return w > 0
	}
}

// CloseBlocked runs layer, which makes the popup that open shows for anchor, and closes it while blocked, which may be nil, reports true or anchor is disabled, itself or by an element around it. As with Disabled, anchor cannot be a Text or RichText.
func CloseBlocked(anchor ui.Element, open *ui.Signal[bool], blocked func() bool, layer func()) {
	if !anchor.Valid() {
		panic("mujica: CloseBlocked requires non-empty anchor element")
	}
	if open == nil {
		panic("mujica: CloseBlocked requires non-nil open signal")
	}
	if layer == nil {
		panic("mujica: CloseBlocked requires non-nil layer")
	}
	shut := func(by string) {
		slog.Debug("mujica: popup closed by state", "by", by)
		open.Set(false)
	}
	disabled := Disabled(anchor)
	// MyGo updates outer owners first, so this Show waits for what is set beside the call, not deeper.
	ui.Show(func() bool { return true }, func() {
		ui.Watch(func() string {
			switch {
			case !open.Get():
				return ""
			case holds(blocked):
				return "blocked"
			case disabled():
				return "disabled"
			}
			return ""
		}, func(by, _ string) {
			if by != "" {
				shut(by)
			}
		})
		layer()
	})
	// No signal tells that anchor turned off under an open popup.
	ui.AfterFrame(func() {
		if open.Peek() && disabled() {
			shut("disabled")
		}
	})
}

// holds reads an optional state; nil is false.
func holds(state func() bool) bool { return state != nil && state() }
