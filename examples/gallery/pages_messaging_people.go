package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/messaging"
)

func channelListDemo(log func(string)) {
	selected := ui.NewSignal("")
	disabled, muted, pinned := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, muted, "Mute general")
	mediaCheck(log, pinned, "Pin general")
	messaging.ChannelList(selected, func() []messaging.ChannelGroup {
		return []messaging.ChannelGroup{
			{ID: "channels", Title: "Channels", Channels: []messaging.Channel{
				{ID: "general", Name: "general", Unread: 3, Muted: muted.Get(), Pinned: pinned.Get()}, {ID: "rehearsal", Name: "rehearsal", Pinned: true},
				{ID: "random", Name: "random", Unread: 120, Muted: true},
			}},
			{ID: "direct", Title: "Direct messages", Channels: []messaging.Channel{{ID: "uika", Name: "Uika", Direct: true, Presence: messaging.PresenceOnline}}},
		}
	}, messaging.ChannelListOptions{}).Disabled(disabled).OnChange(func() { log("channel " + selected.Peek()) })
	ui.Text(func() string { return "Selected: " + selected.Get() })
}

func memberListDemo(log func(string)) {
	selected := ui.NewSignal("")
	disabled, empty := ui.NewSignal(false), ui.NewSignal(false)
	members := ui.NewSignalFunc([]messaging.Member{
		{ID: "1", Name: "Sakiko", Presence: messaging.PresenceOnline, Role: "Leader"},
		{ID: "2", Name: "Uika", Presence: messaging.PresenceBusy, Role: "Vocal"},
		{ID: "3", Name: "Mutsumi", Presence: messaging.PresenceAway}, {ID: "4", Name: "Umiri", Presence: messaging.PresenceOffline},
	}, nil)
	mediaCheck(log, disabled, "Disabled")
	mediaCheck(log, empty, "Empty")
	input.Button("Toggle Uika presence", func() {
		next := slices.Clone(members.Peek())
		if next[1].Presence == messaging.PresenceOffline {
			next[1].Presence = messaging.PresenceOnline
		} else {
			next[1].Presence = messaging.PresenceOffline
		}
		members.Set(next)
		log("Uika presence changed")
	}, messagingSecondary())
	messaging.MemberList(selected, func() []messaging.Member {
		if empty.Get() {
			return nil
		}
		return members.Get()
	}, messaging.MemberListOptions{Height: 240, OnOpen: func(id string) { log("profile " + id) }}).
		Disabled(disabled).OnChange(func() { log("member " + selected.Peek()) })
}

func userProfileCardDemo(log func(string)) {
	presence := ui.NewSignal(messaging.PresenceOnline)
	actions, disabled := ui.NewSignal(true), ui.NewSignal(false)
	mediaCheck(log, actions, "Actions")
	mediaCheck(log, disabled, "Disable actions")
	messagingPresence(log, presence)
	ui.DynamicOn(actions.Get, func(on bool) {
		opts := messaging.UserProfileCardOptions{}
		if on {
			opts.Actions = func() {
				for _, action := range []string{"Message", "Call"} {
					input.Button(action, func() { log(action) }, input.ButtonOptions{}).Disabled(disabled)
				}
			}
		}
		messaging.UserProfileCard(func() messaging.UserProfile {
			return messaging.UserProfile{Name: "Sakiko Togawa", Presence: presence.Get(), Role: "Keyboard", Status: "In rehearsal", About: "Founder of the masquerade."}
		}, opts)
	})
}

func onlineStatusDemo(log func(string)) {
	presence := ui.NewSignal(messaging.PresenceOnline)
	hidden := ui.NewSignal(false)
	mediaCheck(log, hidden, "Hide text")
	messagingPresence(log, presence)
	ui.DynamicOn(hidden.Get, func(hide bool) {
		messaging.OnlineStatus(presence.Get, messaging.OnlineStatusOptions{HideText: hide})
	})
	inputSection("States", func() {
		for p := messaging.PresenceOffline; p <= messaging.PresenceBusy; p++ {
			messaging.OnlineStatus(func() messaging.PresenceStatus { return p }, messaging.OnlineStatusOptions{})
		}
	})
}

func statusSetterDemo(log func(string)) {
	status := ui.NewSignal(messaging.CustomStatus{})
	disabled := ui.NewSignal(false)
	mediaCheck(log, disabled, "Disabled")
	messaging.StatusSetter(status, messaging.StatusSetterOptions{}).Disabled(disabled).OnChange(func() { log("status changed") })
	ui.Text(func() string {
		v := status.Get()
		return fmt.Sprintf("Text: %s; expires: %v", v.Text, v.Until)
	})
}

func messagingPresence(log func(string), value *ui.Signal[messaging.PresenceStatus]) {
	items := []input.SelectOption[messaging.PresenceStatus]{
		{Value: messaging.PresenceOnline, Label: "Online"}, {Value: messaging.PresenceAway, Label: "Away"},
		{Value: messaging.PresenceBusy, Label: "Busy"}, {Value: messaging.PresenceOffline, Label: "Offline"},
	}
	input.Select(value, items, input.SelectOptions{Label: "Presence"}).OnChange(func() { log(fmt.Sprintf("presence %d", value.Peek())) })
}
