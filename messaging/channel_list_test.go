package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChannelListSelectFoldAndOrder(t *testing.T) {
	sel, n := ui.NewSignal(""), 0
	tt := channelTester(t, sel, false, &n)
	if err := tt.Click("random, 120 unread"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != "random" || n != 1 || !tt.HasText("99+") {
		t.Fatalf("selected %q, changes %d", sel.Peek(), n)
	}
	pinned, _ := tt.Find("rehearsal")
	general, _ := tt.Find("general, 3 unread")
	if pinned.Y >= general.Y {
		t.Fatal("pinned channel not first")
	}
	if err := tt.Click("Direct messages"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Uika") {
		t.Fatal("folded group still shows its channels")
	}
}

func TestChannelListKeyboard(t *testing.T) {
	sel, n := ui.NewSignal(""), 0
	tt := channelTester(t, sel, false, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "rehearsal" {
		t.Fatalf("Down, Enter chose %q", sel.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("general") {
		t.Fatal("Left on a header did not fold it")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("general") {
		t.Fatal("Right did not unfold")
	}
}

func TestChannelListFollowsOutside(t *testing.T) {
	sel := ui.NewSignal("")
	groups := ui.NewSignalFunc(channelTestGroups, func(_, _ []ChannelGroup) bool { return false })
	tt := mediaOpen(t, 320, 480, func() { ChannelList(sel, groups, ChannelListOptions{}) })
	sel.Set("general")
	groups.Set([]ChannelGroup{{ID: "ch", Title: "Rooms", Channels: []Channel{{ID: "general", Name: "lobby", Unread: 7}}}})
	tt.Frame()
	if !tt.HasText("Rooms") || !tt.HasText("lobby") || !tt.HasText("7") || tt.HasText("Uika") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestChannelListDisabledAndBad(t *testing.T) {
	sel, n := ui.NewSignal(""), 0
	tt := channelTester(t, sel, true, &n)
	_ = tt.Click("rehearsal")
	if sel.Peek() != "" || n != 0 {
		t.Fatal("disabled list chose")
	}
	dup := []ChannelGroup{{ID: "a", Title: "A", Channels: []Channel{{ID: "x", Name: "x"}, {ID: "x", Name: "y"}}}}
	mediaPanics(t, "mujica: ChannelList needs unique channel IDs", func() { ChannelList(sel, dup, ChannelListOptions{}) })
}

func TestChannelListSnapshot(t *testing.T) {
	sel := ui.NewSignal("general")
	snapshot(t, "channel_list", 300, 300, func() {
		ui.Column().Style(s.Padding(20), s.Width(260)).Children(func() { ChannelList(sel, channelTestGroups, ChannelListOptions{}) })
	})
}
