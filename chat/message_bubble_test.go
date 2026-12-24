package chat

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/display"
)

func TestMessageBubbleRolesAlignAndLimit(t *testing.T) {
	var user, bot, sys ui.Element
	tt := open(t, 600, 400, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			MessageBubble(MessageUser, MessageBubbleOptions{Name: "Ada", MaxWidth: 200}, func() {
				user = ui.Text("A long user message that must wrap inside the bubble's width limit.")
			})
			MessageBubble(MessageAssistant, MessageBubbleOptions{Avatar: func() { display.Avatar("Bot", display.AvatarOptions{}) }}, func() {
				bot = ui.Text("Hello")
			})
			MessageBubble(MessageSystem, MessageBubbleOptions{}, func() { sys = ui.Text("Joined") })
			MessageBubble(MessageError, MessageBubbleOptions{}, func() { ui.Text("Timeout") })
		})
	})
	tt.Frame()
	if u := user.Bounds(); u.W > 200 || u.X < 300 {
		t.Errorf("user bubble %+v not right-aligned within 200", u)
	}
	if b, s := bot.Bounds(), sys.Bounds(); b.X > 100 || s.X < 200 || s.X > 300 {
		t.Errorf("assistant at %v, system at %v", b.X, s.X)
	}
	for _, s := range []string{"Ada", "Bot", "Error"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q", s)
		}
	}
}

func TestMessageBubbleBadOptions(t *testing.T) {
	mustPanic(t, "mujica: MessageBubble MaxWidth must not be negative", func() {
		render(func() { MessageBubble(MessageUser, MessageBubbleOptions{MaxWidth: -1}, func() {}) })
	})
}

func TestMessageBubbleSnapshot(t *testing.T) {
	snapshot(t, "message_bubble", 520, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			MessageBubble(MessageUser, MessageBubbleOptions{Name: "Marie"}, func() { ui.Text("Is the ball tonight?") })
			MessageBubble(MessageAssistant, MessageBubbleOptions{Name: "Herald", Avatar: func() { display.Avatar("Herald", display.AvatarOptions{}) }},
				func() { ui.Text("Yes, at nine, in the Hall of Mirrors.") })
			MessageBubble(MessageSystem, MessageBubbleOptions{}, func() { ui.Text("Herald joined the chat") })
			MessageBubble(MessageError, MessageBubbleOptions{}, func() { ui.Text("The messenger did not return.") })
		})
	})
}
