package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

// overlayControls lays out a demo's parameter row.
func overlayControls(fn func()) {
	ui.Row().Style(s.Gap(16), s.Wrap(true), s.Align(s.Center), s.Padding(0, 0, 12, 0)).Children(fn)
}

func overlayCheck(log func(string), v *ui.Signal[bool], label string) {
	ui.Checkbox(v, label).OnChange(func() { log(fmt.Sprintf("%s = %v", label, v.Peek())) })
}

// overlaySlider is a labeled step slider logging its value.
func overlaySlider(log func(string), v *ui.Signal[float64], name, unit string, lo, hi, step float64) {
	ui.Text(func() string { return fmt.Sprintf("%s %.0f %s", name, v.Get(), unit) })
	ui.StepSlider(v, lo, hi, step).Style(s.Width(140)).OnChange(func() {
		log(fmt.Sprintf("%s = %.0f %s", name, v.Peek(), unit))
	})
}

// overlayText is a text that stays.
func overlayText(text string) func() string { return func() string { return text } }

// overlayClosed logs each time open goes from true to false.
func overlayClosed(open *ui.Signal[bool], log func(string)) {
	was := open.Peek()
	ui.Effect(func() {
		now := open.Get()
		if was && !now {
			log("closed")
		}
		was = now
	})
}

func dialogDemo(log func(string)) {
	open, decorated := ui.NewSignal(false), ui.NewSignal(true)
	keepBackdrop, keepEscape, hideClose := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	name := ui.NewSignal("Ophelia")
	overlayControls(func() {
		overlayCheck(log, decorated, "Decorated")
		overlayCheck(log, keepBackdrop, "KeepOnBackdrop")
		overlayCheck(log, keepEscape, "KeepOnEscape")
		overlayCheck(log, hideClose, "HideClose")
	})
	input.Button("Rename…", func() {
		open.Set(true)
		log("open")
	}, input.ButtonOptions{})
	ui.DynamicOn(decorated.Get, func(look bool) {
		overlay.Dialog(open, overlay.DialogOptions{
			Title: overlayText("Rename the chamber"), Description: overlayText("The new name shows in every hall."), Decorated: look,
			KeepOnBackdrop: keepBackdrop.Get, KeepOnEscape: keepEscape.Get, HideClose: hideClose.Get,
			Actions: func() {
				input.Button("Cancel", func() { open.Set(false) }, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
				input.Button("Rename", func() {
					log("renamed to " + name.Peek())
					open.Set(false)
				}, input.ButtonOptions{})
			},
		}, func() { ui.TextInput(name) })
	})
	overlayClosed(open, log)
}

func alertDialogDemo(log func(string)) {
	open, typed := ui.NewSignal(false), ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, typed, "ConfirmText") })
	input.Button("Delete archive", func() {
		open.Set(true)
		log("open")
	}, input.ButtonOptions{Variant: layoutVariant(input.Danger)})
	overlay.AlertDialog(open, overlay.AlertDialogOptions{
		Title: overlayText("Delete the archive?"), Description: overlayText("Twelve letters will be destroyed. This cannot be undone."),
		ConfirmText: func() string {
			if typed.Get() {
				return "archive"
			}
			return ""
		},
		OnAction: func(string) { log("confirmed") },
		OnClose:  func() { log("canceled") },
	})
}

func drawerDemo(log func(string)) {
	open, nonModal := ui.NewSignal(false), ui.NewSignal(false)
	side, size := ui.NewSignal("Right"), ui.NewSignal(320.0)
	sides := map[string]overlay.DrawerSide{"Right": overlay.DrawerRight, "Left": overlay.DrawerLeft, "Top": overlay.DrawerTop, "Bottom": overlay.DrawerBottom}
	overlayControls(func() {
		ui.Select(side, []string{"Right", "Left", "Top", "Bottom"}).OnChange(func() { log("side = " + side.Peek()) })
		overlayCheck(log, nonModal, "NonModal")
		overlaySlider(log, size, "Size", "DIP", 120, 900, 20)
	})
	input.Button("Open drawer", func() {
		open.Set(true)
		log("open")
	}, input.ButtonOptions{})
	type look struct {
		side     string
		size     float64
		nonModal bool
	}
	ui.DynamicOn(func() look { return look{side.Get(), size.Get(), nonModal.Get()} }, func(f look) {
		overlay.Drawer(open, overlay.DrawerOptions{Title: overlayText("Seating chart"), Side: sides[f.side], Size: float32(f.size), NonModal: f.nonModal,
			Actions: func() {
				input.Button("Apply", func() {
					log("applied")
					open.Set(false)
				}, input.ButtonOptions{})
			}}, func() {
			ui.Text("Guests are placed by rank, then by arrival.").Style(s.TextColor(core.Tokens().TextMuted))
		})
	})
	overlayClosed(open, log)
}

func popoverDemo(log func(string)) {
	open, titled, rsvp := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	overlayControls(func() { overlayCheck(log, titled, "Title") })
	// byButton keeps the button's own closing out of the "closed" log.
	was, byButton := false, false
	b := input.Button("Guests", func() {
		byButton = open.Peek()
		open.Set(!open.Peek())
		log(fmt.Sprintf("open = %v", open.Peek()))
	}, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
	overlay.Popover(b, open, overlay.PopoverOptions{Label: "Guest list", Title: func() string {
		if titled.Get() {
			return "Guest list"
		}
		return ""
	}}, func() {
		ui.Text("Twelve guests confirmed; three await a reply.")
		ui.Checkbox(rsvp, "Remind the others").OnChange(func() { log(fmt.Sprintf("remind = %v", rsvp.Peek())) })
	})
	ui.Effect(func() {
		now := open.Get()
		if was && !now {
			if !byButton {
				log("closed")
			}
			byButton = false
		}
		was = now
	})
}

func tooltipDemo(log func(string)) {
	delay := ui.NewSignal(500.0)
	overlayControls(func() {
		overlaySlider(log, delay, "Delay", "ms", 100, 1500, 100)
	})
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.DynamicOn(delay.Get, func(ms float64) {
			opts := overlay.TooltipOptions{Delay: overlayMillis(ms)}
			b := input.Button("Seal", func() { log("seal clicked") }, input.ButtonOptions{})
			overlay.Tooltip(b, "Seal the letter with wax", opts)
			d := input.Button("Burn", func() { log("burn clicked") }, input.ButtonOptions{Variant: layoutVariant(input.Danger)})
			overlay.Tooltip(d, "Burn every copy of the letter; nothing is kept", opts)
		})
	})
}
