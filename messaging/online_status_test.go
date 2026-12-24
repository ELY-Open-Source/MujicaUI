package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOnlineStatusTextAndShape(t *testing.T) {
	tt := mediaOpen(t, 500, 80, func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			for _, p := range []PresenceStatus{PresenceOnline, PresenceAway, PresenceBusy, PresenceOffline} {
				OnlineStatus(func() PresenceStatus { return p }, OnlineStatusOptions{})
			}
			OnlineStatus(func() PresenceStatus { return PresenceBusy }, OnlineStatusOptions{HideText: true})
		})
	})
	for _, s := range []string{"Online", "Away", "Offline"} {
		if mediaTextCount(tt, s) != 1 {
			t.Fatalf("%s seen %d times: %v", s, mediaTextCount(tt, s), tt.Texts())
		}
	}
	if mediaTextCount(tt, "Busy") != 2 {
		t.Fatalf("Busy seen %d times", mediaTextCount(tt, "Busy"))
	}
	if _, ok := tt.Find("Busy"); !ok {
		t.Fatal("hidden text not kept as the name")
	}
	mediaPanics(t, "mujica: unknown PresenceStatus 9", func() {
		OnlineStatus(func() PresenceStatus { return PresenceStatus(9) }, OnlineStatusOptions{})
	})
	status := ui.NewSignal(PresenceOnline)
	outside := mediaOpen(t, 200, 80, func() { OnlineStatus(status.Get, OnlineStatusOptions{}) })
	status.Set(PresenceAway)
	outside.Frame()
	if !outside.HasText("Away") || outside.HasText("Online") {
		t.Fatalf("texts %v", outside.Texts())
	}
}

func TestOnlineStatusSnapshot(t *testing.T) {
	snapshot(t, "online_status", 420, 60, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			for _, p := range []PresenceStatus{PresenceOnline, PresenceAway, PresenceBusy, PresenceOffline} {
				OnlineStatus(func() PresenceStatus { return p }, OnlineStatusOptions{})
			}
		})
	})
}
