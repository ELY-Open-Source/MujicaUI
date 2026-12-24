package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// layer opens and closes a dialog for the caller's signal.
type layer struct {
	name    string
	open    *ui.Signal[bool]
	onClose func()
	// shown drives the MyGo layer; pressed tells a press outside it from Escape.
	shown   *ui.Signal[bool]
	pressed bool
}

// newLayer follows open; keep, which may be nil, refuses a close by Escape or by a press on the backdrop.
func newLayer(name string, open *ui.Signal[bool], keep func(backdrop bool) bool, onClose func()) *layer {
	l := &layer{name: name, open: open, onClose: onClose, shown: ui.NewSignal(open.Peek())}
	ui.Watch(open.Get, func(on, _ bool) { l.shown.Set(on) })
	ui.Watch(l.shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		by := "escape"
		if l.pressed {
			by = "backdrop"
		}
		if keep == nil || !keep(l.pressed) {
			l.close(by)
		}
		// The caller refuses by setting open again.
		l.shown.Set(open.Peek())
	})
	core.OverlaySite(l.shown)
	return l
}

// close is a close by the user.
func (l *layer) close(by string) {
	slog.Debug("mujica: "+l.name+" close", "by", by)
	l.open.Set(false)
	if l.onClose != nil {
		l.onClose()
	}
}

// dialog shows a modal layer that fn styles and fills.
func (l *layer) dialog(fn func(back, panel ui.Element)) {
	ui.DialogBase(l.shown, func(back, panel ui.Element) {
		l.pressed = false
		back.ObserveInput(func(ev ui.InputEvent) { l.pressed = ev.Kind == ui.InputPointerDown })
		ignoreHeld(panel)
		fn(back, panel)
	})
}

// floating shows a layer that leaves the window usable; fn makes its panel, which Escape closes.
func (l *layer) floating(fn func() ui.Element) {
	ui.Show(l.shown, func() {
		ui.Overlay(func() {
			// The panel takes the pointer from what is under it.
			fn().Role(ui.RoleDialog).OnHover(func(bool) {}).OverlayShortcut(0, ui.KeyEscape, func() { l.close("escape") })
		})
	})
}

// ignoreHeld keeps the repeats of a key held since before panel opened from it.
func ignoreHeld(panel ui.Element) {
	held := true
	panel.OnKey(func(k ui.KeyEvent) bool {
		held = held && k.Repeat
		return held
	})
}

// OverlayScrim is the color dimming the window behind a modal layer; give it to s.Background as it is.
func OverlayScrim() s.Color {
	k := core.Resolved()
	if k.Dark {
		return s.RGBA(0, 0, 0, 0.6)
	}
	return k.Text.Alpha(0.42)
}

// enterFrom fades a panel in as it moves from a pose.
func enterFrom(pose s.Attr) s.Attr {
	return s.Of(s.Enter(pose, s.Opacity(0)),
		core.Motion(&ui.Transition{Opacity: true, Pose: true, Animation: ui.Animation{Duration: theme.PopupDuration, Ease: ui.EaseOut}}))
}

// within caps a panel to the window less margin on both sides.
func within(margin float32) s.Attr {
	size := ui.Current().Size()
	return s.Of(s.MaxWidth(func() float32 { return size.Get().Width - 2*margin }), s.MaxHeight(func() float32 { return size.Get().Height - 2*margin }))
}

// need panics when a required signal, func or element is missing.
func need(ok bool, name, what string) {
	if !ok {
		panic(fmt.Sprintf("overlay: %s requires non-nil %s", name, what))
	}
}

// named names a component and its text in a panic.
func named(component, text string) string {
	if text == "" {
		return component
	}
	return fmt.Sprintf("%s %q", component, text)
}

// optional reads an option; nil is the zero.
func optional[T any](f func() T) func() T {
	if f == nil {
		return func() (zero T) { return }
	}
	return f
}

// textOr reads a label; nil or empty is the built-in copy.
func textOr(f func() string, key string) func() string {
	copied := core.Msg(key)
	return func() string {
		if f != nil {
			if text := f(); text != "" {
				return text
			}
		}
		return copied
	}
}

// showText makes a text while it is not empty.
func showText(text func() string, look ...s.Attr) {
	ui.Show(func() bool { return text() != "" }, func() { ui.Text(text).Style(look...) })
}
