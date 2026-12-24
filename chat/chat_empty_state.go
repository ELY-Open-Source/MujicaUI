package chat

import (
	"cmp"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
)

// ChatEmptyKind is why a chat is empty; zero is ChatEmptyNew.
type ChatEmptyKind int

const (
	// ChatEmptyNew: a new conversation with no messages.
	ChatEmptyNew ChatEmptyKind = iota
	// ChatEmptyNoResults: a conversation search matched nothing.
	ChatEmptyNoResults
	// ChatEmptyOffline: the connection is down.
	ChatEmptyOffline
)

// ChatEmptyStateOptions configure a ChatEmptyState; empty texts use built-in copy.
type ChatEmptyStateOptions struct {
	Kind ChatEmptyKind
	// Query, for ChatEmptyNoResults, is named in the description.
	Query       func() string
	Title       string
	Description string
	// Action replaces the kind's built-in button text.
	Action string
	// OnAction runs as the user clicks the button.
	OnAction func()
}

// ChatEmptyState explains an empty chat and offers the next step.
func ChatEmptyState(opts ChatEmptyStateOptions) ui.Element {
	switch opts.Kind {
	case ChatEmptyNew:
		return feedback.EmptyState(feedback.EmptyStateOptions{
			Title:       cmp.Or(opts.Title, core.Msg("chat_empty_state.new.title")),
			Description: cmp.Or(opts.Description, core.Msg("chat_empty_state.new.description")),
			Icon:        icons.Must("star"),
			Action:      cmp.Or(opts.Action, core.Msg("chat_empty_state.new.action")),
			OnAction:    opts.OnAction,
		})
	case ChatEmptyNoResults:
		return feedback.EmptyState(feedback.EmptyStateOptions{
			Kind: feedback.EmptyNoResults, Query: opts.Query, Title: opts.Title, Description: opts.Description,
			Action: cmp.Or(opts.Action, core.Msg("chat_empty_state.no_results.action")), OnAction: opts.OnAction,
		})
	case ChatEmptyOffline:
		return feedback.EmptyState(feedback.EmptyStateOptions{
			Title:       cmp.Or(opts.Title, core.Msg("chat_empty_state.offline.title")),
			Description: cmp.Or(opts.Description, core.Msg("chat_empty_state.offline.description")),
			Icon:        icons.Must("wifi-off"),
			Action:      cmp.Or(opts.Action, core.Msg("chat_empty_state.offline.action")),
			OnAction:    opts.OnAction,
		})
	}
	panic("mujica: ChatEmptyState Kind out of range")
}
