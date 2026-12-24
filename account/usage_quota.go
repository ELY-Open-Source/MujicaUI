package account

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// QuotaItem is one metered resource: Used of Limit, in Unit.
type QuotaItem struct {
	ID          string
	Label       string
	Used, Limit float64
	Unit        string
}

// UsageQuotaOptions configure a UsageQuota.
type UsageQuotaOptions struct {
	// ResetAt follows: the reset timestamp; zero hides it.
	ResetAt func() time.Time
	// Warn sets the warning threshold; zero means 0.8.
	Warn float64
}

// UsageQuota displays usage bars and reset time.
func UsageQuota[V ui.ListValue[QuotaItem]](items V, opts UsageQuotaOptions) ui.Element {
	warn := opts.Warn
	if warn == 0 {
		warn = 0.8
	}
	if warn < 0 || warn > 1 || math.IsNaN(warn) {
		panic("mujica: UsageQuota Warn must be between 0 and 1")
	}
	var read func() []QuotaItem
	if !core.IsNil(items) {
		read = core.List[QuotaItem](items)
	}
	id := func(it QuotaItem) string { return it.ID }
	k, d := core.Tokens(), core.Density()
	return ui.Column().Style(s.Gap(d.Unit()*4), s.MinWidth(320), s.Align(s.Stretch)).Children(func() {
		ui.For(func() []QuotaItem {
			if read == nil {
				return nil
			}
			all := read()
			for _, it := range all {
				if it.Label == "" || !(it.Limit > 0) || it.Used < 0 || math.IsNaN(it.Used) || math.IsInf(it.Used, 0) || math.IsInf(it.Limit, 0) {
					panic(fmt.Sprintf("mujica: QuotaItem %q needs a Label, a positive Limit and Used of zero or more", it.Label))
				}
			}
			core.Unique(all, id, "mujica: UsageQuota")
			return all
		}, id, func(it QuotaItem) { usageQuotaItem(it, warn) })
		if opts.ResetAt != nil {
			ui.Show(func() bool { return !opts.ResetAt().IsZero() }, func() {
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.TextColor(k.TextMuted)).Children(func() {
					ui.Icon(icons.Must("clock")).Style(s.Size(12, 12))
					ui.Text(usageQuotaReset(opts.ResetAt)).Style(s.FontSize(core.FontSize(theme.CaptionSize)))
				})
			})
		}
	})
}

func usageQuotaItem(it QuotaItem, warn float64) {
	k, d := core.Tokens(), core.Density()
	share := it.Used / it.Limit
	col, icon, note := k.AccentText, "", ""
	switch {
	case share >= 1:
		col, icon, note = k.Danger, "circle-x", core.Msg("usage_quota.over")
	case share >= warn:
		col, icon, note = k.Warning, "triangle-alert", core.Msg("usage_quota.near")
	}
	amount := fmt.Sprintf(core.Msg("usage_quota.amount"), data.StatisticFormat(it.Used, 0), data.StatisticFormat(it.Limit, 0), it.Unit)
	ui.Column().Style(s.Gap(d.Unit()), s.Align(s.Stretch)).Role(ui.RoleMeter).Label(it.Label).
		Description(fmt.Sprintf("%s, %s%% %s", amount, data.StatisticFormat(share*100, 0), note)).Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(it.Label).Style(s.FontWeight(500), s.Grow(1))
			if icon != "" {
				ui.Row().Style(s.Gap(d.Unit()/2), s.Align(s.Center), s.TextColor(col)).Children(func() {
					ui.Icon(icons.Must(icon)).Style(s.Size(12, 12))
					ui.Text(note).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600))
				})
			}
			ui.Text(amount).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"))
		})
		ui.Box().Style(s.Height(6), s.Width(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, k.SurfaceHover, theme.ControlRadius)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(math.Min(1, share)), H: r.H}, col, theme.ControlRadius)
		})
	})
}

// usageQuotaReset formats hours or the reset date, and follows the window's clock.
func usageQuotaReset(resetAt func() time.Time) func() string {
	c := ui.Current()
	tick := ui.NewSignal(0)
	stop := func() {}
	var arm func(at time.Time)
	arm = func(at time.Time) {
		stop()
		stop = func() {}
		left := at.Sub(c.Now())
		if left <= 0 {
			return
		}
		// The text next changes at a whole hour before the reset, the first of them a day before.
		wait := left - (left-1)/time.Hour*time.Hour
		if left >= 24*time.Hour {
			wait = left - 24*time.Hour + 1
		}
		stop = c.After(wait, func() {
			tick.Set(tick.Peek() + 1)
			arm(at)
		})
	}
	var armed time.Time
	follow := func() {
		if at := ui.Untrack(resetAt); !at.Equal(armed) {
			armed = at
			arm(at)
		}
	}
	follow()
	ui.AfterFrame(follow)
	ui.OnCleanup(func() { stop() })
	due, hours, on := core.Msg("usage_quota.reset_due"), core.Msg("usage_quota.reset_hours"), core.Msg("usage_quota.reset_on")
	return func() string {
		tick.Get()
		at := resetAt()
		left := at.Sub(c.Now())
		switch {
		case left <= 0:
			return due
		case left < 24*time.Hour:
			return fmt.Sprintf(hours, int(math.Ceil(left.Hours())))
		}
		return fmt.Sprintf(on, at.Format("2006-01-02"))
	}
}
