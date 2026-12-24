package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

// overlayMillis turns a slider's milliseconds into a duration.
func overlayMillis(ms float64) time.Duration { return time.Duration(ms) * time.Millisecond }

func hoverCardDemo(log func(string)) {
	openDelay, closeDelay, width := ui.NewSignal(500.0), ui.NewSignal(300.0), ui.NewSignal(280.0)
	overlayControls(func() {
		overlaySlider(log, openDelay, "OpenDelay", "ms", 100, 1500, 100)
		overlaySlider(log, closeDelay, "CloseDelay", "ms", 100, 1500, 100)
		overlaySlider(log, width, "Width", "DIP", 200, 420, 20)
	})
	type look struct{ open, close, width float64 }
	ui.DynamicOn(func() look { return look{openDelay.Get(), closeDelay.Get(), width.Get()} }, func(f look) {
		b := input.Button("Lady Sakiko", func() {}, input.ButtonOptions{Variant: layoutVariant(input.Ghost)})
		overlay.HoverCard(b, overlay.HoverCardOptions{
			OpenDelay: overlayMillis(f.open), CloseDelay: overlayMillis(f.close), Width: float32(f.width),
		}, func() {
			log("card shown = true")
			ui.OnCleanup(func() { log("card shown = false") })
			ui.Text("Lady Sakiko").Style(s.FontWeight(600))
			ui.Text("Keyboardist of the court; writes the masquerade's score.").Style(s.TextColor(core.Tokens().TextMuted))
			input.Button("Follow", func() { log("follow") }, input.ButtonOptions{Variant: layoutVariant(input.Outline)})
		})
	})
}

type menuDemoState struct{ pinned, sealed, locked, disabled *ui.Signal[bool] }

func newMenuDemoState(locked bool) menuDemoState {
	return menuDemoState{ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(locked), ui.NewSignal(false)}
}

// overlayMenu fills the shared demo menu, logging every choice.
func overlayMenu(state menuDemoState, log func(string)) func(m *overlay.PopupMenu) {
	return func(m *overlay.PopupMenu) {
		m.Group("Letter", func() {
			m.Item("Rename", overlay.PopupMenuItemOptions{}, func() { log("rename") })
			m.Check("Pinned", state.pinned, overlay.PopupMenuItemOptions{KeepOpen: true}).OnChange(func() {
				log(fmt.Sprintf("pinned = %v", state.pinned.Peek()))
			})
			m.Check("Sealed", state.sealed, overlay.PopupMenuItemOptions{}).OnChange(func() {
				log(fmt.Sprintf("sealed = %v", state.sealed.Peek()))
			})
		})
		m.Group("Move", func() {
			m.Submenu("Move to", overlay.PopupMenuItemOptions{}, func(m *overlay.PopupMenu) {
				for _, f := range []string{"Archive", "Drafts", "Vault"} {
					m.Item(f, overlay.PopupMenuItemOptions{}, func() { log("move to " + f) })
				}
			})
		})
		m.Separator()
		m.Item("Burn", overlay.PopupMenuItemOptions{Disabled: state.locked.Get}, func() { log("burn") })
	}
}

func dropdownMenuDemo(log func(string)) {
	state := newMenuDemoState(true)
	overlayControls(func() {
		overlayCheck(log, state.locked, "Burn disabled")
		overlayCheck(log, state.disabled, "Disabled")
	})
	overlay.DropdownMenu("Actions", overlay.DropdownMenuOptions{}, overlayMenu(state, log)).Disabled(state.disabled)
}

func contextMenuDemo(log func(string)) {
	state := newMenuDemoState(false)
	overlayControls(func() {
		overlayCheck(log, state.locked, "Burn disabled")
		overlayCheck(log, state.disabled, "Disabled")
	})
	k := core.Tokens()
	row := ui.Column().Style(s.Height(160), s.Width(s.Fill), s.Padding(16), s.Gap(8), s.Background(k.Surface),
		s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4))
	row.Children(func() {
		ui.Text("Right-click anywhere here, or focus the button and press Shift+F10.").Style(s.TextColor(k.TextMuted))
		input.Button("Letter to the Countess", func() { log("letter clicked") }, input.ButtonOptions{Variant: layoutVariant(input.Ghost)})
	})
	overlay.ContextMenu(row, overlay.ContextMenuOptions{Disabled: state.disabled.Get}, overlayMenu(state, log))
}

func popconfirmDemo(log func(string)) {
	open, danger := ui.NewSignal(false), ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, danger, "Danger") })
	ui.DynamicOn(danger.Get, func(risky bool) {
		b := input.Button("Archive", func() {
			open.Set(true)
			log("open")
		}, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
		overlay.Popconfirm(b, open, overlay.PopconfirmOptions{Title: overlayText("Archive this letter?"), Description: overlayText("It leaves the inbox."),
			Danger: risky, OnAction: func(string) { log("confirmed") }, OnClose: func() { log("canceled") }})
	})
}

func overlayDemo(log func(string)) {
	open, modal, dim := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	place := ui.NewSignal("BottomRight")
	names := []string{"Center", "Top", "Bottom", "Left", "Right", "TopLeft", "TopRight", "BottomLeft", "BottomRight"}
	overlayControls(func() {
		ui.Select(place, names).OnChange(func() { log("place = " + place.Peek()) })
		overlayCheck(log, modal, "Modal")
		ui.Show(modal, func() { overlayCheck(log, dim, "Dim") })
	})
	input.Button("Show overlay", func() {
		open.Set(true)
		log("open")
	}, input.ButtonOptions{})
	type look struct {
		place      string
		modal, dim bool
	}
	ui.DynamicOn(func() look { return look{place.Get(), modal.Get(), modal.Get() && dim.Get()} }, func(f look) {
		at := overlay.OverlayPlace(slices.Index(names, f.place))
		overlay.Overlay(open, overlay.OverlayOptions{Place: at, Modal: f.modal, Dim: f.dim, Label: "Now playing"}, func() {
			ui.Text("Now playing").Style(s.FontWeight(600))
			ui.Text("Symbol I: △").Style(s.TextColor(core.Tokens().TextMuted))
			input.Button("Close", func() { open.Set(false) }, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
		})
	})
	overlayClosed(open, log)
}
