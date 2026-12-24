package core

import (
	"slices"
	"testing"
	"time"
	_ "time/tzdata"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestDatetimeTodayGoesPastMidnight(t *testing.T) {
	late := time.Date(2026, time.July, 31, 23, 59, 0, 0, time.Local)
	show := ui.NewSignal(true)
	fixed := Date{2026, time.May, 4}
	tt := ui.NewTesterWith(func() {
		ui.Show(show, func() {
			today, set := DatetimeToday(Date{}), DatetimeToday(fixed)
			ui.Text(func() string { return today().String() + " " + set().String() })
		})
	}, 300, 100, ui.TesterOptions{Now: late})
	defer tt.Close()
	for _, want := range []struct {
		wait time.Duration
		text string
	}{{0, "2026-07-31 2026-05-04"}, {2 * time.Minute, "2026-08-01 2026-05-04"}, {24 * time.Hour, "2026-08-02 2026-05-04"}} {
		tt.Advance(want.wait)
		if !tt.HasExactText(want.text) {
			t.Fatalf("after %v: %q, want %q", want.wait, tt.Texts(), want.text)
		}
	}
	show.Set(false)
	if tt.Frame(); tt.Timers() != 0 {
		t.Errorf("%d timers left", tt.Timers())
	}
	snaptest.Clean(t, tt)
	panics(t, "mujica: DatetimeToday invalid date 2026-02-30 (real day or zero)", func() {
		ui.NewTester(func() { DatetimeToday(Date{2026, time.February, 30}) }, 100, 100)
	})
}

func location(t *testing.T, name string) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

// TestDatetimeWait wants each wait from a second to an hour: a shorter one can spin, a longer one sleeps through a zone change.
func TestDatetimeWait(t *testing.T) {
	midnight := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	for before, want := range map[time.Duration]time.Duration{
		time.Nanosecond: time.Second, 500 * time.Millisecond: time.Second, time.Minute: time.Minute, 5 * time.Hour: time.Hour, 24 * time.Hour: time.Hour,
	} {
		if got := datetimeWait(midnight.Add(-before)); got != want {
			t.Errorf("%v before midnight: wait %v, want %v", before, got, want)
		}
	}
	for _, name := range []string{"America/Santiago", "America/Havana", "Pacific/Apia", "America/St_Johns", "America/New_York"} {
		zone := location(t, name)
		for now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC); now.Year() < 2046; now = now.Add(time.Hour) {
			if wait := datetimeWait(now.In(zone)); wait < time.Second || wait > time.Hour {
				t.Errorf("%s at %v: wait %v", name, now, wait)
				break
			}
		}
	}
}

// TestDatetimeTodayWhereClocksChange starts before a midnight the zone skips, repeats or moves; apart, as a timer due at once spins for ever.
func TestDatetimeTodayWhereClocksChange(t *testing.T) {
	if !apart(t) {
		return
	}
	for _, c := range []struct {
		zone  string
		start time.Time
		days  []string
		late  int // steps of ten minutes at which the window, at rest, shows another day: an hour's at most
	}{
		{"America/Santiago", time.Date(2024, 9, 7, 23, 30, 0, 0, time.UTC), []string{"2024-09-07", "2024-09-08", "2024-09-09"}, 0},
		{"America/Santiago", time.Date(2024, 4, 6, 22, 30, 0, 0, time.UTC), []string{"2024-04-06", "2024-04-07", "2024-04-08"}, 0},
		{"America/Havana", time.Date(2024, 11, 2, 23, 30, 0, 0, time.UTC), []string{"2024-11-02", "2024-11-03", "2024-11-04"}, 0},
		{"Pacific/Apia", time.Date(2011, 12, 29, 23, 30, 0, 0, time.UTC), []string{"2011-12-29", "2011-12-31", "2012-01-01"}, 0},
		// One minute past midnight, an hour before the next look, the clock went back into the day before.
		{"America/St_Johns", time.Date(2010, 11, 6, 23, 30, 0, 0, time.UTC), []string{"2010-11-06", "2010-11-07", "2010-11-06", "2010-11-07", "2010-11-08"}, 5},
		// 12:00 UTC on the last day of a leap year, whose end Go puts a day early.
		{"America/New_York", time.Date(2024, 12, 31, 7, 0, 0, 0, time.UTC), []string{"2024-12-31", "2025-01-01"}, 0},
	} {
		zone := location(t, c.zone)
		y, m, d := c.start.Date()
		start := time.Date(y, m, d, c.start.Hour(), c.start.Minute(), 0, 0, zone)
		var today func() Date
		tt := ui.NewTesterWith(func() {
			today = DatetimeToday(Date{})
			ui.Text(func() string { return today().String() })
		}, 300, 100, ui.TesterOptions{Now: start})
		days, late := []string{today().String()}, 0
		for range 27 * 6 {
			tt.Advance(10 * time.Minute)
			day := DateOf(tt.Now().In(zone)).String()
			if !tt.HasExactText(day) {
				late++
			}
			if tt.Timers() != 1 {
				t.Fatalf("%s at %v: %d timers, want 1", c.zone, tt.Now().In(zone), tt.Timers())
			}
			if day != days[len(days)-1] {
				days = append(days, day)
			}
		}
		if !slices.Equal(days, c.days) || late != c.late {
			t.Errorf("%s: days %q, %d late; want %q, %d", c.zone, days, late, c.days, c.late)
		}
		snaptest.Clean(t, tt)
		tt.Close()
	}
}

// TestDatetimeTodayAfterSleep moves the zone under the clock: the day changes and no timer comes due, as after a sleep.
func TestDatetimeTodayAfterSleep(t *testing.T) {
	// Named: Go shares the unnamed ones.
	zone := time.FixedZone("asleep", 0)
	tt := ui.NewTesterWith(func() {
		today := DatetimeToday(Date{})
		ui.Text(func() string { return today().String() })
		ui.Button("Wake")
	}, 300, 100, ui.TesterOptions{Now: time.Date(2026, time.July, 31, 22, 0, 0, 0, zone)})
	defer tt.Close()
	if !tt.HasExactText("2026-07-31") {
		t.Fatalf("before: %q", tt.Texts())
	}
	*zone = *time.FixedZone("awake", 10*60*60)
	click(t, tt, "Wake")
	tt.Frame()
	if day := DateOf(tt.Now()); !tt.HasExactText("2026-08-01") || day != (Date{2026, time.August, 1}) || tt.Timers() != 1 {
		t.Errorf("woken on %v: %q with %d timers, want 2026-08-01 with 1", day, tt.Texts(), tt.Timers())
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Error("it asks for frames at rest")
	}
	snaptest.Clean(t, tt)
}

func TestDatetimeCopy(t *testing.T) {
	d := Date{2026, time.October, 5}
	tt := open(t, 500, 300, func() {
		Use(func() Settings { return Settings{Locale: EnUS} }, func() {
			ui.Text(DatetimeMonthTitle(2026, time.October))
			ui.Text(DatetimeDayLabel(d))
			ui.Text(MessagingDate(d.Civil(), "snooze_picker.when"))
		})
	})
	for _, want := range []string{"October 2026", "Monday, October 5, 2026", "Mon 00:00"} {
		if !tt.HasExactText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
}

// TestDatetimeFieldBorder walks the states in their order: invalid, read-only, focused, hovered.
func TestDatetimeFieldBorder(t *testing.T) {
	invalid, readOnly := ui.NewSignal(false), ui.NewSignal(false)
	tt := open(t, 300, 100, func() {
		Use(nil, func() {
			DatetimeField(ui.Row(), invalid.Get, readOnly.Get).Children(func() { ui.Button("Inside") })
			DatetimeField(ui.Row(), nil, nil)
		})
	})
	k := theme.Light()
	check := func(state string, border, face s.Color) {
		t.Helper()
		tt.Frame()
		img := tt.Image()
		if got := img.RGBAAt(150, 0); got != rgba(border) {
			t.Errorf("%s: border %v, want %v", state, got, rgba(border))
		}
		if got := img.RGBAAt(250, 18); got != rgba(face) {
			t.Errorf("%s: face %v, want %v", state, got, rgba(face))
		}
	}
	check("idle", k.ControlBorder, k.Surface)
	tt.MoveTo(ui.Point{X: 250, Y: 18})
	check("hovered", k.Text, k.Surface)
	focus(t, tt, "Inside")
	check("focused and hovered", k.Focus, k.Surface)
	readOnly.Set(true)
	check("read-only", k.Border, k.Background)
	invalid.Set(true)
	check("invalid", k.Danger, k.Surface)
	invalid.Set(false)
	readOnly.Set(false)
	check("focused again", k.Focus, k.Surface)
}

func TestDatetimeTriggerAndPopup(t *testing.T) {
	text, shown := ui.NewSignal(""), ui.NewSignal(false)
	readOnly, off, own := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var field ui.Element
	tt := open(t, 400, 300, func() {
		Use(nil, func() {
			ui.Column().Disabled(off).Style(s.Width(200)).Children(func() {
				field = DatetimeField(ui.Row(), nil, readOnly.Get).Disabled(own).Children(func() {
					DatetimeTrigger(text, "Pick a date", "calendar", func() { shown.Set(!shown.Peek()) }).Label("Due")
				})
				DatetimePopup(field, shown, readOnly.Get, func() {
					ui.Text("October")
					DatetimeFooter(func() { ui.Button("Apply").OnClick(func() { shown.Set(false) }) })
				})
			})
		})
	})
	trigger, _ := tt.AccessNamed("Due")
	if trigger.Role != ui.RolePopUpButton || !tt.HasText("Pick a date") {
		t.Fatalf("role %v, texts %q", trigger.Role, tt.Texts())
	}
	tt.SetClipboard("before")
	focus(t, tt, "Due")
	if tt.Key(ui.Cmd, ui.KeyC); tt.Clipboard() != "before" {
		t.Errorf("an empty trigger copied %q", tt.Clipboard())
	}
	text.Set("2026-10-05, a text far too long for a field of this width")
	tt.Frame()
	if tt.Key(ui.Cmd, ui.KeyC); tt.Clipboard() != text.Peek() || tt.HasText("Pick a date") {
		t.Errorf("copied %q, shows %q", tt.Clipboard(), tt.Texts())
	}
	if r, _ := tt.Find("Due"); r.X+r.W > 200 {
		t.Errorf("a long text pushes the trigger to %v, out of a field 200 wide", r)
	}
	click(t, tt, "Due")
	month, ok := tt.Find("October")
	if want := field.LayoutBounds().H + 4 + 12 + 1; !ok || month.Y != want {
		t.Fatalf("popup's text at %v (%v), want y %v", month, ok, want)
	}
	tt.Advance(theme.PopupDuration)
	click(t, tt, "Apply")
	if shown.Peek() {
		t.Error("the footer's action did not close")
	}
	for name, state := range map[string]*ui.Signal[bool]{"read-only": readOnly, "disabled around": off, "disabled": own} {
		shown.Set(true)
		tt.Frame()
		if !tt.HasText("October") {
			t.Fatalf("%s: did not open", name)
		}
		state.Set(true)
		tt.Frame()
		tt.Frame()
		if shown.Peek() || tt.HasText("October") {
			t.Errorf("%s: the popup stayed", name)
		}
		state.Set(false)
		tt.Frame()
	}
}

func TestDatetimeError(t *testing.T) {
	problem := ui.NewSignal("")
	var column ui.Element
	tt := open(t, 300, 100, func() {
		Use(nil, func() {
			ui.Row().Style(s.Align(s.Start)).Children(func() {
				column = ui.Column().Style(s.Gap(10)).Children(func() {
					in := ui.TextInput(ui.NewSignal("")).Label("Due").Invalid(func() bool { return problem.Get() != "" })
					in.ErrorMessage(DatetimeError(problem))
				})
			})
		})
	})
	h := column.LayoutBounds().H
	problem.Set("Enter a date")
	tt.Frame()
	if a, _ := tt.AccessNamed("Due"); !tt.HasExactText("Enter a date") || a.Description != "Enter a date" {
		t.Errorf("texts %q, described as %q", tt.Texts(), a.Description)
	}
	if got, want := column.LayoutBounds().H, h+10+theme.CaptionSize*theme.LineHeight; got != want {
		t.Errorf("with an error %v high, want %v", got, want)
	}
	problem.Set("")
	if tt.Frame(); column.LayoutBounds().H != h || tt.HasText("Enter a date") {
		t.Errorf("without one %v high, want %v", column.LayoutBounds().H, h)
	}
}

func TestDatetimeSelectedMark(t *testing.T) {
	tt := open(t, 40, 40, func() {
		ui.Box().Style(s.Size(40, 40)).Draw(func(p *ui.Painter, r ui.Rect) { DatetimeSelectedMark(p, r, s.RGB(255, 0, 0)) })
	})
	img, red := tt.Image(), rgba(s.RGB(255, 0, 0))
	if img.RGBAAt(20, 2) != red || img.RGBAAt(20, 1) == red || img.RGBAAt(20, 3) == red {
		t.Errorf("rows 1 to 3 show %v, %v, %v; want the mark on 2 alone", img.RGBAAt(20, 1), img.RGBAAt(20, 2), img.RGBAAt(20, 3))
	}
}
