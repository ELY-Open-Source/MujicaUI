package account_test

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func render(view func()) { ui.Render(func() { core.Use(nil, view) }, 400, 300, 1) }

func ExampleSettingsLayout() {
	page, sound := ui.NewSignal(""), ui.NewSignal(true)
	pages := []account.SettingsPage{{ID: "general", Label: "General"}, {ID: "privacy", Label: "Privacy"}}
	render(func() {
		account.SettingsLayout(page, pages, account.SettingsLayoutOptions{}, func(id string) {
			account.SettingsSection("Notifications", func() {
				account.SettingsRow("Sound", account.SettingsRowOptions{ID: "sound"}, func() ui.Element {
					return input.Switch(sound, "", input.SwitchOptions{})
				})
			})
		})
	})
}

func ExampleSettingsSearch() {
	query, page := ui.NewSignal(""), ui.NewSignal("general")
	entries := []account.SettingEntry{{ID: "sound", Page: "general", Label: "Sound", Keywords: []string{"audio"}}}
	render(func() {
		account.SettingsSearch(query, entries, account.SettingsSearchOptions{OnChoose: func(e account.SettingEntry) {
			page.Set(e.Page)
		}})
		fmt.Println("page", page.Peek())
	})
}

func ExampleThemeSelector() {
	mode := ui.NewSignal(core.System)
	ui.Render(func() {
		core.Use(func() core.Settings { return core.Settings{Mode: mode.Get()} }, func() {
			account.ThemeSelector(mode)
		})
	}, 400, 300, 1)
}

func ExampleAccentColorPicker() {
	accent := ui.NewSignal(s.Hex("#7D2034"))
	render(func() { account.AccentColorPicker(accent, account.AccentColorPickerOptions{}) })
}

func ExampleShortcutRecorder() {
	palette := ui.NewSignal(account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
	taken := []account.ShortcutBinding{{ID: "save", Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}}}
	render(func() {
		account.ShortcutRecorder(palette, account.ShortcutRecorderOptions{
			Label: "Command palette",
			Taken: func() []account.ShortcutBinding { return taken },
		})
	})
}

func ExampleKeyboardShortcutsList() {
	query := ui.NewSignal("")
	groups := []account.ShortcutGroup{{ID: "general", Title: "General", Bindings: []account.ShortcutBinding{
		{ID: "palette", Action: "Command palette", Shortcut: account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}},
	}}}
	render(func() { account.KeyboardShortcutsList(query, groups, account.KeyboardShortcutsListOptions{}) })
}

func ExampleTwoFactorInput() {
	code := ui.NewSignal("")
	var resendAt time.Time
	render(func() {
		if resendAt.IsZero() {
			resendAt = ui.Current().Now().Add(30 * time.Second)
		}
		account.TwoFactorInput(code, account.TwoFactorInputOptions{
			ResendAt:   func() time.Time { return resendAt },
			OnComplete: func() { fmt.Println("verify the code") },
		})
	})
}

func ExampleUserMenu() {
	status := ui.NewSignal(account.UserStatusOnline)
	render(func() {
		account.UserMenu(status, account.UserMenuOptions{Name: "Sakiko Togawa", OnSignOut: func() { fmt.Println("sign out") }})
	})
}

func ExampleSessionList() {
	sessions := []account.Session{{ID: "s1", Device: "MacBook Pro", Current: true}, {ID: "s2", Device: "iPhone", Location: "Osaka"}}
	render(func() {
		account.SessionList(sessions, func(id string) { fmt.Println("sign out", id) }, func() { fmt.Println("sign out others") })
	})
}

func ExampleCoachmark() {
	open, step := ui.NewSignal(true), ui.NewSignal(0)
	render(func() {
		compose := input.Button("Compose", func() {}, input.ButtonOptions{})
		account.Coachmark(open, step, []account.CoachmarkStep{{Anchor: compose, Title: "Write here", Body: "Start a new letter."}},
			account.CoachmarkOptions{})
	})
}
