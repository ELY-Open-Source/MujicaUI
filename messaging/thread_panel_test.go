package messaging

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThreadPanelReplyAndClose(t *testing.T) {
	at := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	root := ChatEntry{ID: "r", Author: "Sakiko", Time: at, Text: "Set list for Friday?"}
	replies := ui.NewSignalFunc([]ChatEntry{{ID: "1", Author: "Uika", Time: at.Add(time.Minute), Text: "Overture first."}}, nil)
	open := ui.NewSignal(true)
	var sent []string
	changes := 0
	tt := mediaOpen(t, 600, 600, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ThreadPanel(open, root, replies, func(text string) { sent = append(sent, text) }, ThreadPanelOptions{}).
				OnChange(func() { changes++ })
		})
	})
	if !tt.HasText("Set list for Friday?") || !tt.HasText("1 replies") || !tt.HasText("Overture first.") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Reply in thread"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Then the masquerade.")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(sent, []string{"Then the masquerade."}) || changes != 0 {
		t.Fatalf("sent %q changes %d", sent, changes)
	}
	tt.Type("Encore.")
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Curtain.")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(sent, []string{"Then the masquerade.", "Encore.", "Curtain."}) {
		t.Fatalf("the field lost the focus: %q", sent)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || changes != 1 || tt.HasText("Overture first.") {
		t.Fatal("Escape did not close")
	}
	open.Set(true)
	tt.Frame()
	if !tt.HasText("Overture first.") || changes != 1 {
		t.Fatalf("outside open not shown: %v", tt.Texts())
	}
	if err := tt.Click("Close thread"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || changes != 2 {
		t.Fatal("close button did not close")
	}
}

func TestThreadPanelSnapshot(t *testing.T) {
	at := time.Date(2026, 10, 5, 20, 0, 0, 0, time.UTC)
	open := ui.NewSignal(true)
	root := ChatEntry{ID: "r", Author: "Sakiko", Time: at, Text: "Set list for Friday?"}
	replies := []ChatEntry{{ID: "1", Author: "Uika", Time: at.Add(time.Minute), Text: "Overture first."},
		{ID: "2", Author: "Uika", Time: at.Add(2 * time.Minute), Text: "Then the masquerade."}}
	snapshot(t, "thread_panel", 400, 560, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { ThreadPanel(open, root, replies, func(string) {}, ThreadPanelOptions{}) })
	})
}

func TestThreadPanelFitsWindowAndDisabled(t *testing.T) {
	open, disabled := ui.NewSignal(true), ui.NewSignal(false)
	root := ChatEntry{ID: "root", Author: "Author", Text: "Question"}
	sent := 0
	tt := mediaOpen(t, 280, 400, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ThreadPanel(open, root, []ChatEntry(nil), func(string) { sent++ }, ThreadPanelOptions{}).Disabled(disabled.Get)
		})
	})
	r, ok := tt.Find("Thread")
	if !ok || r.X < 0 || r.X+r.W > 280 {
		t.Fatalf("thread bounds %+v", r)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Reply in thread")
	tt.Type("Blocked")
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || sent != 0 {
		t.Fatal("disabled thread stayed open or sent")
	}
}
