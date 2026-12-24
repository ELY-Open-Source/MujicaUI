package chat

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChatContainerOptions configure a ChatContainer.
type ChatContainerOptions[T any] struct {
	// List configures the message area.
	List MessageListOptions[T]
	// Input builds the input area under the messages.
	Input func()
	// Sidebar builds a side column, as a session list; nil shows none.
	Sidebar func()
	// SidebarWidth is the side column's width in DIPs; zero means 260.
	SidebarWidth float32
}

// ChatContainer lays out a chat: sidebar, messages that follow the newest, and the input.
func ChatContainer[T any, K comparable, V ui.ListValue[T]](st *MessageListState, items V, key func(item T) K, opts ChatContainerOptions[T], row func(item T)) ui.Element {
	if opts.SidebarWidth < 0 {
		panic("mujica: ChatContainer SidebarWidth must not be negative")
	}
	w := opts.SidebarWidth
	if w == 0 {
		w = 260
	}
	k := core.Tokens()
	u := core.Density().Unit()
	shell := ui.Row().Style(s.Size(s.Fill, s.Fill), s.Align(s.Stretch), s.Background(k.Background))
	return shell.Children(func() {
		if opts.Sidebar != nil {
			ui.Column().Style(s.Width(w), s.NoShrink(true), s.MinHeight(0), s.Background(k.Surface),
				s.BorderWidth(0, theme.BorderWidth, 0, 0), s.BorderColor(k.Border)).Children(opts.Sidebar)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			MessageList(st, items, key, opts.List, row)
			if opts.Input != nil {
				ui.Column().Style(s.NoShrink(true), s.Padding(u*3, u*4), s.BorderWidth(theme.BorderWidth, 0, 0, 0), s.BorderColor(k.Border)).Children(opts.Input)
			}
		})
	})
}
