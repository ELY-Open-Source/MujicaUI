package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tzNow = time.Date(2026, time.July, 1, 12, 0, 0, 0, time.UTC)

func timezoneTester(t *testing.T, value *ui.Signal[string], opts TimezoneSelectOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.Now = func() time.Time { return tzNow }
	return pickerOpen(t, 520, 640, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(TimezoneSelect(value, opts), changes, off)
		})
	})
}

// zoneListed reports whether a row of the list has this name.
func zoneListed(tt *ui.Tester, name string) bool {
	_, ok := tt.AccessByRole(ui.RoleButton, name)
	return ok
}

func TestTimezoneSelectSearchByNameAndOffset(t *testing.T) {
	zone, n := ui.NewSignal(""), 0
	tt := timezoneTester(t, zone, TimezoneSelectOptions{}, &n)
	_ = tt.Click("Time zone")
	if !tt.HasText("Common") || !zoneListed(tt, "UTC+09:00 Asia/Tokyo") || !zoneListed(tt, "UTC−04:00 America/New York") {
		t.Fatalf("summer offsets and sections: %v", tt.Texts()[:12])
	}
	tt.Type("kolk")
	if !zoneListed(tt, "UTC+05:30 Asia/Kolkata") || zoneListed(tt, "UTC+09:00 Asia/Tokyo") {
		t.Fatalf("name search: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if zone.Peek() != "Asia/Kolkata" || n != 1 || !tt.HasText("UTC+05:30 · Asia/Kolkata") {
		t.Fatalf("Enter picked %q", zone.Peek())
	}
	_ = tt.Click("Time zone")
	tt.Type("+12:45")
	tt.Key(0, ui.KeyEnter)
	if zone.Peek() != "Pacific/Chatham" {
		t.Fatalf("offset search picked %q", zone.Peek())
	}
}

func TestTimezoneSelectKeysCommonClickEmpty(t *testing.T) {
	zone, n := ui.NewSignal("UTC"), 0
	tt := timezoneTester(t, zone, TimezoneSelectOptions{Common: []string{"Europe/Paris"}, Zones: []string{"Asia/Tokyo", "Europe/Paris"}}, &n)
	_ = tt.Click("Time zone")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if zone.Peek() != "Asia/Tokyo" || n != 1 {
		t.Fatalf("Down then Enter picked %q", zone.Peek())
	}
	_ = tt.Click("Time zone")
	_ = tt.Click("UTC+02:00 Europe/Paris")
	if zone.Peek() != "Europe/Paris" {
		t.Fatalf("click picked %q", zone.Peek())
	}
	_ = tt.Click("Time zone")
	tt.Type("atlantis")
	if !tt.HasText("No matching time zone.") {
		t.Fatal("no empty state")
	}
}

func TestTimezoneSelectDisabledAndInvalid(t *testing.T) {
	zone, n := ui.NewSignal("UTC"), 0
	tt := timezoneTester(t, zone, TimezoneSelectOptions{}, &n, ui.NewSignal(true))
	_ = tt.Click("Time zone")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if tt.HasText("Common") {
		t.Fatal("disabled select opened")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for an unknown zone")
		}
	}()
	timezoneTester(t, ui.NewSignal("Mars/Olympus"), TimezoneSelectOptions{}, &n)
}

func TestTimezoneOffsetHalfHours(t *testing.T) {
	if got := TimezoneOffset(timezoneLoad("America/St_Johns"), tzNow); got != "UTC−02:30" {
		t.Fatalf("offset %q", got)
	}
}

func TestTimezoneSelectSnapshot(t *testing.T) {
	zone := ui.NewSignal("Asia/Shanghai")
	snapshot(t, "timezone_select", 420, 80, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { TimezoneSelect(zone, TimezoneSelectOptions{Now: func() time.Time { return tzNow }}) })
	})
}
