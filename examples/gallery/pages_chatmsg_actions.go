package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var chatmsgActionPages = []page{
	{ID: "211", Name: "AudioMessage", ZhName: "语音消息", Category: chatmsgCategory, Keys: "Tab 到播放按钮与波形；波形上 Left/Right 跳转，Home、End 到首尾。",
		Code: `pos := ui.NewSignal(time.Duration(0))
chat.AudioMessage(pos, chat.AudioMessageOptions{Duration: time.Minute}).OnChange(func() {
	fmt.Println("seek to", pos.Peek())
})`,
		Demo: func(log func(string)) {
			pos := ui.NewSignal(12 * time.Second)
			playing := ui.NewSignal(false)
			const length = 47 * time.Second
			c := ui.Current()
			var at time.Time
			// The demo plays: it moves the position while playing.
			chatTick(playing.Get, 100*time.Millisecond, func() {
				next := pos.Peek() + c.Now().Sub(at)
				at = c.Now()
				if next >= length {
					pos.Set(length)
					playing.Set(false)
					log("playback ended")
					return
				}
				pos.Set(next)
			})
			inputSection("Live", func() {
				chat.AudioMessage(pos, chat.AudioMessageOptions{Duration: length, Playing: playing.Get, Waveform: chatmsgWave, OnToggle: func() {
					at = c.Now()
					if !playing.Peek() && pos.Peek() >= length {
						pos.Set(0)
					}
					playing.Set(!playing.Peek())
					log(fmt.Sprintf("playing %v", playing.Peek()))
				}}).OnChange(func() { log(fmt.Sprintf("seek to %v", pos.Peek().Round(time.Second))) })
			})
			inputSection("States", func() {
				ui.Column().Disabled(true).Children(func() {
					chat.AudioMessage(ui.NewSignal(time.Duration(0)), chat.AudioMessageOptions{Duration: length, Waveform: chatmsgWave})
				})
			})
		}},
	{ID: "212", Name: "LinkPreviewCard", ZhName: "链接预览卡片", Category: chatmsgCategory, Keys: "Tab 聚焦卡片，Enter 或 Space 打开。",
		Code: `p := chat.LinkPreview{URL: "https://example.com", Title: "The Palace", Site: "example.com"}
chat.LinkPreviewCard(p, func() { fmt.Println("open", p.URL) })`,
		Demo: func(log func(string)) {
			thumb := ui.NewSignal(true)
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Thumbnail": thumb}, "Thumbnail")
			})
			inputSection("Live", func() {
				ui.DynamicOn(thumb.Get, func(on bool) {
					p := chat.LinkPreview{URL: "https://example.com/versailles", Title: "The Palace of Versailles", Site: "example.com",
						Description: "A royal château in the Île-de-France region, seat of the French court from 1682 until the Revolution."}
					if on {
						p.Thumbnail = chatmsgPicture("#AD9164")
					}
					chat.LinkPreviewCard(p, func() { log("open " + p.URL) })
				})
				chat.LinkPreviewCard(chat.LinkPreview{URL: "https://example.com/hall", Title: "Hall of Mirrors"}, func() { log("open https://example.com/hall") })
			})
		}},
	{ID: "213", Name: "QuoteReply", ZhName: "引用回复", Category: chatmsgCategory, Keys: "Tab 聚焦，Enter 或 Space 跳转。",
		Code: `chat.QuoteReply("Marie", "Let them eat cake.", func() { fmt.Println("jump to the quoted message") })`,
		Demo: func(log func(string)) {
			inputSection("Live", func() {
				for _, q := range [][2]string{{"Marie", "Let them eat cake."}, {"Herald", chatmsgMarkdown}} {
					chat.QuoteReply(q[0], q[1], func() { log("jump to " + q[0] + ": " + chatmsgSnippet(q[1], 24)) })
				}
			})
		}},
	{ID: "214", Name: "MessageActions", ZhName: "消息操作", Category: chatmsgCategory, Keys: "Tab 进入工具栏，Left/Right 移动，Enter 或 Space 触发。",
		Code: `rating := ui.NewSignal(chat.FeedbackNone)
chat.MessageActions(chat.MessageAssistant, func(a chat.MessageAction) {
	fmt.Println("action", a)
}, chat.MessageActionsOptions{Feedback: rating})`,
		Demo: func(log func(string)) {
			role := ui.NewSignal(chat.MessageAssistant)
			rating := ui.NewSignal(chat.FeedbackNone)
			rated := ui.NewSignal(true)
			names := map[chat.MessageAction]string{chat.ActionCopy: "copy", chat.ActionRegenerate: "regenerate", chat.ActionEdit: "edit",
				chat.ActionLike: "like", chat.ActionDislike: "dislike", chat.ActionSpeak: "speak", chat.ActionShare: "share"}
			inputSection("Parameters", func() {
				input.RadioGroup(role, chatmsgRoles(), input.RadioGroupOptions{Horizontal: true, Label: "Role"}).
					OnChange(func() { log(fmt.Sprintf("role %d", role.Peek())) })
				inputFlags(log, map[string]*ui.Signal[bool]{"Rating": rated}, "Rating")
			})
			inputSection("Live", func() {
				type look struct {
					role  chat.MessageRole
					rated bool
				}
				ui.DynamicOn(func() look { return look{role.Get(), rated.Get()} }, func(l look) {
					opts := chat.MessageActionsOptions{}
					if l.rated {
						opts.Feedback = rating
					}
					chat.MessageActions(l.role, func(a chat.MessageAction) {
						log(fmt.Sprintf("action %s, rating %d", names[a], rating.Peek()))
					}, opts)
				})
			})
		}},
	{ID: "215", Name: "MessageEditor", ZhName: "消息编辑器", Category: chatmsgCategory, Keys: "Cmd/Ctrl+Enter 保存，Escape 取消。",
		Code: `draft := ui.NewSignal("Hello")
chat.MessageEditor(draft, chat.MessageEditorOptions{Original: "Hello", OnSave: func() {
	fmt.Println("new branch from", draft.Peek())
}})`,
		Demo: func(log func(string)) {
			draft := ui.NewSignal("")
			editing := ui.NewSignal(false)
			branches := ui.NewSignalFunc([]string{"Seat the ambassador."}, nil)
			index := ui.NewSignal(0)
			inputSection("Live", func() {
				ui.Show(editing, func() {
					chat.MessageEditor(draft, chat.MessageEditorOptions{Original: branches.Peek()[index.Peek()], OnSave: func() {
						branches.Set(append(branches.Peek(), draft.Peek()))
						index.Set(len(branches.Peek()) - 1)
						editing.Set(false)
						log(fmt.Sprintf("saved as branch %d", len(branches.Peek())))
					}, OnCancel: func() {
						editing.Set(false)
						log("edit canceled")
					}})
				}, func() {
					chat.MessageBubble(chat.MessageUser, chat.MessageBubbleOptions{}, func() {
						ui.Text(func() string { return branches.Get()[index.Get()] })
					})
					ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
						chat.BranchNavigator(index, func() int { return len(branches.Get()) }).
							OnChange(func() { log(fmt.Sprintf("branch %d", index.Peek()+1)) })
						input.Button("Edit", func() {
							draft.Set(branches.Peek()[index.Peek()])
							editing.Set(true)
							log("editing")
						}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
					})
				})
			})
		}},
	{ID: "216", Name: "BranchNavigator", ZhName: "分支切换", Category: chatmsgCategory, Keys: "Tab 聚焦，Left/Right 切换，Home、End 到首末。",
		Code: `branch := ui.NewSignal(0)
chat.BranchNavigator(branch, func() int { return 3 }).OnChange(func() {
	fmt.Println("show branch", branch.Peek())
})`,
		Demo: func(log func(string)) {
			index := ui.NewSignal(1)
			count := ui.NewSignal(3.0)
			disabled := ui.NewSignal(false)
			inputSection("Parameters", func() {
				root, _ := input.NumberInput(count, input.NumberInputOptions{Min: 1, Max: 9, StepperOnly: true, Label: "Branches"})
				root.OnChange(func() {
					index.Set(min(index.Peek(), int(count.Peek())-1))
					log(fmt.Sprintf("%v branches", count.Peek()))
				})
				inputFlags(log, map[string]*ui.Signal[bool]{"Disabled": disabled}, "Disabled")
			})
			inputSection("Live", func() {
				ui.Row().Disabled(disabled).Children(func() {
					chat.BranchNavigator(index, func() int { return int(count.Get()) }).
						OnChange(func() { log(fmt.Sprintf("branch %d of %v", index.Peek()+1, count.Peek())) })
				})
			})
		}},
	{ID: "217", Name: "ErrorMessage", ZhName: "错误消息", Category: chatmsgCategory, Keys: "Tab 到错误文本（可选择复制）与重试按钮。",
		Code: `until := time.Now().Add(30 * time.Second)
chat.ErrorMessage("429 Too Many Requests", func() {
	fmt.Println("send again")
}, chat.ErrorMessageOptions{RetryAt: func() time.Time { return until }})`,
		Demo: func(log func(string)) {
			until := ui.NewSignal(time.Time{})
			c := ui.Current()
			inputSection("Parameters", func() {
				ui.Row().Children(func() {
					input.Button("Rate limit for 10 s", func() {
						until.Set(c.Now().Add(10 * time.Second))
						log("rate limited for 10 s")
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
			})
			inputSection("Live", func() {
				chat.ErrorMessage(`429 Too Many Requests: {"type":"rate_limit_error","message":"Number of requests exceeded"}`,
					func() { log("retry") }, chat.ErrorMessageOptions{RetryAt: until.Get})
				chat.ErrorMessage("dial tcp 10.0.0.7:443: connection refused", func() { log("retry connection") },
					chat.ErrorMessageOptions{Title: "Could not reach the server"})
			})
		}},
	{ID: "218", Name: "ThinkingBlock", ZhName: "思考过程", Category: chatmsgCategory, Keys: "Tab 聚焦标题，Enter 或 Space 展开与折叠。",
		Code: `open := ui.NewSignal(false)
chat.ThinkingBlock(open, chat.ThinkingBlockOptions{Elapsed: func() time.Duration { return 12 * time.Second }}, func() {
	ui.Text("Weigh the guest list.")
})`,
		Demo: func(log func(string)) {
			open, thinking := ui.NewSignal(false), ui.NewSignal(false)
			started := ui.NewSignal(time.Time{})
			elapsed := ui.NewSignal(14 * time.Second)
			c := ui.Current()
			inputSection("Parameters", func() {
				ui.Row().Children(func() {
					label := func() string {
						if thinking.Get() {
							return "Finish thinking"
						}
						return "Start thinking"
					}
					input.Button(label, func() {
						if thinking.Peek() {
							elapsed.Set(c.Now().Sub(started.Peek()))
						} else {
							started.Set(c.Now())
						}
						thinking.Set(!thinking.Peek())
						log(fmt.Sprintf("thinking %v", thinking.Peek()))
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				})
			})
			inputSection("Live", func() {
				chat.ThinkingBlock(open, chat.ThinkingBlockOptions{Thinking: thinking.Get, Started: started.Get, Elapsed: elapsed.Get}, func() {
					ui.Text("Forty guests, thirty-six seats. The envoys outrank the counts; four counts dine in the antechamber.")
				}).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
			})
		}},
	{ID: "219", Name: "ScrollToBottomButton", ZhName: "回到底部按钮", Category: chatmsgCategory, Keys: "Tab 聚焦，Enter 或 Space 回到底部。",
		Code: `ui.Box().Children(func() {
	chat.ScrollToBottomButton(func() bool { return !list.AtEnd() }, func() int { return 3 }, list.ScrollToEnd)
})`,
		Demo: func(log func(string)) {
			away := ui.NewSignal(true)
			unread := ui.NewSignal(3.0)
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Away from bottom": away}, "Away from bottom")
				root, _ := input.NumberInput(unread, input.NumberInputOptions{Min: 0, Max: 99, Label: "Unread"})
				root.OnChange(func() { log(fmt.Sprintf("unread %v", unread.Peek())) })
			})
			inputSection("Live", func() {
				ui.Box().Style(s.Height(120), s.Background(core.Tokens().Surface), s.BorderWidth(1), s.BorderColor(core.Tokens().Border)).Children(func() {
					chat.ScrollToBottomButton(away.Get, func() int { return int(unread.Get()) }, func() {
						away.Set(false)
						unread.Set(0)
						log("back to the bottom")
					})
				})
			})
		}},
	{ID: "220", Name: "TypingIndicator", ZhName: "正在输入", Category: chatmsgCategory, Keys: "不获取焦点；减少动画时显示静态文字。",
		Code: `chat.TypingIndicator("Herald")`,
		Demo: func(log func(string)) {
			typing := ui.NewSignal(true)
			inputSection("Parameters", func() {
				inputFlags(log, map[string]*ui.Signal[bool]{"Typing": typing}, "Typing")
			})
			inputSection("Live", func() {
				ui.Show(typing, func() { chat.TypingIndicator("Herald") })
			})
		}},
}
