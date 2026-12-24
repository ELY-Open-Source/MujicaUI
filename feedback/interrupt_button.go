package feedback

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
)

// InterruptButtonOptions configure an InterruptButton.
type InterruptButtonOptions struct {
	// Confirm asks before interrupting.
	Confirm bool
	// Interrupting follows and shows the stop in progress until the run ends.
	Interrupting func() bool
	// Label replaces the built-in "Stop".
	Label string
}

// InterruptButton stops a running agent; onInterrupt runs on the interrupt.
func InterruptButton[V ui.BoolValue](running V, onInterrupt func(), opts InterruptButtonOptions) ui.Element {
	if core.IsNil(running) {
		panic("mujica: InterruptButton requires non-nil running")
	}
	if onInterrupt == nil {
		panic("mujica: InterruptButton requires non-nil onInterrupt")
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("interrupt_button.stop")
	}
	on, stopping := boolOf(running), option(opts.Interrupting)
	check := func() bool {
		r := on()
		if stopping() && !r {
			panic("mujica: InterruptButton cannot be Interrupting while not running")
		}
		return r
	}
	live := func() bool { return check() && !stopping() }
	busy := core.Msg("interrupt_button.stopping")
	shown := func() string {
		check()
		if stopping() {
			return busy
		}
		return label
	}
	open := ui.NewSignal(false)
	var b ui.Element
	interrupt := func() {
		if ui.Untrack(live) && !core.Disabled(b)() {
			slog.Debug("mujica: interrupt button interrupt")
			onInterrupt()
		}
	}
	title, detail, keep := core.Msg("interrupt_button.confirm"), core.Msg("interrupt_button.detail"), core.Msg("interrupt_button.keep")
	wrap := ui.Row().Style(s.Shrink(0))
	return wrap.Children(func() {
		b = input.Button(shown, func() {
			if !ui.Untrack(live) {
				return
			}
			if opts.Confirm {
				open.Set(true)
				return
			}
			interrupt()
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }, Icon: func() *ui.SVG { return icons.Must("circle-x") }, Loading: stopping})
		b.Disabled(func() bool { return !check() })
		core.CloseBlocked(b, open, func() bool { return !live() }, func() {
			overlay.Popconfirm(b, open, overlay.PopconfirmOptions{Title: func() string { return title },
				Description: func() string { return detail }, ConfirmLabel: func() string { return label }, CancelLabel: func() string { return keep }, Danger: true,
				OnAction: func(string) { interrupt() }})
		})
	})
}
