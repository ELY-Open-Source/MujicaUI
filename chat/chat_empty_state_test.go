package chat

import (
	"testing"

	"github.com/ELY-Open-Source/MujicaUI/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChatEmptyStateKinds(t *testing.T) {
	cases := []struct {
		opts   ChatEmptyStateOptions
		texts  []string
		action string
	}{
		{ChatEmptyStateOptions{}, []string{"Start a conversation"}, "New conversation"},
		{ChatEmptyStateOptions{Kind: ChatEmptyNoResults, Query: func() string { return "minuet" }}, []string{"minuet"}, "Clear search"},
		{ChatEmptyStateOptions{Kind: ChatEmptyOffline}, []string{"You are offline"}, "Retry"},
		{ChatEmptyStateOptions{Kind: ChatEmptyOffline, Title: "Lost the court", Action: "Reconnect"}, []string{"Lost the court"}, "Reconnect"},
	}
	for _, tc := range cases {
		acted := 0
		opts := tc.opts
		opts.OnAction = func() { acted++ }
		tt := chatTester(420, 320, func() { ChatEmptyState(opts) })
		for _, text := range tc.texts {
			if !tt.HasText(text) {
				t.Errorf("%q missing from %q", text, tt.Texts())
			}
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if err := tt.Click(tc.action); err != nil || acted != 2 {
			t.Errorf("action %q acted %d (%v)", tc.action, acted, err)
		}
	}
}

func TestChatEmptyStateRejectsBadKind(t *testing.T) {
	mustPanic(t, "mujica: ChatEmptyState Kind out of range", func() {
		ui.NewTester(func() { core.Use(nil, func() { ChatEmptyState(ChatEmptyStateOptions{Kind: 9}) }) }, 100, 100)
	})
}

func TestChatEmptyStateSnapshot(t *testing.T) {
	snapshot(t, "chat_empty_state", 820, 240, func() {
		ui.Row().Style(s.Padding(16), s.Gap(8)).Children(func() {
			for _, k := range []ChatEmptyKind{ChatEmptyNew, ChatEmptyNoResults, ChatEmptyOffline} {
				ui.Column().Style(s.Width(260)).Children(func() {
					ChatEmptyState(ChatEmptyStateOptions{Kind: k, Query: func() string { return "minuet" }})
				})
			}
		})
	})
}
