package feedback

import (
	"cmp"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LoadingOverlayOptions configure a LoadingOverlay.
type LoadingOverlayOptions struct {
	// Label explains the wait; empty uses "Loading…".
	Label string
	// Cancel labels a button that runs OnCancel; empty shows none.
	Cancel string
	// OnCancel runs on the cancel button or Escape while loading.
	OnCancel func()
}

// LoadingOverlay covers content while loading, blocking input to that region only.
func LoadingOverlay[V ui.BoolValue](loading V, opts LoadingOverlayOptions, content func()) ui.Element {
	if content == nil {
		panic("mujica: LoadingOverlay needs content")
	}
	if core.IsNil(loading) {
		panic("mujica: LoadingOverlay requires non-nil loading")
	}
	on := boolOf(loading)
	k := core.Tokens()
	u := core.Density().Unit()
	label := cmp.Or(opts.Label, core.Msg("loading_overlay.label"))
	c := ui.Current()
	follow(loading, on, func(v, prev bool) {
		if v == prev {
			return
		}
		slog.Debug("mujica: loading_overlay changed", "loading", v)
		if v {
			c.Announce(label)
		}
	})
	cancel := func() {
		slog.Debug("mujica: loading_overlay canceled")
		if opts.OnCancel != nil {
			opts.OnCancel()
		}
	}
	fade := s.Of(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.StateDuration}}))
	return ui.Box().Children(func() {
		inner := ui.Column().Style(s.Width(s.Fill))
		held := false
		// Before Disabled, which takes the focus.
		follow(loading, on, func(v, _ bool) {
			if v {
				held = inner.FocusWithin()
			}
		})
		inner.Disabled(on)
		inner.Children(content)
		ui.Show(on, func() {
			scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center),
				s.Padding(u*4), s.Background(k.Background.Alpha(0.5)), s.Radius(theme.CardRadius), fade)
			scrim.Children(func() {
				panel := ui.Column().Style(s.Align(s.Center), s.Gap(u*3), s.Padding(u*4, u*6), s.Radius(theme.PopupRadius),
					s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border)).Role(ui.RoleStatus).Label(label)
				if opts.Cancel == "" {
					// Without a button the panel keeps the focus in the region.
					panel.Focusable()
					if held {
						panel.AutoFocus()
					}
				} else {
					panel.OnShortcut(0, ui.KeyEscape, cancel)
				}
				panel.Children(func() {
					ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
						core.Spinner(core.SpinnerOptions{Size: 20, Label: func() string { return label }})
						ui.Text(label).Style(s.TextColor(k.Text))
					})
					if opts.Cancel == "" {
						return
					}
					b := input.Button(opts.Cancel, cancel, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
					if held {
						b.AutoFocus()
					}
				})
			})
		})
	})
}
