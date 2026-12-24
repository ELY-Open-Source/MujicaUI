//go:build mujica_old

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
	selected := "general"
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if messaging.ChannelList(c, &selected, groups, messaging.ChannelListOptions{}).Changed() {
			_ = selected // show that channel
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleUnreadDivider() {
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.UnreadDivider(c, 3)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleReadReceipt() {
	readers := []display.AvatarItem{{Name: "Uika"}, {Name: "Mutsumi"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.ReadReceipt(c, messaging.ReceiptRead, messaging.ReadReceiptOptions{Readers: readers})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCallControls() {
	st := messaging.CallState{}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.CallControls(c, st, messaging.CallControlsOptions{
			OnMute:   func(on bool) { st.Muted = on },
			OnCamera: func(off bool) { st.CameraOff = off },
			OnShare:  func(on bool) { st.Sharing = on },
			OnHangUp: func() {}, // leave the call
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleIncomingCallDialog() {
	ringing := true
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.IncomingCallDialog(c, &ringing, messaging.IncomingCall{Caller: "Sakiko", Video: true}, messaging.IncomingCallOptions{
			OnAccept:  func(video bool) {}, // join, with the camera on when video
			OnDecline: func() {},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailReader() {
	m := messaging.Mail{From: "Sakiko", Subject: "Second act", Body: "The score is attached.\n> Can you send it?",
		Attachments: []messaging.MailAttachment{{Name: "score.pdf", Size: 2048}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if r := messaging.MailReader(c, m); r.Link != "" {
			c.OpenURL(r.Link)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleMailComposer() {
	draft := messaging.MailDraft{To: []string{"uika@example.com"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := messaging.MailComposer(c, &draft, messaging.MailComposerOptions{
			OnSaveDraft: func(d messaging.MailDraft) {}, // store d
		})
		if r.Sent {
			draft = messaging.MailDraft{}
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleRecipientInput() {
	var to []string
	contacts := []messaging.Contact{{Name: "Uika Misumi", Email: "uika@example.com"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.RecipientInput(c, &to, messaging.RecipientInputOptions{Contacts: contacts, Label: "To"})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleQuotedText() {
	open := false
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		messaging.QuotedText(c, "> Can you send the score?", &open)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSnoozePicker() {
	var until time.Time
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if messaging.SnoozePicker(c, &until, messaging.SnoozePickerOptions{}).Changed() {
			_ = until // hide the mail until then
		}
	}
	ui.Render(view, 400, 300, 1)
}
