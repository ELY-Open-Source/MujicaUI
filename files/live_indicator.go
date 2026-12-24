package files

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LiveStatus is the state of real-time sync.
type LiveStatus int

const (
	LiveSynced LiveStatus = iota
	LiveSyncing
	LiveReconnecting
	LiveOffline
	LiveError
)

// LiveIndicatorOptions configure a LiveIndicator.
type LiveIndicatorOptions struct {
	// LastSynced follows and dates the last good sync; nil or zero hides it.
	LastSynced func() time.Time
	// Now measures LastSynced; nil or zero uses the frame's time.
	Now func() time.Time
	// Error follows and explains LiveError.
	Error func() string
	// OnRetry runs as the user asks to retry.
	OnRetry func()
}

// LiveIndicator displays sync status, which follows, announces changes and offers retries.
func LiveIndicator(status func() LiveStatus, opts LiveIndicatorOptions) ui.Element {
	if status == nil {
		panic("mujica: LiveIndicator requires non-nil status")
	}
	now := ui.NewMemo(func() LiveStatus {
		v := status()
		if v < LiveSynced || v > LiveError {
			panic("mujica: LiveStatus out of range")
		}
		return v
	})
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	names := [...]string{core.Msg("live_indicator.synced"), core.Msg("live_indicator.syncing"), core.Msg("live_indicator.reconnecting"),
		core.Msg("live_indicator.offline"), core.Msg("live_indicator.error")}
	text := func() string {
		v := now.Get()
		if v == LiveError && opts.Error != nil {
			if why := opts.Error(); why != "" {
				return names[v] + ": " + why
			}
		}
		return names[v]
	}
	last := ui.Untrack(now.Get)
	ui.Watch(now.Get, func(v, _ LiveStatus) {
		if v != last {
			last = v
			c.Announce(ui.Untrack(text))
			slog.Debug("mujica: live_indicator status", "status", v)
		}
	})
	ago := liveAgoSignal(now, opts)
	root := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize))
	return root.Children(func() {
		box := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Padding(u, u*3), s.Radius(theme.MinHitSize/2),
			s.BorderWidth(theme.BorderWidth), s.Background(k.Surface)).Role(ui.RoleStatus).Label(text)
		box.Style(s.Dynamic(func() s.Attr {
			r := core.Resolved()
			col := [...]s.Color{r.Success, r.TextMuted, r.Warning, r.Warning, r.Danger}[now.Get()]
			return s.BorderColor(col.Mix(r.Surface, 0.5))
		}))
		box.Children(func() {
			ui.DynamicOn(now.Get, func(v LiveStatus) {
				if v == LiveSyncing || v == LiveReconnecting {
					core.Spinner(core.SpinnerOptions{Size: 14, Label: text})
					return
				}
				name := [...]string{"circle-check", "", "", "wifi-off", "circle-alert"}[v]
				col := [...]s.Color{k.Success, k.TextMuted, k.Warning, k.Warning, k.Danger}[v]
				ui.Icon(icons.Must(name)).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(col))
			})
			ui.Text(text).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
			ui.Show(func() bool { return ago.Get() != "" }, func() {
				ui.Text(ago.Get).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			})
		})
		ui.Show(func() bool { return now.Get() == LiveOffline || now.Get() == LiveError }, func() {
			input.Button(core.Msg("live_indicator.retry"), func() {
				slog.Debug("mujica: live_indicator retry")
				if opts.OnRetry != nil {
					opts.OnRetry()
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }}).Style(s.MinHeight(theme.MinHitSize))
		})
	})
}

// liveAgoSignal words the last sync's age, again after each frame, as no signal tells the time.
func liveAgoSignal(status *ui.Memo[LiveStatus], opts LiveIndicatorOptions) *ui.Signal[string] {
	c, words := ui.Current(), liveWords()
	word := func() string {
		var last, at time.Time
		if opts.LastSynced != nil {
			last = opts.LastSynced()
		}
		if opts.Now != nil {
			at = opts.Now()
		}
		if at.IsZero() {
			at = c.Now()
		}
		if last.IsZero() || status.Get() == LiveSyncing {
			return ""
		}
		return words.ago(at.Sub(last))
	}
	out := ui.NewSignal(ui.Untrack(word))
	ui.AfterFrame(func() { out.Set(ui.Untrack(word)) })
	return out
}

// liveAgoWords are the messages of an age.
type liveAgoWords struct{ now, minutes, hours, days string }

func liveWords() liveAgoWords {
	return liveAgoWords{core.Msg("live_indicator.justNow"), core.Msg("live_indicator.minutes"), core.Msg("live_indicator.hours"), core.Msg("live_indicator.days")}
}

// ago words how long ago the last sync was.
func (w liveAgoWords) ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return w.now
	case d < time.Hour:
		return fmt.Sprintf(w.minutes, int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(w.hours, int(d.Hours()))
	}
	return fmt.Sprintf(w.days, int(d.Hours()/24))
}
