package account

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

var settingsPages = []SettingsPage{{ID: "general", Label: "General"}, {ID: "privacy", Label: "Privacy"}}

func settingsView(page *ui.Signal[string], sound, track *ui.Signal[bool], changes *int) {
	SettingsLayout(page, settingsPages, SettingsLayoutOptions{}, func(id string) {
		switch id {
		case "general":
			SettingsSection("Notifications", func() {
				SettingsRow("Sound", SettingsRowOptions{ID: "sound", Description: "Chime on new messages."}, func() ui.Element {
					return input.Switch(sound, "", input.SwitchOptions{})
				})
			})
		case "privacy":
			SettingsSection("Data", func() {
				SettingsRow("Usage reports", SettingsRowOptions{ID: "track"}, func() ui.Element {
					return input.Switch(track, "", input.SwitchOptions{})
				})
			})
		}
	}).OnChange(func() { *changes++ })
}

func TestSettingsLayoutNavigatesAndLabelsRows(t *testing.T) {
	page, sound, track, n := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(false), 0
	tt := accountTester(t, 900, 500, func() { settingsView(page, sound, track, &n) })
	if page.Peek() != "general" || !tt.HasText("Chime on new messages.") {
		t.Fatalf("first page: %q", page.Peek())
	}
	if err := tt.Click("Chime on new messages."); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("Sound") || !sound.Peek() {
		t.Fatal("row label does not reach its control")
	}
	if err := tt.Click("Privacy"); err != nil {
		t.Fatal(err)
	}
	if page.Peek() != "privacy" || n != 1 || !tt.HasText("Usage reports") || tt.HasText("Sound") {
		t.Fatalf("page %q changes %d texts %q", page.Peek(), n, tt.Texts())
	}
	page.Set("general")
	tt.Frame()
	if n != 1 || !tt.HasText("Chime on new messages.") {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestSettingsLayoutRejectsUnknownPage(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unknown page accepted")
		}
	}()
	page := ui.NewSignal("nope")
	accountTester(t, 400, 300, func() { SettingsLayout(page, settingsPages, SettingsLayoutOptions{}, func(string) {}) })
}

func TestSettingsLayoutSnapshot(t *testing.T) {
	snapshot(t, "settings_layout", 860, 360, func() {
		page := ui.NewSignal("general")
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			settingsView(page, ui.NewSignal(true), ui.NewSignal(false), new(int))
		})
	})
}

func TestSettingsLayoutDisabledNavigationAndControl(t *testing.T) {
	page, sound, track, changes := ui.NewSignal("general"), ui.NewSignal(false), ui.NewSignal(false), 0
	tt := accountTester(t, 900, 500, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Disabled(true).Children(func() { settingsView(page, sound, track, &changes) })
	})
	if err := tt.Click("Privacy"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if page.Peek() != "general" || sound.Peek() || track.Peek() || changes != 0 {
		t.Fatal("disabled settings change state")
	}
}
