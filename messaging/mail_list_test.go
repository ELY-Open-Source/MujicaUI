package messaging

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMailListSelectStarOpen(t *testing.T) {
	sel, set := ui.NewSignal(""), ui.NewSet[string]()
	mails := mailTestItems(6)
	var opened, starred []string
	changes := 0
	tt := mediaOpen(t, 600, 500, func() {
		MailList(sel, mails, MailListOptions{Selection: set, OnOpen: func(id string) { opened = append(opened, id) },
			OnStar: func(id string) { starred = append(starred, id) }}).OnChange(func() { changes++ })
	})
	if err := tt.Click("Subject 0"); err != nil {
		t.Fatal(err)
	}
	r2, _ := tt.Find("Subject 2")
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(ui.Point{X: r2.X + 4, Y: r2.Y + 4})
	tt.HoldModifiers(0)
	if set.Len() != 2 || !set.Has("m0") || !set.Has("m2") || changes == 0 {
		t.Fatalf("selection %d, changes %d", set.Len(), changes)
	}
	if err := tt.Click("Star Subject 3"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyS)
	tt.Key(0, ui.KeyEnter)
	if len(starred) != 2 || starred[0] != "m3" || len(opened) != 1 {
		t.Fatalf("starred %v opened %v", starred, opened)
	}
	if _, ok := tt.Find("Unread, Sender 0, Subject 0"); !ok {
		t.Fatal("unread not named")
	}
}

func TestMailListFollowsOutside(t *testing.T) {
	sel := ui.NewSignal("")
	mails := ui.NewSignalFunc(mailTestItems(2), func(_, _ []MailItem) bool { return false })
	var starred []string
	tt := mediaOpen(t, 600, 500, func() {
		MailList(sel, mails, MailListOptions{OnStar: func(id string) { starred = append(starred, id) }})
	})
	mails.Set(mailTestItems(3))
	sel.Set("m2")
	tt.Frame()
	if !tt.HasText("Subject 2") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Subject 2"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyS)
	if len(starred) != 1 || starred[0] != "m2" {
		t.Fatalf("starred %v", starred)
	}
}

func TestMailListBuildsOnlyVisible(t *testing.T) {
	mails := mailTestItems(100000)
	tt := mediaOpen(t, 600, 500, func() { MailList(ui.NewSignal(""), mails, MailListOptions{}) })
	tt.Frame()
	built := 0
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, "Subject ") {
			built++
		}
	}
	if built == 0 || built > 40 {
		t.Fatalf("built %d rows of 100000", built)
	}
	r, _ := tt.Find("Subject 3")
	tt.Scroll(ui.Point{X: r.X, Y: r.Y}, 0, 20000)
	tt.Advance(time.Second)
	if tt.HasText("Subject 0") || !strings.Contains(strings.Join(tt.Texts(), " "), "Subject ") {
		t.Fatalf("no far rows after a scroll: %v", tt.Texts())
	}
}

func TestMailListDisabled(t *testing.T) {
	sel, set := ui.NewSignal(""), ui.NewSet[string]()
	starred := 0
	tt := mediaOpen(t, 600, 400, func() {
		MailList(sel, mailTestItems(3), MailListOptions{Selection: set, OnStar: func(string) { starred++ }}).Disabled(true)
	})
	_ = tt.Click("Star Subject 0")
	_ = tt.Click("Subject 1")
	if starred != 0 || set.Len() != 0 || sel.Peek() != "" {
		t.Fatal("disabled list reacted")
	}
}

func TestMailListSnapshot(t *testing.T) {
	mails := []MailItem{
		{ID: "1", From: "Sakiko Togawa", Subject: "Second act", Snippet: "The score is attached.", Unread: true, Attachments: 2},
		{ID: "2", From: "Uika Misumi", Subject: "Costumes", Snippet: "Fittings on Thursday.", Starred: true},
		{ID: "3", From: "Umiri Yahata", Subject: "Venue", Snippet: "The hall is booked."},
	}
	sel := ui.NewSignal("")
	snapshot(t, "mail_list", 480, 260, func() {
		ui.Column().Style(s.Padding(20), s.Width(440)).Children(func() { MailList(sel, mails, MailListOptions{Height: 220}) })
	})
}
