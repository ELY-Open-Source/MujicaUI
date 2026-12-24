package messaging_test

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func ExampleUserProfileCard() {
	profile := ui.NewSignal(messaging.UserProfile{Name: "Sakiko Togawa", Presence: messaging.PresenceBusy, Role: "Keyboard", Status: "In rehearsal"})
	view := func() {
		messaging.UserProfileCard(profile.Get, messaging.UserProfileCardOptions{Actions: func() {
			input.Button("Message", func() {}, input.ButtonOptions{})
		}})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleStatusSetter() {
	status := ui.NewSignal(messaging.CustomStatus{Emoji: "🎻", Text: "Rehearsing"})
	view := func() {
		messaging.StatusSetter(status, messaging.StatusSetterOptions{}).OnChange(func() {
			_ = status.Peek() // publish it; clear it once its Until passes
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleVideoCallGrid() {
	people := ui.NewSignalFunc([]messaging.CallParticipant{
		{ID: "1", Name: "Sakiko", Speaking: true}, // Frame: the latest decoded frame
		{ID: "2", Name: "Uika", Muted: true},
	}, nil)
	view := func() {
		messaging.VideoCallGrid(people, messaging.VideoCallGridOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExamplePinnedMessages() {
	pins := ui.NewSignalFunc([]messaging.ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}}, nil)
	view := func() {
		messaging.PinnedMessages(pins, messaging.PinnedMessagesOptions{
			OnUnpin: func(id string) { pins.Set(nil) }, // unpin it
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleThreadPanel() {
	open := ui.NewSignal(true)
	root := messaging.ChatEntry{ID: "r", Author: "Sakiko", Text: "Set list for Friday?"}
	replies := ui.NewSignalFunc([]messaging.ChatEntry(nil), nil)
	view := func() {
		messaging.ThreadPanel(open, root, replies, func(text string) {
			replies.Set(append(replies.Peek(), messaging.ChatEntry{ID: text, Author: "Me", Text: text, Own: true}))
		}, messaging.ThreadPanelOptions{})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleUnreadDivider() {
	view := func() {
		messaging.UnreadDivider(func() int { return 3 })
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleReadReceipt() {
	readers := []display.AvatarItem{{ID: "u", Name: "Uika"}, {ID: "m", Name: "Mutsumi"}}
	view := func() {
		messaging.ReadReceipt(func() messaging.ReceiptState { return messaging.ReceiptRead },
			messaging.ReadReceiptOptions{Readers: func() []display.AvatarItem { return readers }})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleRecipientInput() {
	to := ui.NewSignalFunc[[]string](nil, nil)
	contacts := []messaging.Contact{{Name: "Uika Misumi", Email: "uika@example.com"}}
	view := func() {
		messaging.RecipientInput(to, messaging.RecipientInputOptions{Contacts: func() []messaging.Contact { return contacts }, Label: "To"})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleQuotedText() {
	open := ui.NewSignal(false)
	view := func() {
		messaging.QuotedText("> Can you send the score?", open)
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}

func ExampleSnoozePicker() {
	until := ui.NewSignal(time.Time{})
	view := func() {
		messaging.SnoozePicker(until, messaging.SnoozePickerOptions{}).OnChange(func() {
			_ = until.Peek() // hide the mail until then
		})
	}
	ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
	// Output:
}
