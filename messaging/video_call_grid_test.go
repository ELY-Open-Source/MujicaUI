package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestVideoCallGridTilesAndSpeaker(t *testing.T) {
	people := ui.NewSignalFunc([]CallParticipant{{ID: "1", Name: "Sakiko", Speaking: true}, {ID: "2", Name: "Uika", Muted: true, Frame: mediaTestBitmap(32, 18)},
		{ID: "3", Name: "Mutsumi", CameraOff: true}, {ID: "4", Name: "Umiri"}, {ID: "5", Name: "Nyamu"}}, nil)
	var rects []ui.Rect
	tt := mediaOpen(t, 700, 600, func() {
		ui.Column().Style(s.Width(600)).Children(func() { VideoCallGrid(people, VideoCallGridOptions{}) })
	})
	for _, name := range []string{"Sakiko, speaking", "Uika, muted", "Mutsumi, camera off", "Umiri", "Nyamu"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no tile %q in %v", name, tt.Texts())
		}
		rects = append(rects, r)
	}
	if rects[3].Y <= rects[0].Y || rects[1].Y != rects[0].Y || rects[2].Y != rects[0].Y {
		t.Fatalf("tiles %v", rects)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Uika, muted") {
		t.Fatal("arrows do not move between tiles")
	}
	next := append([]CallParticipant(nil), people.Peek()...)
	next[1].Muted, next[1].Speaking = false, true
	people.Set(next)
	tt.Frame()
	if !tt.Focused("Uika, speaking") {
		t.Fatalf("a changed tile lost the focus or its look: %v", tt.Texts())
	}
	mediaPanics(t, "mujica: VideoCallGrid participants need unique IDs and names: a", func() {
		VideoCallGrid([]CallParticipant{{ID: "a", Name: "A"}, {ID: "a", Name: "B"}}, VideoCallGridOptions{})
	})
}

func TestVideoCallGridSnapshot(t *testing.T) {
	people := []CallParticipant{{ID: "1", Name: "Sakiko", Speaking: true, Frame: mediaTestBitmap(160, 90)}, {ID: "2", Name: "Uika", Muted: true},
		{ID: "3", Name: "Mutsumi", CameraOff: true}, {ID: "4", Name: "Umiri", Frame: mediaTestBitmap(90, 160)}}
	snapshot(t, "video_call_grid", 520, 340, func() {
		ui.Column().Style(s.Padding(20), s.Width(480)).Children(func() { VideoCallGrid(people, VideoCallGridOptions{}) })
	})
}
