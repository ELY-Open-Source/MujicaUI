package chat

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// MessageAction is one action on a chat message.
type MessageAction int

const (
	ActionCopy MessageAction = iota + 1
	ActionRegenerate
	ActionEdit
	ActionLike
	ActionDislike
	ActionSpeak
	ActionShare
)

// MessageFeedback is the user's rating of an assistant message.
type MessageFeedback int

const (
	FeedbackNone MessageFeedback = iota
	FeedbackLiked
	FeedbackDisliked
)

// MessageActionsOptions configure MessageActions.
type MessageActionsOptions struct {
	// Feedback holds the rating; nil hides like and dislike.
	Feedback *ui.Signal[MessageFeedback]
}

// messageActionIcons names each action's icon and copy key.
var messageActionIcons = map[MessageAction][2]string{
	ActionCopy:       {"copy", "message_actions.copy"},
	ActionRegenerate: {"refresh-cw", "message_actions.regenerate"},
	ActionEdit:       {"pencil", "message_actions.edit"},
	ActionLike:       {"thumbs-up", "message_actions.like"},
	ActionDislike:    {"thumbs-down", "message_actions.dislike"},
	ActionSpeak:      {"volume-2", "message_actions.speak"},
	ActionShare:      {"share-2", "message_actions.share"},
}

// messageActionsFor lists the actions a role's messages offer.
func messageActionsFor(role MessageRole, rated bool) []MessageAction {
	switch role {
	case MessageUser:
		return []MessageAction{ActionCopy, ActionEdit}
	case MessageAssistant:
		if rated {
			return []MessageAction{ActionCopy, ActionRegenerate, ActionLike, ActionDislike, ActionSpeak, ActionShare}
		}
		return []MessageAction{ActionCopy, ActionRegenerate, ActionSpeak, ActionShare}
	case MessageSystem:
		return []MessageAction{ActionCopy}
	case MessageError:
		return []MessageAction{ActionCopy, ActionRegenerate}
	}
	panic("mujica: unknown MessageRole")
}

// MessageActions is a toolbar of the actions a role's message offers; arrows move between them.
func MessageActions(role MessageRole, onAction func(action MessageAction), opts MessageActionsOptions) ui.Element {
	if onAction == nil {
		panic("mujica: MessageActions requires non-nil onAction")
	}
	root := ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center)).FocusGroup(ui.Horizontal).
		Role(ui.RoleToolbar).Label(core.Msg("message_actions.label"))
	act := func(a MessageAction) {
		slog.Debug("mujica: message_actions action", "action", a)
		onAction(a)
	}
	return root.Children(func() {
		for _, a := range messageActionsFor(role, opts.Feedback != nil) {
			ic := messageActionIcons[a]
			if a != ActionLike && a != ActionDislike {
				core.IconAction(icons.Must(ic[0]), core.Msg(ic[1]), func() { act(a) }).Tooltip(core.Msg(ic[1]))
				continue
			}
			want := FeedbackLiked
			if a == ActionDislike {
				want = FeedbackDisliked
			}
			on := ui.NewSignal(ui.Untrack(opts.Feedback.Get) == want)
			ui.Watch(func() bool { return opts.Feedback.Get() == want }, func(now, _ bool) { on.Set(now) })
			codeBlockToggle(ic[0], core.Msg(ic[1]), on).OnChange(func() {
				if on.Peek() {
					opts.Feedback.Set(want)
				} else {
					opts.Feedback.Set(FeedbackNone)
				}
				root.SetChanged()
				act(a)
			})
		}
	})
}
