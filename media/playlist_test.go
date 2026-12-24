package media

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func playlistItems(n int) []PlaylistItem {
	items := make([]PlaylistItem, n)
	for i := range items {
		items[i] = PlaylistItem{ID: fmt.Sprint("t", i), Title: fmt.Sprint("Track ", i), Duration: time.Duration(180+i) * time.Second}
	}
	return items
}

func playlistIDs(items []PlaylistItem) []string {
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	return ids
}

// playlistEvent is one report of the playlist.
type playlistEvent struct {
	Played, Removed string
	Moved           bool
}

func playlistTester(t *testing.T, items *ui.Signal[[]PlaylistItem], disabled bool, got *[]playlistEvent, changes *int) *ui.Tester {
	return snaptest.Open(t, 500, 420, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Disabled(disabled).Children(func() {
			Playlist(items, PlaylistOptions{Current: func() string { return "t1" },
				OnPlay:   func(id string) { *got = append(*got, playlistEvent{Played: id}) },
				OnRemove: func(id string) { *got = append(*got, playlistEvent{Removed: id}) },
				OnMove:   func() { *got = append(*got, playlistEvent{Moved: true}) },
			}).OnChange(func() { *changes++ })
		})
	})
}

func TestPlaylistKeyboard(t *testing.T) {
	items := ui.NewSignalFunc(playlistItems(4), nil)
	var got []playlistEvent
	n := 0
	tt := playlistTester(t, items, false, &got, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].Played != "t0" {
		t.Fatalf("Enter played %+v", got)
	}
	tt.Key(ui.Alt, ui.KeyDown)
	if !slices.Equal(playlistIDs(items.Peek()), []string{"t1", "t0", "t2", "t3"}) {
		t.Fatalf("Alt+Down order %v", playlistIDs(items.Peek()))
	}
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(playlistIDs(items.Peek()), []string{"t1", "t2", "t3"}) || got[len(got)-1].Removed != "t0" || n != 2 {
		t.Fatalf("Delete left %v, %+v, changes %d", playlistIDs(items.Peek()), got, n)
	}
	items.Set(playlistItems(1))
	tt.Frame()
	if !tt.HasText("Track 0") || tt.HasText("Track 2") || n != 2 {
		t.Fatalf("the app's items: texts %v changes %d", tt.Texts(), n)
	}
}

func TestPlaylistRemoveButtonAndDrag(t *testing.T) {
	items := ui.NewSignalFunc(playlistItems(4), nil)
	var got []playlistEvent
	n := 0
	tt := playlistTester(t, items, false, &got, &n)
	if err := tt.Click("Remove Track 3"); err != nil {
		t.Fatal(err)
	}
	if len(items.Peek()) != 3 || got[0].Removed != "t3" {
		t.Fatalf("remove button: %v", playlistIDs(items.Peek()))
	}
	a, _ := tt.Find("Track 0")
	b, _ := tt.Find("Track 2")
	tt.Press(ui.Point{X: a.X + 4, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(ui.Point{X: a.X + 4, Y: a.Y + a.H/2 + 10})
	tt.MoveTo(ui.Point{X: b.X + 4, Y: b.Y + b.H - 2})
	tt.Release(ui.Point{X: b.X + 4, Y: b.Y + b.H - 2})
	if !slices.Equal(playlistIDs(items.Peek()), []string{"t1", "t2", "t0"}) || !got[len(got)-1].Moved {
		t.Fatalf("drag order %v", playlistIDs(items.Peek()))
	}
}

func TestPlaylistBuildsOnlyVisible(t *testing.T) {
	items := ui.NewSignalFunc(playlistItems(100000), nil)
	var got []playlistEvent
	n := 0
	tt := playlistTester(t, items, false, &got, &n)
	tt.Frame()
	built := 0
	for _, s := range tt.Texts() {
		if len(s) > 6 && s[:6] == "Track " {
			built++
		}
	}
	if built == 0 || built > 40 {
		t.Fatalf("built %d rows of 100000", built)
	}
}

func TestPlaylistDisabledAndBad(t *testing.T) {
	items := ui.NewSignalFunc(playlistItems(3), nil)
	var got []playlistEvent
	n := 0
	tt := playlistTester(t, items, true, &got, &n)
	_ = tt.Click("Remove Track 0")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDelete)
	tt.Key(0, ui.KeyEnter)
	if len(items.Peek()) != 3 || len(got) != 0 {
		t.Fatalf("disabled playlist changed: %v %+v", playlistIDs(items.Peek()), got)
	}
	dup := ui.NewSignalFunc([]PlaylistItem{{ID: "a"}, {ID: "a"}}, nil)
	mediaPanics(t, "duplicate", func() { Playlist(dup, PlaylistOptions{}) })
}

func TestPlaylistSnapshot(t *testing.T) {
	items := ui.NewSignalFunc([]PlaylistItem{
		{ID: "a", Title: "Ave Mujica", Subtitle: "Overture", Duration: 245 * time.Second},
		{ID: "b", Title: "Imprisoned XII", Subtitle: "Act I", Duration: 302 * time.Second},
		{ID: "c", Title: "KiLLKiSS", Subtitle: "Act II", Duration: 268 * time.Second},
	}, nil)
	current := ui.NewSignal("b")
	snapshot(t, "playlist", 440, 240, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() {
			Playlist(items, PlaylistOptions{Current: current.Get, Height: 200})
		})
	})
}
