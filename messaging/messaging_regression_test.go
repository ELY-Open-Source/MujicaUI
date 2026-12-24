package messaging

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMessagingLargeListsBounded(t *testing.T) {
	const count = 100000
	channels := make([]Channel, count)
	pins := make([]ChatEntry, count)
	for i := range count {
		channels[i] = Channel{ID: fmt.Sprint(i), Name: fmt.Sprint("Channel ", i)}
		pins[i] = ChatEntry{ID: fmt.Sprint(i), Author: "Author", Text: fmt.Sprint("Pinned ", i)}
	}
	cases := 0
	for _, name := range []string{"channels", "pins"} {
		t.Run(name, func(t *testing.T) {
			cases++
			selected := ui.NewSignal("")
			groups := []ChannelGroup{{ID: "g", Title: "Group", Channels: channels}}
			tt := mediaOpen(t, 400, 300, func() {
				ui.Column().Style(s.Height(280)).Children(func() {
					if name == "channels" {
						ChannelList(selected, groups, ChannelListOptions{Height: 240})
					} else {
						PinnedMessages(pins, PinnedMessagesOptions{Height: 240})
					}
				})
			})
			prefix := "Channel "
			if name == "pins" {
				prefix = "Pinned "
			}
			n := 0
			for _, text := range tt.Texts() {
				if len(text) >= len(prefix) && text[:len(prefix)] == prefix {
					n++
				}
			}
			if n == 0 || n > 60 {
				t.Fatalf("built %d of %d", n, count)
			}
			r, _ := tt.Find(prefix + "1")
			tt.Scroll(ui.Point{X: r.X, Y: r.Y}, 0, 20000)
			tt.Advance(time.Second)
			if tt.HasText(prefix+"1") || !strings.Contains(strings.Join(tt.Texts(), " "), prefix) {
				t.Fatalf("no far rows after a scroll: %v", tt.Texts())
			}
		})
	}
	if cases == 0 {
		t.Fatal("no case ran")
	}
}
