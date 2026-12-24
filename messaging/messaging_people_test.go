package messaging

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var channelTestGroups = []ChannelGroup{
	{ID: "ch", Title: "Channels", Channels: []Channel{
		{ID: "general", Name: "general", Unread: 3},
		{ID: "rehearsal", Name: "rehearsal", Pinned: true},
		{ID: "random", Name: "random", Unread: 120, Muted: true},
	}},
	{ID: "dm", Title: "Direct messages", Channels: []Channel{{ID: "uika", Name: "Uika", Direct: true, Presence: PresenceOnline}}},
}

func channelTester(t *testing.T, sel *ui.Signal[string], disabled bool, n *int) *ui.Tester {
	t.Helper()
	return mediaOpen(t, 320, 480, func() {
		ui.Column().Style(s.Width(260)).Children(func() {
			ChannelList(sel, channelTestGroups, ChannelListOptions{}).Disabled(disabled).OnChange(func() { *n++ })
		})
	})
}

func memberTestList(n int) []Member {
	out := make([]Member, n)
	for i := range out {
		out[i] = Member{ID: fmt.Sprint("m", i), Name: fmt.Sprint("Member ", i), Presence: PresenceStatus(i % 4)}
	}
	out[0].Role = "Owner"
	return out
}
