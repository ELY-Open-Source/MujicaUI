package messaging

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPinnedMessages(t *testing.T) {
	pins := ui.NewSignalFunc([]ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}, {ID: "b", Author: "Uika", Text: "Masks are in the hall."}}, nil)
	var jumps, unpins []string
	tt := mediaOpen(t, 500, 400, func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			PinnedMessages(pins, PinnedMessagesOptions{OnJump: func(id string) { jumps = append(jumps, id) },
				OnUnpin: func(id string) { unpins = append(unpins, id) }})
		})
	})
	if !tt.HasText("Pinned messages (2)") {
		t.Fatalf("texts %v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if err := tt.Click("Unpin Uika's message"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(jumps, []string{"a"}) || !slices.Equal(unpins, []string{"b"}) {
		t.Fatalf("jumps %v unpins %v", jumps, unpins)
	}
	pins.Set(nil)
	tt.Frame()
	if !tt.HasText("No pinned messages") {
		t.Fatal("no empty state")
	}
	mediaPanics(t, "mujica: PinnedMessages entries need ID and Author", func() {
		PinnedMessages([]ChatEntry{{ID: "a"}}, PinnedMessagesOptions{})
	})
}

func TestPinnedMessagesSnapshot(t *testing.T) {
	pins := []ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}, {ID: "b", Author: "Uika", Text: "Masks are in the hall."}}
	snapshot(t, "pinned_messages", 440, 200, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() { PinnedMessages(pins, PinnedMessagesOptions{}) })
	})
}
