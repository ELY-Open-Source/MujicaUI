package finance

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

type MarketPhase int

const (
	MarketClosed MarketPhase = iota
	MarketPreMarket
	MarketOpen
	MarketAfterHours
	MarketHoliday
)

var marketPhases = [5]struct{ key, icon string }{
	{"market_status.closed", "lock"}, {"market_status.pre", "sun"}, {"market_status.open", "circle-check"},
	{"market_status.after", "moon"}, {"market_status.holiday", "calendar"},
}

// MarketStatusOptions configure a MarketStatus.
type MarketStatusOptions struct {
	// Market names the venue, such as "NYSE".
	Market    string
	Next      func() time.Time
	NextPhase func() MarketPhase
	// Now counts down to Next; nil or zero uses the window clock.
	Now func() time.Time
}

// MarketStatus shows the market's phase and counts down to the next one.
func MarketStatus(phase func() MarketPhase, opts MarketStatusOptions) ui.Element {
	if phase == nil {
		panic(fmt.Sprintf("mujica: MarketStatus %q requires non-nil phase", opts.Market))
	}
	c := ui.Current()
	words := [5]string{}
	for i, p := range marketPhases {
		words[i] = core.Msg(p.key)
	}
	checked := func(p MarketPhase) MarketPhase {
		marketPhaseCheck(p)
		return p
	}
	now := ui.NewMemo(func() MarketPhase { return checked(phase()) })
	after := ui.NewMemo(func() MarketPhase {
		if opts.NextPhase == nil {
			return MarketClosed
		}
		return checked(opts.NextPhase())
	})
	ui.Effect(func() { now.Get(); after.Get() })
	until := func() time.Time {
		if opts.Next == nil {
			return time.Time{}
		}
		return opts.Next()
	}
	given := func() time.Time {
		if opts.Now == nil {
			return time.Time{}
		}
		return opts.Now()
	}
	// tick is the minute a timer reached: inside its callback the window clock still shows the last frame.
	tick := ui.NewSignal(time.Time{})
	clock := func() time.Time {
		if at := tick.Get(); at.After(c.Now()) {
			return at
		}
		return c.Now()
	}
	ui.Effect(func() {
		if at := clock(); given().IsZero() && until().After(at) {
			d := time.Minute - time.Duration(at.Second())*time.Second
			ui.OnCleanup(c.After(d, func() { tick.Set(at.Add(d)) }))
		}
	})
	nextFormat := core.Msg("market_status.next")
	soon, hm, minutes := core.Msg("market_status.now"), core.Msg("market_status.hm"), core.Msg("market_status.m")
	next := func() string {
		now := clock()
		at := until()
		if at.IsZero() {
			return ""
		}
		from := given()
		if from.IsZero() {
			from = now
		}
		in := soon
		if d := at.Sub(from); d > 0 {
			m := int(d.Round(time.Minute) / time.Minute)
			if m >= 60 {
				in = fmt.Sprintf(hm, m/60, m%60)
			} else {
				in = fmt.Sprintf(minutes, max(m, 1))
			}
		}
		return fmt.Sprintf(nextFormat, words[after.Get()], at.Format("15:04"), in)
	}
	k := core.Tokens()
	u := core.Density().Unit()
	ink := func() s.Color {
		if now.Get() == MarketOpen {
			return k.Success
		}
		return k.TextMuted
	}
	label := func() string {
		text := words[now.Get()]
		if opts.Market != "" {
			text = opts.Market + ": " + text
		}
		if n := next(); n != "" {
			text += ", " + n
		}
		return text
	}
	root := ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Role(ui.RoleStatus).Label(label)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Padding(u/2, u*2), s.Radius(theme.ControlRadius),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(ink)).Children(func() {
			ui.Icon(func() *ui.SVG { return icons.Must(marketPhases[now.Get()].icon) }).Style(s.Size(14, 14), s.TextColor(ink))
			if opts.Market != "" {
				ui.Text(opts.Market).Style(s.FontWeight(700), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Text), s.SingleLine(true))
			}
			ui.Text(func() string { return words[now.Get()] }).
				Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(ink), s.FontWeight(600), s.SingleLine(true))
		})
		ui.Show(func() bool { return !until().IsZero() }, func() {
			ui.Text(next).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		})
	})
}

func marketPhaseCheck(p MarketPhase) {
	if p < MarketClosed || p > MarketHoliday {
		panic("mujica: MarketPhase out of range")
	}
}
