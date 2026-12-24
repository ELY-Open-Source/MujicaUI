package messaging

import (
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SnoozePickerOptions configure a SnoozePicker.
type SnoozePickerOptions struct {
	// Location is the user's time zone; nil means local.
	Location *time.Location
	// MorningHour follows; nil or zero means 9, valid values are 0–23.
	MorningHour func() int
	// Now defaults to the window's clock.
	Now time.Time
}

// SnoozeChoice pairs a message key with a reminder time.
type SnoozeChoice struct {
	Key string
	At  time.Time
}

// SnoozeChoices returns localized-day shortcuts using morning hours.
func SnoozeChoices(now time.Time, morning int) []SnoozeChoice {
	if morning < 0 || morning > 23 {
		panic("mujica: SnoozeChoices morning outside 0..23")
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	at := func(days int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day()+days, morning, 0, 0, 0, now.Location())
	}
	var out []SnoozeChoice
	if later := now.Add(3 * time.Hour).Truncate(time.Hour); later.Day() == now.Day() {
		out = append(out, SnoozeChoice{"snooze_picker.later", later})
	}
	out = append(out, SnoozeChoice{"snooze_picker.tomorrow", at(1)})
	if wd := now.Weekday(); wd != time.Saturday && wd != time.Sunday {
		out = append(out, SnoozeChoice{"snooze_picker.weekend", at(int(time.Saturday - wd))})
	}
	monday := (8 - int(now.Weekday())) % 7
	if monday == 0 {
		monday = 7
	}
	return append(out, SnoozeChoice{"snooze_picker.nextWeek", at(monday)})
}

// snoozeClock follows fixed, or else the window's clock by the minute.
func snoozeClock(fixed time.Time, loc *time.Location) func() time.Time {
	if !fixed.IsZero() {
		return func() time.Time { return fixed.In(loc) }
	}
	c := ui.Current()
	now := ui.NewSignal(c.Now().In(loc))
	look := func() { now.Set(c.Now().In(loc).Truncate(time.Minute)) }
	var stop func()
	var wait func()
	wait = func() {
		stop = c.After(c.Now().Truncate(time.Minute).Add(time.Minute).Sub(c.Now()), func() {
			look()
			wait()
		})
	}
	wait()
	// The timer stands still while the computer sleeps.
	ui.AfterFrame(look)
	ui.OnCleanup(func() { stop() })
	return now.Get
}

// SnoozePicker offers shortcuts and custom reminder times.
func SnoozePicker(until *ui.Signal[time.Time], opts SnoozePickerOptions) ui.Element {
	if until == nil {
		panic("mujica: SnoozePicker requires non-nil until")
	}
	loc := opts.Location
	if loc == nil {
		loc = time.Local
	}
	morning := ui.NewMemo(func() int {
		h := 0
		if opts.MorningHour != nil {
			h = opts.MorningHour()
		}
		if h < 0 || h > 23 {
			panic("mujica: SnoozePicker MorningHour outside 0..23")
		}
		if h == 0 {
			return 9
		}
		return h
	})
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	now := snoozeClock(opts.Now, loc)
	choices := ui.NewMemoFunc(func() []SnoozeChoice { return SnoozeChoices(now(), morning.Get()) }, slices.Equal)
	custom, pick := ui.NewSignal(false), ui.NewSignal(time.Time{})
	col := ui.Column().Style(s.Width(300), s.Padding(u)).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(core.Msg("snooze_picker.label"))
	set := func(at time.Time) {
		if at.Equal(until.Peek()) {
			return
		}
		until.Set(at)
		slog.Debug("mujica: snooze_picker set", "until", at)
		col.SetChanged()
	}
	row := func(name string, when func() string, on func() bool, click func()) {
		b := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Justify(s.Start),
			s.Gap(u*2), s.Padding(0, u*3), s.Radius(theme.ControlRadius), s.Background(s.Transparent), core.ColorFade,
			s.Hover(s.Background(k.SurfaceHover)), s.When(on, s.Background(k.Selection), s.BorderWidth(0, 0, 0, 3), s.BorderColor(k.AccentText),
				s.Hover(s.Background(k.Selection)))).
			Role(ui.RoleListItem).Label(func() string { return name + ", " + when() }).Selected(on)
		b.OnClick(click)
		b.Children(func() {
			ui.Text(name).Style(s.Grow(1), s.SingleLine(true))
			ui.Text(when).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
		})
	}
	return col.Children(func() {
		ui.For(func() []string {
			var keys []string
			for _, ch := range choices.Get() {
				keys = append(keys, ch.Key)
			}
			return keys
		}, func(key string) string { return key }, func(key string) {
			at := func() time.Time {
				for _, ch := range choices.Get() {
					if ch.Key == key {
						return ch.At
					}
				}
				return time.Time{}
			}
			when := func() string { return snoozeWhen(now(), at()) }
			row(core.Msg(key), when, func() bool { return until.Get().Equal(at()) }, func() {
				custom.Set(false)
				set(ui.Untrack(at))
			})
		})
		ui.Box().Style(s.Height(1), s.Margin(u, 0), s.Background(k.Border))
		row(core.Msg("snooze_picker.custom"), func() string { return "" }, custom.Get, func() {
			if pick.Peek().IsZero() {
				pick.Set(ui.Untrack(choices.Get)[0].At)
			}
			custom.Set(!custom.Peek())
		})
		ui.Show(custom.Get, func() {
			ui.Column().Style(s.Gap(u*2), s.Padding(u*2)).Children(func() {
				datetime.DateTimePicker(pick, datetime.DateTimePickerOptions{Location: loc, Min: now, Label: core.Msg("snooze_picker.custom")})
				input.Button(core.Msg("snooze_picker.set"), func() { set(pick.Peek()) }, input.ButtonOptions{}).
					Disabled(func() bool { return !pick.Get().After(now()) })
			})
		})
	})
}

func snoozeWhen(now, t time.Time) string {
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	return core.MessagingDate(t, "snooze_picker.when")
}
