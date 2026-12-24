package datetime

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var calTokyo = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		panic(err)
	}
	return loc
}()

// calEvent is an event on calendarToday's month in Tokyo.
func calEvent(id string, day, h, m, mins int) CalendarEvent {
	s := time.Date(2026, time.October, day, h, m, 0, 0, calTokyo)
	return CalendarEvent{ID: id, Title: "Event " + id, Start: s, End: s.Add(time.Duration(mins) * time.Minute)}
}

// calFixed is an event that never changes.
func calFixed(ev CalendarEvent) func() CalendarEvent { return func() CalendarEvent { return ev } }

func TestEventChipShowsZoneTimeAndClicks(t *testing.T) {
	ev := calEvent("a", 6, 9, 30, 90)
	ev.Start, ev.End = ev.Start.UTC(), ev.End.UTC()
	n := 0
	tt := calendarOpen(t, 300, 200, func() { EventChip(calFixed(ev), func() { n++ }, EventChipOptions{Location: calTokyo}) })
	if !tt.HasText("09:30 – 11:00") || !tt.HasText("Event a") {
		t.Fatalf("chip should show Tokyo wall time: %v", tt.Texts())
	}
	label := "Event a, 09:30 – 11:00"
	_ = tt.Click(label)
	tt.Key(0, ui.KeyEnter)
	if n != 2 {
		t.Fatalf("clicks %d", n)
	}
}

func TestEventChipTruncatesAndAllDay(t *testing.T) {
	ev := calEvent("b", 6, 0, 0, 24*60)
	ev.AllDay, ev.Title = true, strings.Repeat("Long title ", 20)
	var chip ui.Element
	tt := calendarOpen(t, 300, 200, func() {
		ui.Column().Style(s.Width(120)).Children(func() {
			chip = EventChip(calFixed(ev), func() {}, EventChipOptions{Location: calTokyo, Inline: true})
		})
	})
	w := chip.Bounds().W
	if w == 0 || w > 120 || !tt.HasText("All day") {
		t.Fatalf("width %v texts %v", w, tt.Texts())
	}
}

func TestEventChipDisabledAndInvalid(t *testing.T) {
	ev := calEvent("c", 6, 9, 0, 30)
	n := 0
	tt := calendarOpen(t, 300, 200, func() {
		EventChip(calFixed(ev), func() { n++ }, EventChipOptions{Location: calTokyo}).Disabled(true)
	})
	_ = tt.Click("Event c, 09:00 – 09:30")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if n != 0 {
		t.Fatal("disabled chip clicked")
	}
	calendarPanics(t, "mujica: EventChip needs a Location", func() { EventChip(calFixed(ev), func() {}, EventChipOptions{}) })
	calendarPanics(t, "EventChip requires non-nil ev", func() { EventChip(nil, func() {}, EventChipOptions{Location: calTokyo}) })
	calendarPanics(t, "EventChip requires non-nil onClick", func() { EventChip(calFixed(ev), nil, EventChipOptions{Location: calTokyo}) })
	ev.Color = 9
	calendarPanics(t, "mujica: EventColor 9 out of range", func() { EventChip(calFixed(ev), func() {}, EventChipOptions{Location: calTokyo}) })
}

func TestEventChipFollowsEventAndSelected(t *testing.T) {
	ev, selected := ui.NewSignalFunc(calEvent("a", 6, 9, 0, 60), nil), ui.NewSignal(false)
	tt := calendarOpen(t, 300, 200, func() {
		EventChip(ev.Get, func() {}, EventChipOptions{Location: calTokyo, Selected: selected.Get}).Style(s.Width(200))
	})
	k := theme.Light()
	check := func(name string, bar, face s.Color) {
		t.Helper()
		tt.Advance(time.Second)
		if img := tt.Image(); !datetimeNear(img.RGBAAt(1, 20), bar) || !datetimeNear(img.RGBAAt(190, 20), face) {
			t.Errorf("%s: bar %v face %v", name, img.RGBAAt(1, 20), img.RGBAAt(190, 20))
		}
	}
	check("plain", k.AccentText, k.AccentText.Alpha(0.14).Over(k.Surface))
	next := calEvent("a", 6, 10, 0, 60)
	next.Title, next.Color = "Renamed", EventDanger
	ev.Set(next)
	check("another color", k.Danger, k.Danger.Alpha(0.14).Over(k.Surface))
	if !tt.HasText("Renamed, 10:00 – 11:00") {
		t.Errorf("texts %v", tt.Texts())
	}
	selected.Set(true)
	check("selected", k.Danger, k.Selection)
}

func TestEventPaletteContrast(t *testing.T) {
	for _, k := range []theme.Tokens{theme.Light(), theme.Dark()} {
		for i, col := range eventPalette(k) {
			if r := theme.Contrast(col, k.Surface); r < 3 {
				t.Errorf("dark=%v color %d contrast %.2f", k.Dark, i, r)
			}
		}
	}
}

func TestEventColumns(t *testing.T) {
	col, cols := eventColumns([]eventSpan{{0, 2}, {1, 3}, {1.5, 2.5}, {2, 4}, {5, 6}})
	want := []int{0, 1, 2, 0, 0}
	wantN := []int{3, 3, 3, 3, 1}
	for i := range want {
		if col[i] != want[i] || cols[i] != wantN[i] {
			t.Fatalf("columns %v of %v", col, cols)
		}
	}
}

func TestEventChipSnapshot(t *testing.T) {
	evs := []CalendarEvent{calEvent("1", 6, 9, 0, 60), calEvent("2", 6, 13, 0, 30), calEvent("3", 6, 15, 0, 45)}
	evs[1].Color, evs[2].Color = EventSuccess, EventWarning
	snapshot(t, "event_chip", 420, 150, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8)).Children(func() {
			EventChip(calFixed(evs[0]), func() {}, EventChipOptions{Location: calTokyo})
			EventChip(calFixed(evs[1]), func() {}, EventChipOptions{Location: calTokyo, Selected: func() bool { return true }})
			EventChip(calFixed(evs[2]), func() {}, EventChipOptions{Location: calTokyo, Inline: true})
		})
	})
}
