package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MessageStatus is where a chat message is in its delivery.
type MessageStatus int

const (
	// MessageNoStatus shows no status.
	MessageNoStatus MessageStatus = iota
	MessageSending
	MessageStreaming
	MessageSent
	MessageFailed
)

// MessageHeaderOptions configure a MessageHeader; zero fields are hidden.
type MessageHeaderOptions struct {
	Model string
	Time  time.Time
	// Status follows; nil is MessageNoStatus.
	Status func() MessageStatus
}

// MessageHeader shows a message's model, time and status as icon and text.
func MessageHeader(opts MessageHeaderOptions) ui.Element {
	status := ui.NewMemo(func() MessageStatus {
		if opts.Status == nil {
			return MessageNoStatus
		}
		v := opts.Status()
		if v < MessageNoStatus || v > MessageFailed {
			panic("mujica: unknown MessageStatus")
		}
		return v
	})
	k := core.Tokens()
	u := core.Density().Unit()
	row := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	return row.Children(func() {
		if opts.Model != "" {
			ui.Text(opts.Model).Style(s.FontWeight(600), s.TextColor(k.Text), s.SingleLine(true))
		}
		if !opts.Time.IsZero() {
			ui.Text(opts.Time.Format(core.Msg("message_header.time"))).Style(s.FontFeatures("tnum"), s.SingleLine(true))
		}
		ui.DynamicOn(status.Get, messageHeaderStatus)
	})
}

// messageHeaderStatus shows one status.
func messageHeaderStatus(status MessageStatus) {
	k := core.Tokens()
	u := core.Density().Unit()
	key, icon, color := "", "", k.TextMuted
	switch status {
	case MessageNoStatus:
		return
	case MessageSending:
		key, icon = "message_header.sending", "clock"
	case MessageStreaming:
		key = "message_header.streaming"
	case MessageSent:
		key, icon = "message_header.sent", "check"
	case MessageFailed:
		key, icon, color = "message_header.failed", "circle-alert", k.Danger
	}
	ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(color)).Children(func() {
		if icon == "" {
			core.Spinner(core.SpinnerOptions{Size: 12, Label: func() string { return core.Msg(key) }})
		} else {
			ui.Icon(icons.Must(icon)).Style(s.Size(12, 12))
		}
		ui.Text(core.Msg(key)).Style(s.SingleLine(true))
	})
}
