package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
)

var accountTaken = []account.ShortcutBinding{{ID: "save", Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}}}

func accountRecorderDemo(log func(string)) {
	palette := ui.NewSignal(account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
	zen, disabled := ui.NewSignal(account.Shortcut{}), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled"}, disabled)
	ui.Text("Cmd/Ctrl+S is taken by Save.")
	for _, r := range []struct {
		name string
		v    *ui.Signal[account.Shortcut]
	}{{"Command palette", palette}, {"Zen mode", zen}} {
		account.ShortcutRecorder(r.v, account.ShortcutRecorderOptions{Label: r.name, Taken: func() []account.ShortcutBinding { return accountTaken }}).
			Disabled(disabled).OnChange(func() { log(fmt.Sprintf("%s = %s", r.name, r.v.Peek().String())) })
	}
}

func accountShortcutsDemo(log func(string)) {
	query := ui.NewSignal("")
	groups := []account.ShortcutGroup{
		{ID: "general", Title: "General", Bindings: []account.ShortcutBinding{
			{ID: "palette", Action: "Command palette", Shortcut: account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}},
			{ID: "settings", Action: "Settings", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}},
			{ID: "save", Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
		}},
		{ID: "editing", Title: "Editing", Bindings: []account.ShortcutBinding{
			{ID: "duplicate", Action: "Duplicate line", Shortcut: account.Shortcut{Mods: ui.Alt | ui.Shift, Key: ui.KeyDown}},
			{ID: "comment", Action: "Toggle comment", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeySlash}},
			{ID: "zen", Action: "Zen mode"},
		}},
	}
	ui.Box().Style(s.Width(480)).Children(func() {
		account.KeyboardShortcutsList(query, groups, account.KeyboardShortcutsListOptions{}).
			OnChange(func() { log(fmt.Sprintf("search %q", query.Peek())) })
	})
}

// accountLater runs fn after d, unless the demo goes first.
func accountLater() func(d time.Duration, fn func()) {
	c := ui.Current()
	cancel := func() {}
	ui.OnCleanup(func() { cancel() })
	return func(d time.Duration, fn func()) {
		cancel()
		cancel = c.After(d, fn)
	}
}

func accountLoginDemo(log func(string)) {
	form := new(account.LoginFormState)
	disabled, reject := ui.NewSignal(false), ui.NewSignal(true)
	attempts := 0
	later := accountLater()
	accountToggles(log, []string{"Disabled", "Server rejects"}, disabled, reject)
	account.LoginForm(form, func(account, password string, remember bool) {
		// Credentials stay in the caller's sign-in request.
		attempts++
		log(fmt.Sprintf("submit %q, remember %v", account, remember))
		fail := ""
		switch {
		case attempts >= 3:
			fail = "Too many attempts. Try again in 5 minutes."
		case reject.Peek():
			fail = "Wrong account or password."
		}
		later(700*time.Millisecond, func() {
			form.EndSubmit(fail)
			log(fmt.Sprintf("sign-in finished, error %q", fail))
		})
	}, account.LoginFormOptions{}).Disabled(disabled)
}

func accountOAuthDemo(log func(string)) {
	pending, disabled := ui.NewSignal(""), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled"}, disabled)
	providers := []account.OAuthProvider{{ID: "git", Name: "Git host"}, {ID: "sso", Name: "Company SSO"}, {ID: "mail", Name: "Email link"}}
	account.OAuthButtons(providers, func(id string) {
		pending.Set(id)
		log("continue with " + id)
	}, account.OAuthButtonsOptions{Pending: pending.Get}).Disabled(disabled)
	ui.Show(func() bool { return pending.Get() != "" }, func() {
		accountAction("Finish sign-in", func() {
			log("sign-in with " + pending.Peek() + " finished")
			pending.Set("")
		})
	})
}

func accountTwoFactorDemo(log func(string)) {
	code, message := ui.NewSignal(""), ui.NewSignal("")
	resendAt, disabled := ui.NewSignal(time.Time{}), ui.NewSignal(false)
	c := ui.Current()
	accountToggles(log, []string{"Disabled"}, disabled)
	account.TwoFactorInput(code, account.TwoFactorInputOptions{ResendAt: resendAt.Get, Error: message.Get,
		OnComplete: func() {
			// The code is checked here and never logged.
			message.Set("")
			if code.Peek() != "123456" {
				message.Set("That code is not right.")
			}
			log(fmt.Sprintf("code complete, accepted %v", message.Peek() == ""))
		},
		OnResend: func() {
			resendAt.Set(c.Now().Add(30 * time.Second))
			code.Set("")
			message.Set("")
			log("resend requested")
		}}).Disabled(disabled)
}

func accountProfileDemo(log func(string)) {
	p := account.Profile{Name: "Sakiko Togawa", Bio: "Keyboard, Ave Mujica."}
	saved, edit := ui.NewSignal(p), ui.NewSignal(p)
	saving, disabled := ui.NewSignal(false), ui.NewSignal(false)
	accountToggles(log, []string{"Saving", "Disabled"}, saving, disabled)
	account.ProfileEditor(edit, account.ProfileEditorOptions{Saved: saved.Get, Saving: saving.Get,
		OnSave: func() {
			saved.Set(edit.Peek())
			log("saved")
		},
		OnDiscard:      func() { log("discarded") },
		OnChangeAvatar: func() { log("change picture") },
	}).Disabled(disabled)
}
