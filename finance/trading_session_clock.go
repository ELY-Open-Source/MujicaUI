package finance

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TradingSession is one phase of a day, in minutes of local time.
type TradingSession struct {
	Phase      MarketPhase
	Start, End int
}

// SessionMarket is a market with its zone and sessions.
type SessionMarket struct {
	// ID identifies the market in the clock; unique.
	ID       string
	Name     string
	Location *time.Location
	Sessions []TradingSession
	// Holiday closes the market all day.
	Holiday bool
}

// TradingSessionClockOptions configure a TradingSessionClock.
type TradingSessionClockOptions struct {
	// Now is the instant shown; nil or zero uses the window clock.
	Now func() time.Time
}

// TradingSessionClock shows each market's local time, phase and day bar.
func TradingSessionClock[V ui.ListValue[SessionMarket]](markets V, opts TradingSessionClockOptions) ui.Element {
	if core.IsNil(markets) {
		panic("mujica: TradingSessionClock requires non-nil markets")
	}
	read := core.List[SessionMarket](markets)
	id := func(m SessionMarket) string { return m.ID }
	all := ui.NewMemoFunc(func() []SessionMarket {
		list := read()
		for _, m := range list {
			tradingSessionCheck(m)
		}
		core.Unique(list, id, "mujica: TradingSessionClock")
		return list
	}, nil)
	all.Peek()
	c := ui.Current()
	clock := ui.NewSignal(c.Now())
	stop := func() {}
	// Times and phases move on the minute.
	var tick func()
	tick = func() {
		stop = c.After(time.Minute-time.Duration(c.Now().Second())*time.Second, func() {
			clock.Set(c.Now())
			tick()
		})
	}
	if opts.Now == nil || ui.Untrack(opts.Now).IsZero() {
		tick()
	}
	ui.OnCleanup(func() { stop() })
	now := func() time.Time {
		if opts.Now != nil {
			if t := opts.Now(); !t.IsZero() {
				return t
			}
		}
		return clock.Get()
	}
	k, u := core.Tokens(), core.Density().Unit()
	size := core.FontSize(theme.CaptionSize)
	var phases [5]string
	for i, p := range marketPhases {
		phases[i] = core.Msg(p.key)
	}
	root := ui.Box().Style(s.Columns(s.Tracks(s.FitContent(), s.FitContent(), s.Fr(1))), s.GapX(u*4), s.GapY(u*3), s.Align(s.Center))
	return root.Children(func() {
		ui.For(all, id, func(m SessionMarket) {
			local := func() time.Time { return now().In(m.Location) }
			phase := func() MarketPhase { p, _, _ := tradingSessionPhase(m, local()); return p }
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(m.Name).Style(s.Font(theme.SerifFont), s.FontWeight(600))
				ui.Text(func() string { return local().Format("15:04 MST") }).Style(s.FontSize(size), s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
			})
			MarketStatus(phase, MarketStatusOptions{
				Next:      func() time.Time { _, t, _ := tradingSessionPhase(m, local()); return t },
				NextPhase: func() MarketPhase { _, _, p := tradingSessionPhase(m, local()); return p },
				Now:       now,
			})
			day := ui.Box().Style(s.MinWidth(160), s.Height(22)).Role(ui.RoleImage).Label(func() string { return m.Name + " " + phases[phase()] })
			day.Draw(func(p *ui.Painter, r ui.Rect) {
				at := ui.Untrack(local)
				minute := float32(at.Hour()*60 + at.Minute())
				bar := ui.Rect{X: r.X, Y: r.Y + 4, W: r.W, H: 10}
				p.Fill(bar, k.Background, 2)
				p.Border(bar, k.Border, 1, 2)
				for _, sess := range m.Sessions {
					col := k.Info.Alpha(0.45)
					if sess.Phase == MarketOpen {
						col = k.Success
					}
					x0, x1 := bar.X+bar.W*float32(sess.Start)/1440, bar.X+bar.W*float32(sess.End)/1440
					p.Fill(ui.Rect{X: x0, Y: bar.Y + 1, W: x1 - x0, H: bar.H - 2}, col, 1)
				}
				x := financeSnap(p, bar.X+bar.W*minute/1440)
				p.FillPath(internal.Diamond(x, bar.Y+bar.H+3, 8), k.Text)
				p.Line(x, bar.Y-2, x, bar.Y+bar.H, 1.5, k.Text)
			})
			ui.Effect(func() {
				// Now may be fixed; the clock is a signal either way.
				clock.Get()
				now()
				day.Repaint()
			})
		})
	})
}

func tradingSessionCheck(m SessionMarket) {
	if m.Name == "" || m.Location == nil {
		panic("mujica: SessionMarket needs a Name and a Location")
	}
	for i, s := range m.Sessions {
		if s.Start < 0 || s.End > 1440 || s.Start >= s.End || i > 0 && s.Start < m.Sessions[i-1].End {
			panic("mujica: TradingSession spans must be ordered within 0..1440 minutes")
		}
		if s.Phase != MarketPreMarket && s.Phase != MarketOpen && s.Phase != MarketAfterHours {
			panic("mujica: TradingSession Phase must be pre-market, open or after-hours")
		}
	}
}

func tradingSessionPhase(m SessionMarket, local time.Time) (MarketPhase, time.Time, MarketPhase) {
	if m.Holiday || len(m.Sessions) == 0 {
		return MarketHoliday, time.Time{}, MarketClosed
	}
	mid := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, m.Location)
	at := func(min int) time.Time {
		return time.Date(mid.Year(), mid.Month(), mid.Day(), min/60, min%60, 0, 0, m.Location)
	}
	cur := local.Hour()*60 + local.Minute()
	for i, s := range m.Sessions {
		switch {
		case cur < s.Start:
			return MarketClosed, at(s.Start), s.Phase
		case cur < s.End:
			next := MarketClosed
			if i+1 < len(m.Sessions) && m.Sessions[i+1].Start == s.End {
				next = m.Sessions[i+1].Phase
			}
			return s.Phase, at(s.End), next
		}
	}
	return MarketClosed, at(1440 + m.Sessions[0].Start), m.Sessions[0].Phase
}
