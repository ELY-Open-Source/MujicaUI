//go:build mujica_old

package messaging_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func ExampleChatMessage() {
	prev := messaging.ChatEntry{ID: "1", Author: "Uika", Time: time.Now(), Text: "Rehearsal at nine."}
	m := messaging.ChatEntry{ID: "2", Author: "Uika", Time: time.Now(), Text: "Bring the masks.", Edited: true}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.ChatMessage(c, prev, messaging.ChatMessageOptions{})
		messaging.ChatMessage(c, m, messaging.ChatMessageOptions{
			Continued: messaging.ChatContinues(prev, m),
			Reactions: func() { display.Tag(c, "👍 2", display.TagOptions{}) },
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMemberList() {
	var s messaging.MemberListState
	members := []messaging.Member{
		{ID: "1", Name: "Sakiko", Presence: messaging.PresenceOnline, Role: "Leader"},
		{ID: "2", Name: "Umiri", Presence: messaging.PresenceOffline},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := messaging.MemberList(c, &s, members, messaging.MemberListOptions{}); r.Opened != "" {
			_ = r.Opened // show that member's profile
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleUserProfileCard() {
	profile := messaging.UserProfile{Name: "Sakiko Togawa", Presence: messaging.PresenceBusy, Role: "Keyboard", Status: "In rehearsal"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.UserProfileCard(c, profile, messaging.UserProfileCardOptions{Actions: func() {
			input.Button(c, "Message", input.ButtonOptions{})
		}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOnlineStatus() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.OnlineStatus(c, messaging.PresenceAway, messaging.OnlineStatusOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStatusSetter() {
	status := messaging.CustomStatus{Emoji: "🎻", Text: "Rehearsing"}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if messaging.StatusSetter(c, &status, messaging.StatusSetterOptions{}).Changed() {
			_ = status // publish it; clear it once status.Until passes
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleVideoCallGrid() {
	people := []messaging.CallParticipant{
		{ID: "1", Name: "Sakiko", Speaking: true}, // Frame: the latest decoded frame
		{ID: "2", Name: "Uika", Muted: true},
	}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.VideoCallGrid(c, people, messaging.VideoCallGridOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEmojiPicker() {
	var recent []string
	tone := 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := messaging.EmojiPicker(c, messaging.EmojiPickerOptions{Recent: &recent, Tone: &tone}); r.Picked != "" {
			_ = r.Picked // insert it
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExamplePinnedMessages() {
	pins := []messaging.ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := messaging.PinnedMessages(c, pins, messaging.PinnedMessagesOptions{})
		if r.Unpinned != "" {
			pins = pins[:0] // unpin it
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThreadPanel() {
	open := true
	root := messaging.ChatEntry{ID: "r", Author: "Sakiko", Text: "Set list for Friday?"}
	var replies []messaging.ChatEntry
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := messaging.ThreadPanel(c, &open, root, replies, messaging.ThreadPanelOptions{}); r.Sent != "" {
			replies = append(replies, messaging.ChatEntry{ID: r.Sent, Author: "Me", Text: r.Sent, Own: true})
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailList() {
	var s data.ListState[string]
	mails := []messaging.MailItem{{ID: "1", From: "Sakiko", Subject: "Second act", Unread: true, Attachments: 1}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := messaging.MailList(c, &s, mails, messaging.MailListOptions{}); r.Starred != "" {
			mails[0].Starred = !mails[0].Starred
		}
	}
	ui.Render(view, 400, 300, 1)
}
