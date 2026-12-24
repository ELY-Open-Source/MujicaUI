package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

// chatContainerApp is a chat with a sidebar and an input.
type chatContainerApp struct {
	msgs  *ui.Signal[[]string]
	state MessageListState
	draft *ui.Signal[string]
}

func newChatContainerApp(msgs ...string) *chatContainerApp {
	return &chatContainerApp{msgs: ui.NewSignalFunc(msgs, func(a, b []string) bool { return false }), draft: ui.NewSignal("")}
}

func (a *chatContainerApp) view() {
	ChatContainer(&a.state, a.msgs, func(m string) string { return m }, ChatContainerOptions[string]{
		Sidebar: func() { ui.Text("Sessions").Style(s.Padding(12)) },
		Input:   func() { input.TextInput(a.draft, input.TextInputOptions{Label: "Prompt"}) },
	}, func(m string) {
		MessageBubble(MessageAssistant, MessageBubbleOptions{}, func() { ui.Text(m) })
	})
}

func TestChatContainerSlotsAndFollow(t *testing.T) {
	var msgs []string
	for i := range 40 {
		msgs = append(msgs, "reply "+string(rune('A'+i%26))+string(rune('a'+i/26)))
	}
	a := newChatContainerApp(msgs...)
	tt := open(t, 600, 400, a.view)
	tt.Frame()
	if !tt.HasText("Sessions") || !tt.HasText("reply Nb") {
		t.Fatalf("slots or newest message missing: %q", tt.Texts())
	}
	_ = tt.Click("Prompt")
	tt.Type("hi")
	if a.draft.Peek() != "hi" {
		t.Fatalf("input slot draft %q", a.draft.Peek())
	}
	a.msgs.Set(append(a.msgs.Peek(), "fresh"))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("fresh") {
		t.Fatal("new message not followed")
	}
	tt.Scroll(ui.Point{X: 400, Y: 150}, 0, -3000)
	tt.Frame()
	a.msgs.Set(append(a.msgs.Peek(), "later"))
	tt.Frame()
	if tt.HasText("later") {
		t.Fatal("followed after the user scrolled up")
	}
}

func TestChatContainerSnapshot(t *testing.T) {
	a := newChatContainerApp("Bonjour, Madame.", "How may I serve the court today?")
	snapshot(t, "chat_container", 560, 300, func() {
		a.state = MessageListState{}
		a.view()
	})
}
