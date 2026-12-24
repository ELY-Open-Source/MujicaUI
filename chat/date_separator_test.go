package chat

import (
	"github.com/ELY-Open-Source/MujicaUI/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestDateSeparatorLabels(t *testing.T) {
	today := core.DateOf(chatNow)
	ran := 0
	for _, tc := range []struct {
		locale core.Locale
		day    core.Date
		want   string
	}{
		{core.EnUS, today, "Today"},
		{core.EnUS, today.AddDays(-1), "Yesterday"},
		{core.EnUS, core.Date{Year: 2026, Month: 9, Day: 1}, "Tuesday, September 1, 2026"},
		{core.ZhCN, today, "今天"},
		{core.ZhCN, today.AddDays(-1), "昨天"},
		{core.ZhCN, core.Date{Year: 2026, Month: 9, Day: 1}, "2026年9月1日 星期二"},
	} {
		ran++
		tt := ui.NewTester(func() {
			core.Use(func() core.Settings { return core.Settings{Locale: tc.locale} }, func() {
				DateSeparator(tc.day, DateSeparatorOptions{Today: today})
			})
		}, 500, 80)
		if !tt.HasText(tc.want) {
			t.Errorf("%s %v: texts %q", tc.locale, tc.day, tt.Texts())
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestDateSeparatorShortStamp(t *testing.T) {
	var got []string
	render(func() {
		today := core.DateOf(chatNow)
		got = []string{DateSeparatorWhen(chatNow, today), DateSeparatorWhen(chatNow.AddDate(0, 0, -1), today),
			DateSeparatorWhen(chatNow.AddDate(0, -2, 0), today)}
	})
	if got[0] != "15:30" || got[1] != "Yesterday" || got[2] != "August 5" {
		t.Fatalf("stamps %q", got)
	}
}

func TestDateSeparatorRejectsInvalid(t *testing.T) {
	mustPanic(t, "mujica: DateSeparator needs a valid date", func() {
		render(func() { DateSeparator(core.Date{Year: 2026, Month: 2, Day: 30}, DateSeparatorOptions{}) })
	})
}

func TestDateSeparatorSnapshot(t *testing.T) {
	snapshot(t, "date_separator", 520, 110, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			DateSeparator(core.DateOf(chatNow), DateSeparatorOptions{Today: core.DateOf(chatNow)})
			DateSeparator(core.Date{Year: 2026, Month: 9, Day: 1}, DateSeparatorOptions{Today: core.DateOf(chatNow)})
		})
	})
}
