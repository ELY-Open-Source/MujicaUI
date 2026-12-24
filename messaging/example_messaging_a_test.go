package messaging_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func ExampleChannelList() {
	groups := []messaging.ChannelGroup{{ID: "ch", Title: "Channels", Channels: []messaging.Channel{
		{ID: "general", Name: "general", Unread: 3},
		{ID: "rehearsal", Name: "rehearsal", Pinned: true},
	}}}
	selected := ui.NewSignal("general")
	view := func() {
		core.Use(nil, func() {
			messaging.ChannelList(selected, groups, messaging.ChannelListOptions{}).OnChange(func() {
				_ = selected.Get() // show that channel
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleChatMessage() {
	prev := messaging.ChatEntry{ID: "1", Author: "Uika", Time: time.Now(), Text: "Rehearsal at nine."}
	m := messaging.ChatEntry{ID: "2", Author: "Uika", Time: time.Now(), Text: "Bring the masks.", Edited: true}
	view := func() {
		core.Use(nil, func() {
			messaging.ChatMessage(prev, messaging.ChatMessageOptions{})
			messaging.ChatMessage(m, messaging.ChatMessageOptions{
				Continued: messaging.ChatContinues(prev, m),
				Reactions: func() { display.Tag("👍 2", display.TagOptions{}) },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMemberList() {
	selected := ui.NewSignal("")
	members := []messaging.Member{
		{ID: "1", Name: "Sakiko", Presence: messaging.PresenceOnline, Role: "Leader"},
		{ID: "2", Name: "Umiri", Presence: messaging.PresenceOffline},
	}
	view := func() {
		core.Use(nil, func() {
			messaging.MemberList(selected, members, messaging.MemberListOptions{
				OnOpen: func(id string) {}, // show that member's profile
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOnlineStatus() {
	presence := ui.NewSignal(messaging.PresenceAway)
	view := func() {
		core.Use(nil, func() {
			messaging.OnlineStatus(presence.Get, messaging.OnlineStatusOptions{})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCallControls() {
	st := ui.NewSignal(messaging.CallState{})
	set := func(change func(*messaging.CallState)) {
		next := st.Peek()
		change(&next)
		st.Set(next)
	}
	view := func() {
		core.Use(nil, func() {
			messaging.CallControls(st.Get, messaging.CallControlsOptions{
				OnMute:   func(on bool) { set(func(s *messaging.CallState) { s.Muted = on }) },
				OnCamera: func(off bool) { set(func(s *messaging.CallState) { s.CameraOff = off }) },
				OnShare:  func(on bool) { set(func(s *messaging.CallState) { s.Sharing = on }) },
				OnHangUp: func() {}, // leave the call
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleIncomingCallDialog() {
	ringing := ui.NewSignal(true)
	call := func() messaging.IncomingCall { return messaging.IncomingCall{Caller: "Sakiko", Video: true} }
	view := func() {
		core.Use(nil, func() {
			messaging.IncomingCallDialog(ringing, call, messaging.IncomingCallOptions{
				OnAccept:  func(video bool) {}, // join, with the camera on when video
				OnDecline: func() {},
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleEmojiPicker() {
	recent := ui.NewSignalFunc([]string(nil), func(_, _ []string) bool { return false })
	tone := ui.NewSignal(0)
	view := func() {
		core.Use(nil, func() {
			messaging.EmojiPicker(func(emoji string) {}, // insert it
				messaging.EmojiPickerOptions{Recent: recent, Tone: tone})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailList() {
	selected := ui.NewSignal("")
	mails := ui.NewSignalFunc([]messaging.MailItem{{ID: "1", From: "Sakiko", Subject: "Second act", Unread: true, Attachments: 1}},
		func(_, _ []messaging.MailItem) bool { return false })
	view := func() {
		core.Use(nil, func() {
			messaging.MailList(selected, mails, messaging.MailListOptions{OnStar: func(id string) {
				next := mails.Peek()
				next[0].Starred = !next[0].Starred
				mails.Set(next)
			}})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailReader() {
	m := messaging.Mail{From: "Sakiko", Subject: "Second act", Body: "The score is attached.\n> Can you send it?",
		Attachments: []messaging.MailAttachment{{Name: "score.pdf", Size: 2048}}}
	view := func() {
		core.Use(nil, func() {
			c := ui.Current()
			messaging.MailReader(func() messaging.Mail { return m }, messaging.MailReaderOptions{
				OnLink: func(url string) { c.OpenURL(url) },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailComposer() {
	draft := ui.NewSignalFunc(messaging.MailDraft{To: []string{"uika@example.com"}},
		func(_, _ messaging.MailDraft) bool { return false })
	view := func() {
		core.Use(nil, func() {
			messaging.MailComposer(draft, messaging.MailComposerOptions{
				OnSaveDraft: func(d messaging.MailDraft) {}, // store d
				OnSend:      func() { draft.Set(messaging.MailDraft{}) },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}
