package finance

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OrderSummaryLine is one labeled value of an order summary.
type OrderSummaryLine struct {
	Label, Value string
}

// OrderConfirmDialogOptions configure an OrderConfirmDialog. Lines are required.
type OrderConfirmDialogOptions struct {
	// Title follows and is "Confirm order" when empty.
	Title func() string
	Lines func() []OrderSummaryLine
	// Risk follows: a warning shown above the actions.
	Risk func() string
	// Acknowledge follows; when set, it must be ticked before confirming.
	Acknowledge func() string
	// ConfirmLabel follows and is "Place order" when empty.
	ConfirmLabel func() string
	// OnAction runs with overlay.ActionConfirm as the user confirms, which closes the dialog.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button or Escape.
	OnClose func()
}

// OrderConfirmDialog summarizes an order; Cancel has the focus.
func OrderConfirmDialog(open *ui.Signal[bool], opts OrderConfirmDialogOptions) {
	if open == nil {
		panic("mujica: OrderConfirmDialog requires non-nil open")
	}
	if opts.Lines == nil || ui.Untrack(func() int { return len(opts.Lines()) }) == 0 {
		panic("mujica: OrderConfirmDialog needs summary Lines")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	fallback := func(f func() string, def string) func() string {
		return func() string {
			if f != nil {
				if v := f(); v != "" {
					return v
				}
			}
			return def
		}
	}
	title := fallback(opts.Title, core.Msg("order_confirm_dialog.title"))
	confirm := fallback(opts.ConfirmLabel, core.Msg("order_confirm_dialog.confirm"))
	risk, acknowledge := fallback(opts.Risk, ""), fallback(opts.Acknowledge, "")
	cancel := core.Msg("order_confirm_dialog.cancel")
	height := core.Density().ControlHeight()
	closed := func(confirmed bool) {
		slog.Debug("mujica: order_confirm_dialog close", "confirmed", confirmed)
	}
	canceled := func() {
		closed(false)
		if opts.OnClose != nil {
			opts.OnClose()
		}
	}
	// The tick lives with the open dialog only.
	ack := ui.NewSignal(false)
	ui.Watch(open.Get, func(shown, _ bool) {
		if !shown {
			ack.Set(false)
		}
	})
	locked := func() bool { return acknowledge() != "" && !ack.Get() }
	overlay.Dialog(open, overlay.DialogOptions{Title: title, KeepOnBackdrop: func() bool { return true }, HideClose: func() bool { return true },
		OnClose: canceled, Actions: func() {
			input.Button(cancel, func() {
				open.Set(false)
				canceled()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).AutoFocus()
			input.Button(confirm, func() {
				if locked() || !open.Peek() {
					return
				}
				open.Set(false)
				closed(true)
				if opts.OnAction != nil {
					opts.OnAction(overlay.ActionConfirm)
				}
			}, input.ButtonOptions{}).Disabled(locked)
		}}, func() {
		ui.DynamicOn(func() string {
			lines := opts.Lines()
			if len(lines) == 0 {
				panic("mujica: OrderConfirmDialog needs summary Lines")
			}
			return fmt.Sprint(lines)
		}, func(string) {
			ui.Column().Children(func() {
				for _, l := range opts.Lines() {
					ui.Row().Style(s.Gap(u*4), s.MinHeight(height), s.Align(s.Center), s.BorderWidth(0, 0, theme.BorderWidth, 0), s.BorderColor(k.Border)).Children(func() {
						ui.Text(l.Label).Style(s.TextColor(k.TextMuted), s.Grow(1))
						ui.Text(l.Value).Style(s.FontFeatures("tnum"), s.FontWeight(600))
					})
				}
			})
		})
		ui.Show(func() bool { return risk() != "" }, func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Start), s.Padding(u*3), s.Radius(theme.ControlRadius), s.Background(k.Warning.Alpha(0.12))).Children(func() {
				ui.Icon(icons.Must("triangle-alert")).Style(s.Size(s.Length(16), s.Length(16)), s.TextColor(k.Warning), s.NoShrink(true))
				ui.Text(risk).Style(s.Grow(1))
			})
		})
		ui.Show(func() bool { return acknowledge() != "" }, func() {
			input.Checkbox(ack, acknowledge, input.CheckboxOptions{})
		})
	})
}
