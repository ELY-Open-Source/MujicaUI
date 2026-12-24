package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func mailListDemo(log func(string)) {
	focused := ui.NewSignal("")
	selection := ui.NewSet[string]()
	mails := ui.NewSignalFunc([]messaging.MailItem{
		{ID: "1", From: "Sakiko", Subject: "Second act", Snippet: "The score is attached.", Unread: true, Attachments: 2},
		{ID: "2", From: "Uika", Subject: "Costumes", Snippet: "Fittings on Thursday.", Starred: true},
		{ID: "3", From: "Umiri", Subject: "Venue", Snippet: "The hall is booked."},
	}, nil)
	disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
	opened := ui.NewSignal("")
	edit := func(id string, change func(*messaging.MailItem)) {
		next := slices.Clone(mails.Peek())
		if i := slices.IndexFunc(next, func(m messaging.MailItem) bool { return m.ID == id }); i >= 0 {
			change(&next[i])
			mails.Set(next)
		}
	}
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, empty, "Empty")
	input.Button("Load 100,000 mails", func() {
		next := make([]messaging.MailItem, 100000)
		for i := range next {
			next[i] = messaging.MailItem{ID: fmt.Sprint(i), From: "Sender", Subject: fmt.Sprintf("Mail %d", i), Unread: i%2 == 0}
		}
		mails.Set(next)
		log("loaded 100,000 mails")
	}, messagingSecondary())
	messaging.MailList(focused, func() []messaging.MailItem {
		if empty.Get() {
			return nil
		}
		return mails.Get()
	}, messaging.MailListOptions{Height: 240, Selection: selection,
		OnOpen: func(id string) {
			opened.Set(id)
			edit(id, func(m *messaging.MailItem) { m.Unread = false })
			log("open " + id)
		},
		OnStar: func(id string) {
			edit(id, func(m *messaging.MailItem) { m.Starred = !m.Starred })
			log("star " + id)
		}}).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("selected %d mails", selection.PeekLen())) })
	ui.Text(func() string { return "Opened: " + opened.Get() })
}

func mailReaderDemo(log func(string)) {
	markdown, attachments, disabled := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	mediaCheck(log, markdown, "Safe Markdown")
	mediaCheck(log, attachments, "Attachments")
	mediaCheck(log, disabled, "Disabled actions")
	ui.Column().Disabled(disabled).Children(func() {
		messaging.MailReader(func() messaging.Mail {
			m := messaging.Mail{From: "Sakiko Togawa", To: []string{"Uika Misumi"}, Cc: []string{"Umiri Yahata"}, Subject: "Second act", Date: time.Date(2026, 10, 5, 21, 7, 0, 0, time.Local), Body: "The score is attached.\n> Can you send it tonight?"}
			if markdown.Get() {
				m.Format = messaging.MailMarkdown
				m.Body = "**Rehearsal** at nine. [Venue](https://example.com)\n\n<script>alert(1)</script>"
			}
			if attachments.Get() {
				m.Attachments = []messaging.MailAttachment{{Name: "score.pdf", Size: 2048}}
			}
			return m
		}, messaging.MailReaderOptions{
			OnLink:     func(url string) { log("link " + url) },
			OnOpen:     func(i int) { log(fmt.Sprintf("open attachment %d", i)) },
			OnDownload: func(i int) { log(fmt.Sprintf("download attachment %d", i)) },
		})
	})
}

func mailComposerDemo(log func(string)) {
	draft := ui.NewSignalFunc(messaging.MailDraft{To: []string{"uika@example.com"}}, nil)
	disabled := ui.NewSignal(false)
	saved := ui.NewSignal("")
	mediaCheck(log, disabled, "Disabled")
	messaging.MailComposer(draft, messaging.MailComposerOptions{
		Contacts:    func() []messaging.Contact { return messagingContacts },
		OnSaveDraft: func(d messaging.MailDraft) { saved.Set(d.Subject); log("draft saved") },
		OnAttach: func() {
			d := draft.Peek()
			d.Attachments = append(slices.Clone(d.Attachments), messaging.MailAttachment{Name: fmt.Sprintf("score-%d.pdf", len(d.Attachments)+1), Size: 2048})
			draft.Set(d)
			log("attachment added")
		},
		OnSend: func() {
			log("mail sent")
			draft.Set(messaging.MailDraft{})
		},
		OnDiscard: func() {
			log("draft discarded")
			draft.Set(messaging.MailDraft{})
		},
	}).Disabled(disabled)
	ui.Text(func() string { return "Saved subject: " + saved.Get() })
}

var messagingContacts = []messaging.Contact{{Name: "Uika Misumi", Email: "uika@example.com"}, {Name: "Umiri Yahata", Email: "umiri@example.com"}, {Name: "Sakiko Togawa", Email: "sakiko@example.com"}}

func recipientInputDemo(log func(string)) {
	to := ui.NewSignalFunc([]string(nil), nil)
	disabled, contacts := ui.NewSignal(false), ui.NewSignal(true)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, contacts, "Contact suggestions")
	root, _ := messaging.RecipientInput(to, messaging.RecipientInputOptions{Label: "Recipients", Contacts: func() []messaging.Contact {
		if !contacts.Get() {
			return nil
		}
		return messagingContacts
	}})
	root.Disabled(disabled).OnChange(func() { log(fmt.Sprintf("recipients %d", len(to.Peek()))) })
	input.Button("Clear recipients", func() {
		to.Set(nil)
		log("recipients cleared")
	}, messagingSecondary()).Disabled(disabled)
	ui.Text("Type a name or email; Enter or comma commits valid addresses.")
}

func quotedTextDemo(log func(string)) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	text := ui.NewSignal("> Can you send the score?\n> Thanks.")
	mediaCheck(log, disabled, "Disabled")
	root, _ := input.TextArea(text, input.TextAreaOptions{Label: "Quoted source", MinHeight: 80})
	root.OnChange(func() { log("quote source edited") })
	ui.Column().Disabled(disabled).Children(func() {
		messaging.QuotedText(text, open).OnChange(func() { log(fmt.Sprintf("quote expanded %v", open.Peek())) })
	})
}

func snoozePickerDemo(log func(string)) {
	until := ui.NewSignal(time.Time{})
	disabled := ui.NewSignal(false)
	morning := ui.NewSignal(9.0)
	mediaCheck(log, disabled, "Disabled")
	root, _ := input.NumberInput(morning, input.NumberInputOptions{Min: 1, Max: 23, Step: 1, Label: "Morning hour"})
	root.OnChange(func() { log(fmt.Sprintf("morning %.0f", morning.Peek())) })
	messaging.SnoozePicker(until, messaging.SnoozePickerOptions{MorningHour: func() int { return int(morning.Get()) }}).
		Disabled(disabled).OnChange(func() { log("snooze " + until.Peek().Format(time.RFC3339)) })
	input.Button("Clear snooze", func() {
		until.Set(time.Time{})
		log("snooze cleared")
	}, messagingSecondary()).Disabled(disabled)
	ui.Text(func() string { return fmt.Sprint("Until: ", until.Get()) })
}
