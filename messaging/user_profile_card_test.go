package messaging

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

func TestUserProfileCard(t *testing.T) {
	clicked := 0
	prof := ui.NewSignal(UserProfile{Name: "Sakiko Togawa", Presence: PresenceBusy, Role: "Keyboard", Status: "In rehearsal"})
	tt := mediaOpen(t, 400, 300, func() {
		UserProfileCard(prof.Get, UserProfileCardOptions{Actions: func() {
			input.Button("Message", func() { clicked++ }, input.ButtonOptions{})
		}})
	})
	for _, text := range []string{"Sakiko Togawa", "Busy", "Keyboard", "In rehearsal"} {
		if !tt.HasText(text) {
			t.Fatalf("no %q in %v", text, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if clicked != 1 {
		t.Fatal("action slot not reachable by keyboard")
	}
	prof.Set(UserProfile{Name: "Uika Misumi", Presence: PresenceAway})
	tt.Frame()
	if !tt.HasText("Uika Misumi") || !tt.HasText("Away") || tt.HasText("Keyboard") || tt.HasText("In rehearsal") {
		t.Fatalf("profile does not follow: %v", tt.Texts())
	}
	mediaPanics(t, "mujica: UserProfileCard needs a Name", func() {
		UserProfileCard(func() UserProfile { return UserProfile{} }, UserProfileCardOptions{})
	})
}

func TestUserProfileCardSnapshot(t *testing.T) {
	prof := UserProfile{Name: "Sakiko Togawa", Presence: PresenceOnline, Role: "Keyboard", Status: "Composing the second act",
		About: "Founder of the masquerade."}
	snapshot(t, "user_profile_card", 360, 260, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			UserProfileCard(func() UserProfile { return prof }, UserProfileCardOptions{Actions: func() {
				input.Button("Message", func() {}, input.ButtonOptions{})
				input.Button("Call", func() {}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			}})
		})
	})
}
