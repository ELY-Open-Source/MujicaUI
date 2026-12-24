package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const chatmsgCategory = "Chat Messages"

var chatmsgPages = append(append(chatmsgListPages, chatmsgBlockPages...), chatmsgActionPages...)

// chatmsgReplies are the lines the demo assistant sends.
var chatmsgReplies = []string{
	"The ball begins at nine, in the Hall of Mirrors.",
	"Guests arrive by the **east door**; carriages wait in the *lower court*.",
	"Seating follows rank: dukes nearest the throne, then the envoys.",
	"Shall I send the invitations tonight?",
}

type chatmsgLine struct {
	ID, Text string
	N        int
}

// chatmsgDemo is a chat whose messages the demo adds.
type chatmsgDemo struct {
	lines          *ui.Signal[[]chatmsgLine]
	list           chat.MessageListState
	sidebar, dated *ui.Signal[bool]
}

func newChatmsgDemo(n int) *chatmsgDemo {
	return &chatmsgDemo{lines: ui.NewSignalFunc(chatmsgMore(nil, n), nil), sidebar: ui.NewSignal(true), dated: ui.NewSignal(true)}
}

func chatmsgMore(lines []chatmsgLine, n int) []chatmsgLine {
	for range n {
		i := len(lines)
		lines = append(lines, chatmsgLine{ID: fmt.Sprintf("msg-%d", i), Text: chatmsgReplies[i%len(chatmsgReplies)], N: i})
	}
	return lines
}

func (d *chatmsgDemo) add(n int) { d.lines.Set(chatmsgMore(d.lines.Peek(), n)) }

func chatmsgID(l chatmsgLine) string   { return l.ID }
func chatmsgText(l chatmsgLine) string { return l.Text }

// day puts three messages on each day, ending today.
func (d *chatmsgDemo) day(now time.Time) func(chatmsgLine) time.Time {
	return func(l chatmsgLine) time.Time {
		last := (len(d.lines.Peek()) - 1) / 3
		return now.AddDate(0, 0, l.N/3-last)
	}
}

// row shows a message as a bubble, users and the assistant taking turns.
func (d *chatmsgDemo) row(l chatmsgLine) {
	role := chat.MessageAssistant
	if l.N%2 == 0 {
		role = chat.MessageUser
	}
	chat.MessageBubble(role, chat.MessageBubbleOptions{}, func() { chat.MarkdownView(l.Text, chat.MarkdownViewOptions{}) })
}

// chatmsgControls adds messages to a demo chat and logs it.
func chatmsgControls(log func(string), d *chatmsgDemo) {
	secondary := input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}
	ui.Row().Style(s.Gap(8)).Children(func() {
		input.Button("Add message", func() {
			d.add(1)
			lines := d.lines.Peek()
			log(fmt.Sprintf("message %s added", lines[len(lines)-1].ID))
		}, secondary)
		input.Button("Add 10", func() {
			d.add(10)
			log(fmt.Sprintf("10 messages added, %d in all", len(d.lines.Peek())))
		}, secondary)
		input.Button("Jump to latest", func() {
			d.list.ScrollToEnd()
			log("scrolled to end")
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
	})
}

var chatmsgListPages = []page{
	{ID: "201", Name: "ChatContainer", ZhName: "对话容器", Category: chatmsgCategory,
		Keys: "Tab 在侧栏、消息与输入区之间移动；消息区滚轮与 PageUp/PageDown 滚动；上翻后出现回到最新按钮。",
		Code: `chat.ChatContainer(&thread, msgs, func(m string) string { return m }, chat.ChatContainerOptions[string]{
	Input: func() { ui.Text("Composer goes here") },
}, func(m string) { ui.Text(m) })`,
		Demo: func(log func(string)) {
			d := newChatmsgDemo(6)
			draft := ui.NewSignal("")
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Sidebar": d.sidebar}, "Sidebar")
				chatmsgControls(log, d)
			})
			inputSection("Live", func() {
				ui.Box().Style(s.Height(420), s.BorderWidth(1), s.BorderColor(core.Tokens().Border), s.Overflow(s.Clip)).Children(func() {
					unread := func() int { return d.list.Unread() }
					ui.Untrack(unread)
					ui.DynamicOn(d.sidebar.Get, func(sidebar bool) {
						opts := chat.ChatContainerOptions[chatmsgLine]{
							Input: func() {
								input.TextInput(draft, input.TextInputOptions{Label: "Message", Placeholder: "Write to the herald", OnSubmit: func() {
									if strings.TrimSpace(draft.Peek()) == "" {
										return
									}
									d.add(1)
									lines := d.lines.Peek()
									lines[len(lines)-1].Text = draft.Peek()
									d.lines.Set(lines)
									log("sent a message")
									draft.Set("")
								}})
							},
						}
						if sidebar {
							opts.Sidebar = func() {
								ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
									for _, t := range []string{"The ball", "Seating", "Envoys"} {
										ui.Text(t)
									}
								})
							}
						}
						chat.ChatContainer(&d.list, d.lines, chatmsgID, opts, d.row)
					})
					ui.Show(func() bool { return unread() > 0 }, func() {
						ui.Text(func() string { return fmt.Sprintf("%d unread", unread()) }).Style(s.Position(s.Absolute), s.Top(8), s.Right(12))
					})
				})
			})
		}},
	{ID: "202", Name: "MessageList", ZhName: "消息列表", Category: chatmsgCategory,
		Keys: "滚轮与方向键滚动；上翻后停止跟随；Tab 到回到最新按钮，Enter 回到底部。",
		Code: `chat.MessageList(&list, ids, func(id string) string { return id }, chat.MessageListOptions[string]{},
	func(id string) { ui.Text("Message " + id) })
ui.Text(func() string { return fmt.Sprint("unread ", list.Unread()) })`,
		Demo: func(log func(string)) {
			d := newChatmsgDemo(30)
			now := ui.Current().Now()
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Date separators": d.dated}, "Date separators")
				chatmsgControls(log, d)
				ui.Row().Children(func() {
					input.Button("Load 100,000", func() {
						d.add(max(0, 100000-len(d.lines.Peek())))
						log("100,000 messages loaded")
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
			})
			inputSection("Live", func() {
				ui.Column().Style(s.Height(360), s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Children(func() {
					ui.Untrack(d.list.Unread)
					ui.DynamicOn(d.dated.Get, func(dated bool) {
						opts := chat.MessageListOptions[chatmsgLine]{Label: chatmsgText}
						if dated {
							opts.Date = d.day(now)
						}
						chat.MessageList(&d.list, d.lines, chatmsgID, opts, d.row)
					})
					ui.Text(func() string {
						return fmt.Sprintf("%d messages, %d unread, at end %v", len(d.lines.Get()), d.list.Unread(), d.list.AtEnd())
					}).Style(s.Padding(8))
				})
			})
		}},
	{ID: "203", Name: "MessageBubble", ZhName: "消息气泡", Category: chatmsgCategory,
		Keys: "气泡不获取焦点；内容中的链接与按钮按 Tab 顺序访问。",
		Code: `chat.MessageBubble(chat.MessageAssistant, chat.MessageBubbleOptions{Name: "Herald"}, func() {
	ui.Text("The ball begins at nine.")
})`,
		Demo: func(log func(string)) {
			role := ui.NewSignal(chat.MessageAssistant)
			avatar, named := ui.NewSignal(true), ui.NewSignal(true)
			width := ui.NewSignal(360.0)
			roles := chatmsgRoles()
			inputSection("Parameters", func() {
				input.RadioGroup(role, roles, input.RadioGroupOptions{Horizontal: true, Label: "Role"}).
					OnChange(func() { log(fmt.Sprintf("role %d", role.Peek())) })
				inputFlags(log, map[string]*ui.Signal[bool]{"Avatar": avatar, "Name": named}, "Avatar", "Name")
				root, _ := input.NumberInput(width, input.NumberInputOptions{Min: 160, Max: 640, Step: 40, Label: "MaxWidth"})
				root.OnChange(func() { log(fmt.Sprintf("MaxWidth %v", width.Peek())) })
			})
			inputSection("Live", func() {
				type look struct {
					role          chat.MessageRole
					avatar, named bool
					width         float64
				}
				ui.DynamicOn(func() look { return look{role.Get(), avatar.Get(), named.Get(), width.Get()} }, func(l look) {
					opts := chat.MessageBubbleOptions{MaxWidth: float32(l.width)}
					if l.named {
						opts.Name = "Herald"
					}
					if l.avatar {
						opts.Avatar = func() { display.Avatar("Herald", display.AvatarOptions{}) }
					}
					chat.MessageBubble(l.role, opts, func() { ui.Text(chatmsgReplies[0] + " " + chatmsgReplies[2]) })
				})
			})
			inputSection("States", func() {
				for _, r := range roles {
					chat.MessageBubble(r.Value, chat.MessageBubbleOptions{Name: r.Label}, func() { ui.Text(r.Label + " message") })
				}
			})
		}},
	{ID: "204", Name: "MessageHeader", ZhName: "消息头", Category: chatmsgCategory, Keys: "不获取焦点。",
		Code: `chat.MessageHeader(chat.MessageHeaderOptions{Model: "herald-2", Time: time.Now(),
	Status: func() chat.MessageStatus { return chat.MessageSent }})`,
		Demo: func(log func(string)) {
			status := ui.NewSignal(chat.MessageSent)
			now := ui.Current().Now()
			items := []input.RadioItem[chat.MessageStatus]{{Value: chat.MessageNoStatus, Label: "None"}, {Value: chat.MessageSending, Label: "Sending"},
				{Value: chat.MessageStreaming, Label: "Streaming"}, {Value: chat.MessageSent, Label: "Sent"}, {Value: chat.MessageFailed, Label: "Failed"}}
			inputSection("Parameters", func() {
				input.RadioGroup(status, items, input.RadioGroupOptions{Horizontal: true, Label: "Status"}).
					OnChange(func() { log(fmt.Sprintf("status %d", status.Peek())) })
			})
			inputSection("Live", func() {
				chat.MessageHeader(chat.MessageHeaderOptions{Model: "herald-2", Time: now, Status: status.Get})
			})
			inputSection("States", func() {
				for _, it := range items[1:] {
					chat.MessageHeader(chat.MessageHeaderOptions{Model: "herald-2", Time: now, Status: func() chat.MessageStatus { return it.Value }})
				}
			})
		}},
	{ID: "205", Name: "StreamingText", ZhName: "流式文本", Category: chatmsgCategory, Keys: "不获取焦点；减少动画时直接显示全部文本。",
		Code: `chat.StreamingText(reply, chat.StreamingTextOptions{Streaming: func() bool { return true }, Smooth: true})`,
		Demo: func(log func(string)) {
			text := ui.NewSignal("")
			smooth, streaming, auto := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
			rate := ui.NewSignal(80.0)
			const full = "By order of the Queen, the ball begins at nine. Guests arrive by the east door, and carriages wait in the lower court until midnight."
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Smooth": smooth, "Streaming cursor": streaming, "Stream": auto}, "Smooth", "Streaming cursor", "Stream")
				root, _ := input.NumberInput(rate, input.NumberInputOptions{Min: 10, Max: 400, Step: 10, Label: "Rate"})
				root.OnChange(func() { log(fmt.Sprintf("Rate %v", rate.Peek())) })
				ui.Row().Children(func() {
					input.Button("Restart", func() {
						text.Set("")
						log("stream restarted")
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
			})
			// The demo's own source appends a word every 150 ms while streaming.
			chatTick(func() bool { return auto.Get() && len(text.Get()) < len(full) }, 150*time.Millisecond, func() {
				rest := full[len(text.Peek()):]
				n := strings.IndexByte(rest[1:], ' ') + 2
				if n <= 1 {
					n = len(rest)
				}
				text.Set(text.Peek() + rest[:n])
				if len(text.Peek()) == len(full) {
					log("stream finished")
				}
			})
			inputSection("Live", func() {
				type look struct {
					smooth bool
					rate   float64
				}
				ui.DynamicOn(func() look { return look{smooth.Get(), rate.Get()} }, func(l look) {
					chat.StreamingText(text, chat.StreamingTextOptions{Streaming: func() bool { return streaming.Get() && len(text.Get()) < len(full) },
						Smooth: l.smooth, Rate: l.rate})
				})
			})
		}},
}

func chatmsgRoles() []input.RadioItem[chat.MessageRole] {
	return []input.RadioItem[chat.MessageRole]{{Value: chat.MessageUser, Label: "User"}, {Value: chat.MessageAssistant, Label: "Assistant"},
		{Value: chat.MessageSystem, Label: "System"}, {Value: chat.MessageError, Label: "Error"}}
}
