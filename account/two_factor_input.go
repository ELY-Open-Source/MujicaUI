package account

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TwoFactorInputOptions configure a TwoFactorInput.
type TwoFactorInputOptions struct {
	// ResendAt follows: when resending becomes available.
	ResendAt func() time.Time
	// Error follows: the caller-provided verification failure.
	Error func() string
	// OnComplete runs as the user fills the sixth digit.
	OnComplete func()
	// OnResend runs as the user asks for a new code.
	OnResend func()
}

// TwoFactorInput collects six digits and displays a resend countdown.
func TwoFactorInput(code *ui.Signal[string], opts TwoFactorInputOptions) ui.Element {
	const bad = "mujica: TwoFactorInput needs up to six digits"
	if code == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if v := code.Get(); len(v) > 6 || strings.Trim(v, "0123456789") != "" {
			panic(bad)
		}
	})
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	resendAt := func() time.Time {
		if opts.ResendAt == nil {
			return time.Time{}
		}
		return opts.ResendAt()
	}
	failure := func() string {
		if opts.Error == nil {
			return ""
		}
		return opts.Error()
	}
	tick := ui.NewSignal(0)
	stop := func() {}
	var arm func(at time.Time)
	arm = func(at time.Time) {
		stop()
		stop = func() {}
		if wait := at.Sub(c.Now()); wait > 0 {
			// Wake when the shown second changes.
			secs := (wait + time.Second - 1) / time.Second
			stop = c.After(wait-(secs-1)*time.Second, func() {
				tick.Set(tick.Peek() + 1)
				arm(at)
			})
		}
	}
	var armed time.Time
	follow := func() {
		if at := ui.Untrack(resendAt); !at.Equal(armed) {
			armed = at
			arm(at)
		}
	}
	follow()
	ui.AfterFrame(follow)
	ui.OnCleanup(func() { stop() })
	wait := func() time.Duration {
		tick.Get()
		return resendAt().Sub(c.Now())
	}
	resend, resendIn := core.Msg("two_factor_input.resend"), core.Msg("two_factor_input.resend_in")
	root := ui.Column().Style(s.Gap(d.Unit()*3), s.Align(s.Start))
	return root.Children(func() {
		pin := input.PinInput(code, input.PinInputOptions{Length: 6, Label: core.Msg("two_factor_input.label"),
			Invalid: func() bool { return failure() != "" }, OnComplete: func() {
				slog.Debug("mujica: two_factor_input completed")
				if opts.OnComplete != nil {
					opts.OnComplete()
				}
			}})
		pin.OnChange(func() { root.SetChanged() })
		ui.Show(func() bool { return failure() != "" }, func() {
			ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(k.Danger)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("circle-alert")).Style(s.Size(14, 14))
				ui.Text(failure).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
			})
		})
		ui.Row().Children(func() {
			input.Button(func() string {
				if left := wait(); left > 0 {
					secs := int((left + time.Second - 1) / time.Second)
					return fmt.Sprintf(resendIn, secs/60, secs%60)
				}
				return resend
			}, func() {
				if resendAt().Sub(c.Now()) > 0 {
					return
				}
				slog.Debug("mujica: two_factor_input resend")
				if opts.OnResend != nil {
					opts.OnResend()
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Icon: func() *ui.SVG { return icons.Must("refresh-cw") }}).
				Disabled(func() bool { return wait() > 0 })
		})
	})
}
