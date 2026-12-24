package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestRelativeTimeWording(t *testing.T) {
	var en, zh []string
	cases := []time.Duration{10 * time.Second, -90 * time.Second, 3 * time.Minute, 5 * time.Hour, -25 * time.Hour, 40 * 24 * time.Hour, 800 * 24 * time.Hour}
	for _, loc := range []core.Locale{core.EnUS, core.ZhCN} {
		snaptest.Open(t, 10, 10, core.Settings{Locale: loc}, ui.TesterOptions{}, func() {
			var out []string
			for _, d := range cases {
				out = append(out, RelativeTimeText(d))
			}
			if loc == core.EnUS {
				en = out
			} else {
				zh = out
			}
		})
	}
	wantEn := []string{"just now", "in 1 minute", "3 minutes ago", "5 hours ago", "in 1 day", "1 month ago", "2 years ago"}
	wantZh := []string{"刚刚", "1 分钟后", "3 分钟前", "5 小时前", "1 天后", "1 个月前", "2 年前"}
	for i := range cases {
		if en[i] != wantEn[i] || zh[i] != wantZh[i] {
			t.Fatalf("%v: %q %q", cases[i], en[i], zh[i])
		}
	}
}

func TestRelativeTimeRefreshFollowsDistance(t *testing.T) {
	for _, c := range []struct{ d, next time.Duration }{
		{10*time.Second + 300*time.Millisecond, 700 * time.Millisecond},
		{5*time.Minute + 20*time.Second, 40 * time.Second},
		{3*time.Hour + 15*time.Minute, 45 * time.Minute},
		{-(90 * time.Second), 1 * time.Second},
	} {
		if got := relativeTimeNext(c.d); got != c.next {
			t.Errorf("%v: next %v, want %v", c.d, got, c.next)
		}
	}
}

func TestRelativeTimeShowsExactTimeAndStopsWhenHidden(t *testing.T) {
	at := func() time.Time { return time.Date(2026, time.October, 5, 9, 0, 0, 0, time.UTC) }
	shown := ui.NewSignal(true)
	tt := pickerOpen(t, 300, 100, func() {
		ui.Show(shown, func() {
			RelativeTime(at, RelativeTimeOptions{Location: calTokyo, Now: func() time.Time { return at().Add(3 * time.Hour) }})
		})
	})
	if !tt.HasText("3 hours ago, 2026-10-05 18:00 JST") {
		t.Fatalf("texts %v", tt.Texts())
	}
	shown.Set(false)
	tt.Frame()
	if tt.HasText("ago") {
		t.Fatal("hidden text remains")
	}
	if !pickerPanics(func() { pickerOpen(t, 10, 10, func() { RelativeTime(at, RelativeTimeOptions{}) }) }) {
		t.Fatal("expected panic without Location")
	}
}

func TestRelativeTimeSnapshot(t *testing.T) {
	at := time.Date(2026, time.October, 5, 9, 0, 0, 0, calTokyo)
	after := func(d time.Duration) func() time.Time { return func() time.Time { return at.Add(d) } }
	snapshot(t, "relative_time", 260, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			RelativeTime(after(0), RelativeTimeOptions{Location: calTokyo, Now: after(20 * time.Second)})
			RelativeTime(after(0), RelativeTimeOptions{Location: calTokyo, Now: after(-2 * time.Hour)})
			RelativeTime(after(0), RelativeTimeOptions{Location: calTokyo, Now: after(72 * time.Hour)})
		})
	})
}
