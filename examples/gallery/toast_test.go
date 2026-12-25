package main

import (
	"slices"
	"testing"
	"time"
)

// Page 092 logs toast events only while it shows.
func TestToastPageReleasesCallbacks(t *testing.T) {
	g, tt := compositeTester(overtureID)
	g.selected.Set("092")
	tt.Frame()
	closeOne := func() {
		t.Helper()
		click(t, tt, "Dismiss notification")
		tt.Advance(time.Second)
	}
	click(t, tt, "Show toast")
	tt.Advance(time.Second)
	closeOne()
	heard := func() []string {
		var out []string
		for _, e := range g.events.Peek() {
			if e.page == "092" {
				out = append(out, e.text)
			}
		}
		return out
	}
	want := []string{"toast: show 1", "toast: closed 1"}
	if got := heard(); !slices.Equal(got, want) {
		t.Fatalf("on page 092: %q", got)
	}
	click(t, tt, "Show toast")
	g.selected.Set("093")
	tt.Advance(time.Second)
	closeOne()
	want = append(want, "toast: show 2")
	if got := heard(); !slices.Equal(got, want) {
		t.Fatalf("after leaving page 092: %q", got)
	}
}
