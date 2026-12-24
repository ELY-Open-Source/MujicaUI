package messaging

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func mailFixed(m Mail) func() Mail { return func() Mail { return m } }

func TestMailReaderPlainQuotesAndAttachments(t *testing.T) {
	m := Mail{From: "Sakiko Togawa", To: []string{"Uika"}, Subject: "Second act", Body: "See the score.\n> Can you send the score?\n> Thanks",
		Attachments: []MailAttachment{{Name: "score.pdf", Size: 2048}}}
	opened, downloaded := -1, -1
	tt := mediaOpen(t, 600, 600, func() {
		ui.Column().Style(s.Width(500)).Children(func() {
			MailReader(mailFixed(m), MailReaderOptions{OnOpen: func(i int) { opened = i }, OnDownload: func(i int) { downloaded = i }})
		})
	})
	if !tt.HasText("See the score.") || tt.HasText("Can you send the score?") || !tt.HasText("Show quoted text (2 lines)") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Show quoted text (2 lines)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Can you send the score?\nThanks") {
		t.Fatalf("quote not unfolded: %v", tt.Texts())
	}
	if err := tt.Click("Open score.pdf, 2.0 KB"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Download score.pdf"); err != nil {
		t.Fatal(err)
	}
	if opened != 0 || downloaded != 0 {
		t.Fatalf("opened %d downloaded %d", opened, downloaded)
	}
}

func TestMailReaderFollowsOutside(t *testing.T) {
	mail := ui.NewSignalFunc(Mail{From: "A", Subject: "First", Body: "one"}, func(_, _ Mail) bool { return false })
	tt := mediaOpen(t, 600, 400, func() { MailReader(mail.Get, MailReaderOptions{}) })
	mail.Set(Mail{From: "B", Subject: "Second", Body: "two"})
	tt.Frame()
	if !tt.HasText("Second") || !tt.HasText("two") || tt.HasText("First") {
		t.Fatalf("texts %v", tt.Texts())
	}
}

func TestMailReaderMarkdownIsSafe(t *testing.T) {
	m := Mail{From: "A", Subject: "B", Format: MailMarkdown, Body: "**Bold** and [the hall](https://example.com)\n\n<script>alert(1)</script>"}
	link := ""
	tt := mediaOpen(t, 600, 400, func() {
		ui.Column().Style(s.Width(500)).Children(func() {
			MailReader(mailFixed(m), MailReaderOptions{OnLink: func(url string) { link = url }})
		})
	})
	if err := tt.Click("the hall"); err != nil {
		t.Fatal(err)
	}
	if link != "https://example.com" || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("link %q opened %v", link, tt.OpenedURLs())
	}
	if !tt.HasText("<script>alert(1)</script>") {
		t.Fatal("HTML was not shown as text")
	}
	mediaPanics(t, "mujica: MailReader needs From and Subject", func() { MailReader(mailFixed(Mail{From: "A"}), MailReaderOptions{}) })
}

func TestMailReaderSnapshot(t *testing.T) {
	m := Mail{From: "Sakiko Togawa", To: []string{"Uika Misumi", "Mutsumi Wakaba"}, Cc: []string{"Umiri Yahata"}, Subject: "The second act",
		Date: time.Date(2026, 10, 5, 21, 7, 0, 0, time.UTC), Body: "The score is attached.\nRehearsal is at nine.\n> Can you send it tonight?",
		Attachments: []MailAttachment{{Name: "score.pdf", Size: 2 << 20}}}
	snapshot(t, "mail_reader", 560, 420, func() {
		ui.Column().Style(s.Padding(20), s.Width(520)).Children(func() { MailReader(mailFixed(m), MailReaderOptions{}) })
	})
}
