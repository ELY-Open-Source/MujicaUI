package main

// accountCode contains the compiled Example bodies.
var accountCode = map[string]string{
	"SettingsLayout": `page, sound := ui.NewSignal(""), ui.NewSignal(true)
pages := []account.SettingsPage{{ID: "general", Label: "General"}, {ID: "privacy", Label: "Privacy"}}
view := func() {
	account.SettingsLayout(page, pages, account.SettingsLayoutOptions{}, func(id string) {
		account.SettingsSection("Notifications", func() {
			account.SettingsRow("Sound", account.SettingsRowOptions{ID: "sound"}, func() ui.Element {
				return input.Switch(sound, "", input.SwitchOptions{})
			})
		})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"SettingsSearch": `query, page := ui.NewSignal(""), ui.NewSignal("general")
entries := []account.SettingEntry{{ID: "sound", Page: "general", Label: "Sound", Keywords: []string{"audio"}}}
view := func() {
	account.SettingsSearch(query, entries, account.SettingsSearchOptions{OnChoose: func(e account.SettingEntry) {
		page.Set(e.Page)
	}})
	fmt.Println("page", page.Peek())
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"ThemeSelector": `mode := ui.NewSignal(core.System)
ui.Render(func() {
	core.Use(func() core.Settings { return core.Settings{Mode: mode.Get()} }, func() {
		account.ThemeSelector(mode)
	})
}, 400, 300, 1)`,
	"AccentColorPicker": `accent := ui.NewSignal(s.Hex("#7D2034"))
render(func() { account.AccentColorPicker(accent, account.AccentColorPickerOptions{}) })`,
	"ShortcutRecorder": `palette := ui.NewSignal(account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
taken := []account.ShortcutBinding{{ID: "save", Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}}}
view := func() {
	account.ShortcutRecorder(palette, account.ShortcutRecorderOptions{
		Label: "Command palette",
		Taken: func() []account.ShortcutBinding { return taken },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"KeyboardShortcutsList": `query := ui.NewSignal("")
groups := []account.ShortcutGroup{{ID: "general", Title: "General", Bindings: []account.ShortcutBinding{
	{ID: "palette", Action: "Command palette", Shortcut: account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}},
}}}
render(func() { account.KeyboardShortcutsList(query, groups, account.KeyboardShortcutsListOptions{}) })`,
	"LoginForm": `var state account.LoginFormState
view := func() {
	account.LoginForm(&state, func(account, password string, remember bool) {
		// Submit credentials through the caller-provided auth service.
		state.EndSubmit("")
	}, account.LoginFormOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"OAuthButtons": `providers := []account.OAuthProvider{{ID: "sso", Name: "Company SSO"}}
view := func() {
	account.OAuthButtons(providers, func(id string) { fmt.Println("start sign-in with", id) }, account.OAuthButtonsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"TwoFactorInput": `code := ui.NewSignal("")
var resendAt time.Time
view := func() {
	if resendAt.IsZero() {
		resendAt = ui.Current().Now().Add(30 * time.Second)
	}
	account.TwoFactorInput(code, account.TwoFactorInputOptions{
		ResendAt:   func() time.Time { return resendAt },
		OnComplete: func() { fmt.Println("verify the code") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"ProfileEditor": `saved := ui.NewSignal(account.Profile{Name: "Sakiko", Bio: "Keyboard."})
profile := ui.NewSignal(saved.Peek())
view := func() {
	account.ProfileEditor(profile, account.ProfileEditorOptions{Saved: saved.Get, OnSave: func() { saved.Set(profile.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"AccountSwitcher": `current := ui.NewSignal("a")
accounts := []account.Account{{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis"}}
view := func() {
	account.AccountSwitcher(current, accounts, account.AccountSwitcherOptions{OnAdd: func() { fmt.Println("sign in another account") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"WorkspaceSwitcher": `current := ui.NewSignal("ave")
spaces := []account.Workspace{{ID: "ave", Name: "Ave Mujica"}, {ID: "mygo", Name: "MyGO!!!!!"}}
render(func() { account.WorkspaceSwitcher(current, spaces) })`,
	"UserMenu": `status := ui.NewSignal(account.UserStatusOnline)
view := func() {
	account.UserMenu(status, account.UserMenuOptions{Name: "Sakiko Togawa", OnSignOut: func() { fmt.Println("sign out") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"SessionList": `sessions := []account.Session{{ID: "s1", Device: "MacBook Pro", Current: true}, {ID: "s2", Device: "iPhone", Location: "Osaka"}}
view := func() {
	account.SessionList(sessions, func(id string) { fmt.Println("sign out", id) }, func() { fmt.Println("sign out others") })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"ApiKeyManager": `var state account.ApiKeyManagerState
keys := []account.APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c"}}
view := func() {
	account.ApiKeyManager(&state, keys, func(name string) {
		fmt.Println("create", name)
		state.Reveal("secret from your key service")
	}, func(id string) { fmt.Println("revoke", id) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"UsageQuota": `items := []account.QuotaItem{{ID: "api", Label: "API calls", Used: 4200, Limit: 10000}, {ID: "disk", Label: "Storage", Used: 9, Limit: 10, Unit: "GB"}}
var reset time.Time
view := func() {
	if reset.IsZero() {
		reset = ui.Current().Now().Add(72 * time.Hour)
	}
	account.UsageQuota(items, account.UsageQuotaOptions{ResetAt: func() time.Time { return reset }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"OnboardingWizard": `step := ui.NewSignal(0)
steps := []account.WizardStep{{ID: "welcome", Title: "Welcome"}, {ID: "theme", Title: "Pick a theme"}, {ID: "done", Title: "Done"}}
view := func() {
	account.OnboardingWizard(step, steps, account.OnboardingWizardOptions{OnFinish: func() { fmt.Println("onboarded") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"Coachmark": `open, step := ui.NewSignal(true), ui.NewSignal(0)
view := func() {
	compose := input.Button("Compose", func() {}, input.ButtonOptions{})
	account.Coachmark(open, step, []account.CoachmarkStep{{Anchor: compose, Title: "Write here", Body: "Start a new letter."}},
		account.CoachmarkOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"WhatsNewDialog": `open, hide := ui.NewSignal(true), ui.NewSignal(false)
releases := []account.Release{{ID: "1.1", Version: "1.1", Changes: []account.ReleaseChange{{ID: "c", Kind: account.ChangeNew, Text: "500 components."}}}}
view := func() {
	account.WhatsNewDialog(open, hide, releases, account.WhatsNewDialogOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
	"FeedbackWidget": `var state account.FeedbackWidgetState
view := func() {
	account.FeedbackWidget(&state, func(f account.Feedback) {
		fmt.Println("send", f.Kind)
		state.EndSubmit("")
	}, account.FeedbackWidgetOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
}
