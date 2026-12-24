package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// itemEvents counts what a ConversationItem asked for.
type itemEvents struct{ opened, deleted, exported, pinned, renamed, changes int }

func conversationItemTester(conv *ui.Signal[ChatConversation], off bool, got *itemEvents) *ui.Tester {
	return chatTester(420, 360, func() {
		ConversationItem(conv, ConversationItemOptions{Today: core.DateOf(chatNow),
			OnOpen: func() { got.opened++ }, OnDelete: func() { got.deleted++ }, OnExport: func() { got.exported++ },
			OnPin: func() { got.pinned++ }, OnRename: func(string) { got.renamed++ },
		}).Disabled(func() bool { return off }).OnChange(func() { got.changes++ })
	})
}

func TestConversationItemShowsTitleAndTime(t *testing.T) {
	convs := chatConversations()
	var got itemEvents
	tt := conversationItemTester(ui.NewSignal(convs[0]), false, &got)
	if !tt.HasText("Court etiquette notes") || !tt.HasText("13:30") {
		t.Fatalf("texts %q", tt.Texts())
	}
	conv := ui.NewSignal(convs[1])
	tt = conversationItemTester(conv, false, &got)
	if !tt.HasText("Yesterday") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("Ballroom seating plan"); err != nil {
		t.Fatal(err)
	}
	if got.opened != 1 {
		t.Fatal("click did not open")
	}
	conv.Set(convs[2])
	tt.Frame()
	if !tt.HasText(convs[2].Title) || got.changes != 0 {
		t.Fatalf("set from outside: %q changes %d", tt.Texts(), got.changes)
	}
}

func TestConversationItemMenuActions(t *testing.T) {
	cases := 0
	for _, tc := range []struct {
		item string
		want itemEvents
	}{
		{"Pin", itemEvents{pinned: 1}},
		{"Export", itemEvents{exported: 1}},
		{"Delete", itemEvents{deleted: 1}},
	} {
		var got itemEvents
		tt := conversationItemTester(ui.NewSignal(chatConversations()[0]), false, &got)
		if err := tt.Click("Conversation actions"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click(tc.item); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("%s: %+v", tc.item, got)
		}
		cases++
	}
	if cases == 0 {
		t.Fatal("no cases")
	}
}

func TestConversationItemInlineRename(t *testing.T) {
	conv := ui.NewSignal(chatConversations()[0])
	title := func() string { return conv.Peek().Title }
	var got itemEvents
	tt := conversationItemTester(conv, false, &got)
	_ = tt.Click("Conversation actions")
	_ = tt.Click("Rename")
	tt.Frame()
	if !tt.Focused("Rename") {
		t.Fatal("rename field not focused")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Type(" II")
	tt.Key(0, ui.KeyEnter)
	if title() != "Court etiquette notes II" || got.renamed != 1 || got.changes != 1 {
		t.Fatalf("title %q events %+v", title(), got)
	}
	// F2 starts a rename; Escape keeps the title; a blank title is refused.
	_ = tt.Click("Court etiquette notes II")
	tt.Key(0, ui.KeyF2)
	tt.Type("xyz")
	tt.Key(0, ui.KeyEscape)
	if title() != "Court etiquette notes II" {
		t.Fatalf("Escape changed the title to %q", title())
	}
	_ = tt.Click("Court etiquette notes II")
	tt.Key(0, ui.KeyF2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if title() != "Court etiquette notes II" {
		t.Fatalf("blank rename gave %q", title())
	}
}

func TestConversationItemDisabled(t *testing.T) {
	var got itemEvents
	tt := conversationItemTester(ui.NewSignal(chatConversations()[0]), true, &got)
	_ = tt.Click("Court etiquette notes")
	_ = tt.Click("Conversation actions")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF2)
	tt.Key(0, ui.KeyDelete)
	if got != (itemEvents{}) || tt.HasText("Rename") {
		t.Fatalf("disabled item acted: %+v", got)
	}
}

func TestConversationItemSnapshot(t *testing.T) {
	snapshot(t, "conversation_item", 420, 140, func() {
		convs := chatConversations()
		ui.Column().Style(s.Padding(16), s.Gap(4)).Children(func() {
			ConversationItem(ui.NewSignal(convs[0]), ConversationItemOptions{Today: core.DateOf(chatNow), Selected: func() bool { return true }})
			ConversationItem(ui.NewSignal(convs[4]), ConversationItemOptions{Today: core.DateOf(chatNow)})
			ConversationItem(ui.NewSignal(convs[3]), ConversationItemOptions{Today: core.DateOf(chatNow)}).Disabled(func() bool { return true })
		})
	})
}
