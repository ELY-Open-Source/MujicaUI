package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCountdownFormatsAndFinishesOnce(t *testing.T) {
	deadline := ui.NewSignal(time.Date(2026, time.October, 5, 12, 0, 0, 0, calTokyo))
	now, n := ui.NewSignal(deadline.Peek().Add(-(26*time.Hour + 3*time.Minute + 4*time.Second + 500*time.Millisecond))), 0
	format := ui.NewSignal(CountdownClock)
	var clock, words string
	tt := pickerOpen(t, 400, 120, func() {
		Countdown(deadline.Get, CountdownOptions{Now: now.Get, Format: format.Get, OnFinish: func() { n++ }})
		clock, words = CountdownText(26*time.Hour+3*time.Minute+5*time.Second, CountdownClock), CountdownText(0, CountdownWords)
	})
	if !tt.HasText("Time left, 1 d 2 h 3 min 5 s") {
		t.Fatalf("label %v", tt.Texts())
	}
	if clock != "1d 02:03:05" || words != "0 s" {
		t.Fatalf("formats %q %q", clock, words)
	}
	format.Set(CountdownWords)
	now.Set(deadline.Peek().Add(time.Second))
	tt.Frame()
	tt.Frame()
	if n != 1 || !tt.HasText("Time left, 0 s") {
		t.Fatalf("finished %d times, %v", n, tt.Texts())
	}
	if a := tt.Announcements(); len(a) != 1 || a[0] != "Time left: time is up." {
		t.Fatalf("announcements %q", a)
	}
	deadline.Set(deadline.Peek().Add(time.Minute))
	now.Set(deadline.Peek())
	tt.Frame()
	if n != 2 {
		t.Fatal("a new deadline should finish again")
	}
}

// TestClocksTickWhileShown drives the window's clock, which the other tests replace.
func TestClocksTickWhileShown(t *testing.T) {
	shown, finished := ui.NewSignal(true), 0
	sw := ui.NewSignalFunc(StopwatchState{}, nil)
	var deadline *ui.Signal[time.Time]
	tt := pickerOpen(t, 500, 400, func() {
		start := ui.Current().Now()
		deadline = ui.NewSignal(start.Add(2500 * time.Millisecond))
		ui.Show(shown, func() {
			Countdown(deadline.Get, CountdownOptions{OnFinish: func() { finished++ }})
			RelativeTime(func() time.Time { return start.Add(-time.Minute) }, RelativeTimeOptions{Location: time.UTC})
			Stopwatch(sw, StopwatchOptions{})
		})
	})
	if !tt.HasText("00:00:03") || !tt.HasText("1 minute ago") {
		t.Fatalf("start %v", tt.Texts())
	}
	tt.Advance(time.Second)
	if !tt.HasText("00:00:02") || finished != 0 {
		t.Fatalf("after a second %v", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("00:00:00") || finished != 1 {
		t.Fatalf("finished %d times, %v", finished, tt.Texts())
	}
	tt.Advance(time.Minute)
	if !tt.HasText("2 minutes ago") {
		t.Fatalf("relative time stands still: %v", tt.Texts())
	}
	deadline.Set(tt.Now().Add(5 * time.Second))
	tt.Frame()
	if !tt.HasText("00:00:05") {
		t.Fatalf("a new deadline after the end: %v", tt.Texts())
	}
	if err := tt.Click("Start"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(1250 * time.Millisecond)
	if !tt.HasText("00:01.2") {
		t.Fatalf("stopwatch %v", tt.Texts())
	}
	shown.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("%d timers outlive their clocks", n)
	}
}

func TestCountdownInvalidFormat(t *testing.T) {
	bad := func() CountdownFormat { return 7 }
	if !pickerPanics(func() {
		pickerOpen(t, 10, 10, func() { Countdown(func() time.Time { return tzNow }, CountdownOptions{Format: bad}) })
	}) {
		t.Fatal("expected panic")
	}
}

func TestCountdownSnapshot(t *testing.T) {
	deadline := time.Date(2026, time.October, 5, 12, 0, 0, 0, calTokyo)
	at := func(d time.Duration) func() time.Time { return func() time.Time { return deadline.Add(-d) } }
	snapshot(t, "countdown", 320, 140, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			Countdown(at(0), CountdownOptions{Now: at(3*time.Hour + 25*time.Second)})
			Countdown(at(0), CountdownOptions{Now: at(90 * time.Second), Format: func() CountdownFormat { return CountdownWords }})
		})
	})
}
