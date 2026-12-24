package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MessageRole is who a chat message comes from.
type MessageRole int

const (
	MessageUser MessageRole = iota
	MessageAssistant
	MessageSystem
	MessageError
)

func (r MessageRole) key() string {
	switch r {
	case MessageUser:
		return "message_bubble.user"
	case MessageAssistant:
		return "message_bubble.assistant"
	case MessageSystem:
		return "message_bubble.system"
	case MessageError:
		return "message_bubble.error"
	}
	panic("mujica: unknown MessageRole")
}

// MessageBubbleOptions configure a MessageBubble.
type MessageBubbleOptions struct {
	// Name shows above the bubble; empty shows none.
	Name string
	// Avatar builds the picture beside the bubble.
	Avatar func()
	// MaxWidth caps the bubble in DIPs; zero means 560.
	MaxWidth float32
}

// MessageBubble frames one chat message by role: users right, others left, system centered.
func MessageBubble(role MessageRole, opts MessageBubbleOptions, content func()) ui.Element {
	if opts.MaxWidth < 0 {
		panic("mujica: MessageBubble MaxWidth must not be negative")
	}
	if content == nil {
		panic("mujica: MessageBubble needs content")
	}
	maxW := opts.MaxWidth
	if maxW == 0 {
		maxW = 560
	}
	k := core.Tokens()
	u := core.Density().Unit()
	label := core.Msg(role.key())
	if opts.Name != "" {
		label += ", " + opts.Name
	}
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Role(ui.RoleGroup).Label(label)
	switch role {
	case MessageUser:
		row.Style(s.Justify(s.End))
	case MessageSystem:
		row.Style(s.Justify(s.Center))
	}
	return row.Children(func() {
		if role == MessageSystem {
			ui.Row().Style(s.MaxWidth(maxW), s.Padding(u, u*3), s.Gap(u*2), s.Radius(theme.ControlRadius),
				s.Background(k.SurfaceHover), s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize))).Children(content)
			return
		}
		if opts.Avatar != nil && role != MessageUser {
			opts.Avatar()
		}
		ui.Column().Style(s.Gap(u), s.MaxWidth(maxW), s.Shrink(1), s.MinWidth(0), s.Align(messageBubbleAlign(role))).Children(func() {
			if opts.Name != "" {
				ui.Text(opts.Name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
			}
			b := ui.Column().Style(s.Padding(u*2, u*3), s.Gap(u*2), s.Radius(theme.CardRadius), s.MinWidth(0))
			switch role {
			case MessageUser:
				b.Style(s.Background(k.Selection))
			case MessageError:
				b.Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Danger))
			default:
				b.Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
			}
			b.Children(func() {
				if role != MessageError {
					content()
					return
				}
				ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.Danger))
					ui.Column().Style(s.Gap(u*2), s.Grow(1), s.MinWidth(0)).Children(content)
				})
			})
		})
		if opts.Avatar != nil && role == MessageUser {
			opts.Avatar()
		}
	})
}

func messageBubbleAlign(r MessageRole) s.Alignment {
	if r == MessageUser {
		return s.End
	}
	return s.Start
}
