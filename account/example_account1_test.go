//go:build mujica_old

package account_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func ExampleSettingsLayout() {
	page := ""
	sound := true
	pages := []account.SettingsPage{{ID: "general", Label: "General"}, {ID: "privacy", Label: "Privacy"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.SettingsLayout(c, &page, pages, account.SettingsLayoutOptions{}, func(id string) {
			account.SettingsSection(c, "Notifications", func() {
				account.SettingsRow(c, "Sound", account.SettingsRowOptions{ID: "sound"}, func() ui.Element {
					return input.Switch(c, &sound, "", input.SwitchOptions{})
				})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSettingsSearch() {
	query, page := "", "general"
	entries := []account.SettingEntry{{ID: "sound", Page: "general", Label: "Sound", Keywords: []string{"audio"}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if e, ok := account.SettingsSearch(c, &query, entries, account.SettingsSearchOptions{}).Chosen(); ok {
			page = e.Page
		}
		fmt.Println("page", page)
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleThemeSelector() {
	mode := core.System
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{Mode: mode})
		account.ThemeSelector(c, &mode, account.ThemeSelectorOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAccentColorPicker() {
	accent := ui.Hex("#7D2034")
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.AccentColorPicker(c, &accent, account.AccentColorPickerOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleShortcutRecorder() {
	palette := account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.ShortcutRecorder(c, &palette, account.ShortcutRecorderOptions{
			Label: "Command palette",
			Taken: []account.ShortcutBinding{{Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}}},
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleKeyboardShortcutsList() {
	query := ""
	groups := []account.ShortcutGroup{{Title: "General", Bindings: []account.ShortcutBinding{
		{Action: "Command palette", Shortcut: account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}},
	}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.KeyboardShortcutsList(c, &query, groups, account.KeyboardShortcutsListOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTwoFactorInput() {
	code := ""
	resendAt := time.Now().Add(30 * time.Second)
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		r := account.TwoFactorInput(c, &code, account.TwoFactorInputOptions{ResendAt: resendAt})
		if r.Completed() {
			fmt.Println("verify the code")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleUserMenu() {
	status := account.UserStatusOnline
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if account.UserMenu(c, &status, account.UserMenuOptions{Name: "Sakiko Togawa"}).SignOut() {
			fmt.Println("sign out")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSessionList() {
	sessions := []account.Session{{ID: "s1", Device: "MacBook Pro", Current: true}, {ID: "s2", Device: "iPhone", Location: "Osaka"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := account.SessionList(c, sessions, account.SessionListOptions{}).Revoked(); ok {
			fmt.Println("sign out", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleCoachmark() {
	open, step := true, 0
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		compose := input.Button(c, "Compose", input.ButtonOptions{})
		account.Coachmark(c, &open, &step, []account.CoachmarkStep{{Anchor: compose, Title: "Write here", Body: "Start a new letter."}})
	}
	ui.Render(view, 400, 300, 1)
}
