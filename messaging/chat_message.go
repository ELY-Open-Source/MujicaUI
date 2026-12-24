package messaging

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChatEntry is one message of a person-to-person chat.
type ChatEntry struct {
	// ID is unique and stable; Author is required.
	ID, Author string
	Image      *ui.Bitmap
	Time       time.Time
	Text       string
	Edited     bool
	// Own marks the user's own messages, shown on the right.
	Own bool
}

// ChatMessageOptions configure a ChatMessage.
type ChatMessageOptions struct {
	// Continued hides repeated author details.
	Continued bool
	// Reply builds a quoted message above the text, as QuoteReply.
	Reply func()
	// Reactions builds the reaction row below the text.
	Reactions func()
}

// chatMergeGap is how close two messages must be to merge.
const chatMergeGap = 5 * time.Minute

// ChatContinues merges matching authors within five minutes.
func ChatContinues(prev, cur ChatEntry) bool {
	d := cur.Time.Sub(prev.Time)
	return prev.Author == cur.Author && prev.Own == cur.Own && d >= 0 && d < chatMergeGap
}

// ChatMessage displays text, timestamps, edits and interaction slots.
func ChatMessage(m ChatEntry, opts ChatMessageOptions) ui.Element {
	if m.Author == "" {
		panic("mujica: ChatMessage needs an Author")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	role := chat.MessageAssistant
	if m.Own {
		role = chat.MessageUser
	}
	bo := chat.MessageBubbleOptions{}
	const avatar = 32
	if !opts.Continued {
		bo.Name = m.Author
		bo.Avatar = func() {
			display.Avatar(m.Author, display.AvatarOptions{Image: func() *ui.Bitmap { return m.Image }, Size: avatar})
		}
	} else {
		bo.Avatar = func() { ui.Box().Style(s.Width(avatar), s.NoShrink(true)) }
	}
	e := chat.MessageBubble(role, bo, func() {
		if opts.Reply != nil {
			opts.Reply()
		}
		ui.Text(m.Text).Selectable().FocusRing(false).Style(s.LineHeight(theme.LineHeight))
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			small := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			if !m.Time.IsZero() {
				ui.Text(m.Time.Format(core.Msg("chat_message.time"))).Style(small, s.FontFeatures("tnum"))
			}
			if m.Edited {
				ui.Text(core.Msg("chat_message.edited")).Style(small, s.Italic(true))
			}
		})
		if opts.Reactions != nil {
			ui.Row().Style(s.Gap(u), s.Wrap(true)).Children(opts.Reactions)
		}
	})
	if opts.Continued {
		e.Label(m.Author).Style(s.Margin(-u*2, 0, 0, 0))
	}
	return e
}
