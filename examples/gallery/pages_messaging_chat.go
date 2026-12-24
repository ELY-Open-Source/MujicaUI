package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func chatMessageDemo(log func(string)) {
	continued, edited, own := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	reply, reactions, reacted := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	mediaCheck(log, continued, "Merge consecutive messages")
	mediaCheck(log, edited, "Edited")
	mediaCheck(log, own, "Own message")
	mediaCheck(log, reply, "Reply slot")
	mediaCheck(log, reactions, "Reaction slot")
	at := time.Date(2026, 10, 5, 21, 7, 0, 0, time.Local)
	type look struct{ continued, edited, own, reply, reactions bool }
	ui.DynamicOn(func() look { return look{continued.Get(), edited.Get(), own.Get(), reply.Get(), reactions.Get()} }, func(l look) {
		messaging.ChatMessage(messaging.ChatEntry{ID: "1", Author: "Uika", Time: at, Text: "Rehearsal at nine.", Own: l.own}, messaging.ChatMessageOptions{})
		opts := messaging.ChatMessageOptions{Continued: l.continued}
		if l.reply {
			opts.Reply = func() {
				chat.QuoteReply("Sakiko", "When do we start?", func() { log("jump to quoted message") })
			}
		}
		if l.reactions {
			opts.Reactions = func() {
				input.Toggle(reacted, "Like", input.ToggleOptions{}).OnChange(func() { log(fmt.Sprintf("reaction %v", reacted.Peek())) })
			}
		}
		messaging.ChatMessage(messaging.ChatEntry{ID: "2", Author: "Uika", Time: at.Add(time.Minute), Text: "Bring the masks.", Own: l.own, Edited: l.edited}, opts)
	})
}

func unreadDividerDemo(log func(string)) {
	count := ui.NewSignal(3.0)
	root, _ := input.NumberInput(count, input.NumberInputOptions{Min: 0, Max: 999, Step: 1, Label: "Unread count"})
	root.OnChange(func() { log(fmt.Sprintf("unread %.0f", count.Peek())) })
	messaging.UnreadDivider(func() int { return int(count.Get()) })
	inputSection("Zero count", func() { messaging.UnreadDivider(func() int { return 0 }) })
}

func readReceiptDemo(log func(string)) {
	receipt := ui.NewSignal(messaging.ReceiptRead)
	readers := ui.NewSignal(true)
	limit := ui.NewSignal(3.0)
	items := []input.SelectOption[messaging.ReceiptState]{{Value: messaging.ReceiptSent, Label: "Sent"}, {Value: messaging.ReceiptDelivered, Label: "Delivered"}, {Value: messaging.ReceiptRead, Label: "Read"}}
	input.Select(receipt, items, input.SelectOptions{Label: "Receipt"}).OnChange(func() { log(fmt.Sprintf("receipt %d", receipt.Peek())) })
	mediaCheck(log, readers, "Reader avatars")
	root, _ := input.NumberInput(limit, input.NumberInputOptions{Min: 1, Max: 4, Step: 1, Label: "Max avatars"})
	root.OnChange(func() { log(fmt.Sprintf("max %.0f", limit.Peek())) })
	messaging.ReadReceipt(receipt.Get, messaging.ReadReceiptOptions{
		Max: func() int { return int(limit.Get()) },
		Readers: func() []display.AvatarItem {
			if !readers.Get() {
				return nil
			}
			return []display.AvatarItem{{ID: "uika", Name: "Uika"}, {ID: "mutsumi", Name: "Mutsumi"}, {ID: "umiri", Name: "Umiri"}, {ID: "nyamu", Name: "Nyamu"}}
		}})
}

func emojiPickerDemo(log func(string)) {
	recent := ui.NewSignalFunc([]string(nil), nil)
	tone := ui.NewSignal(0)
	picked := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	messaging.EmojiPicker(func(emoji string) {
		picked.Set(emoji)
		log("emoji " + emoji)
	}, messaging.EmojiPickerOptions{Recent: recent, Tone: tone}).Disabled(disabled)
	ui.Text(func() string { return "Picked: " + picked.Get() })
}

func pinnedMessagesDemo(log func(string)) {
	newPins := func() []messaging.ChatEntry {
		return []messaging.ChatEntry{{ID: "a", Author: "Sakiko", Text: "Rehearsal moves to nine."}, {ID: "b", Author: "Uika", Text: "Masks are in the hall."}}
	}
	pins := ui.NewSignalFunc(newPins(), nil)
	disabled := ui.NewSignal(false)
	jump := ui.NewSignal("")
	mediaCheck(log, disabled, "Disabled")
	input.Button("Restore pins", func() {
		pins.Set(newPins())
		log("pins restored")
	}, messagingSecondary())
	messaging.PinnedMessages(pins, messaging.PinnedMessagesOptions{Height: 180,
		OnJump: func(id string) {
			jump.Set(id)
			log("jump " + id)
		},
		OnUnpin: func(id string) {
			pins.Set(slices.DeleteFunc(slices.Clone(pins.Peek()), func(m messaging.ChatEntry) bool { return m.ID == id }))
			log("unpin " + id)
		}}).Disabled(disabled)
	ui.Text(func() string { return "Jump target: " + jump.Get() })
}

func threadPanelDemo(log func(string)) {
	open, disabled := ui.NewSignal(true), ui.NewSignal(false)
	replies := ui.NewSignalFunc([]messaging.ChatEntry{{ID: "1", Author: "Uika", Text: "Overture first."}}, nil)
	mediaCheck(log, disabled, "Disabled")
	input.Button("Open thread", func() {
		open.Set(true)
		log("thread opened")
	}, input.ButtonOptions{}).Disabled(disabled)
	ui.Watch(open.Get, func(now, prev bool) {
		if prev && !now {
			log("thread closed")
		}
	})
	ui.Row().Style(s.Height(420)).Disabled(disabled).Children(func() {
		messaging.ThreadPanel(open, messaging.ChatEntry{ID: "root", Author: "Sakiko", Text: "Set list for Friday?"}, replies, func(text string) {
			all := replies.Peek()
			replies.Set(append(slices.Clone(all), messaging.ChatEntry{ID: fmt.Sprint(len(all) + 1), Author: "Me", Text: text, Own: true}))
			log("reply sent")
		}, messaging.ThreadPanelOptions{})
	})
}
