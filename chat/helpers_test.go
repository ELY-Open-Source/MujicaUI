package chat

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snapshotAfter(t, name, w, h, view, nil)
}

// snapshotAfter is snapshot with drive sending input before the capture.
func snapshotAfter(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, drive)
}

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	return snaptest.Encode(t, img)
}

// open shows view in core.Use and checks the four reports as the test ends.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// mustPanic runs fn, which must panic with want.
func mustPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := fmt.Sprint(recover()); !strings.Contains(got, want) {
			t.Errorf("panic %q, want %q", got, want)
		}
	}()
	fn()
}

// render builds view once in core.Use.
func render(view func()) {
	ui.NewTester(func() { core.Use(nil, view) }, 100, 100)
}

// chatNow is the fixed clock of the chat tests.
var chatNow = time.Date(2026, time.October, 5, 15, 30, 0, 0, time.UTC)

func chatCards() []CapabilityCard {
	return []CapabilityCard{
		{ID: "write", Title: "Write", Description: "Letters, speeches and verse.", Icon: icons.Must("file-text"), Examples: []string{"Draft a royal decree"}},
		{ID: "plan", Title: "Plan", Description: "Banquets, seating and schedules.", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball for 200 guests"}},
		{ID: "research", Title: "Research", Description: "History, heraldry and music.", Icon: icons.Must("search"), Examples: []string{"Explain the minuet"}},
	}
}

// chatTester shows view in a padded column of a w by h window.
func chatTester(w, h int, view func()) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(10), s.Grow(1)).Children(view)
		})
	}, float32(w), float32(h))
}
