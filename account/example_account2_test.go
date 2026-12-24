//go:build mujica_old

package account_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
	"github.com/ELY-Open-Source/MujicaUI/core"
)

func ExampleLoginForm() {
	var state account.LoginFormState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.LoginForm(c, &state, account.LoginFormOptions{OnSubmit: func(account, password string, remember bool) {
			// Submit credentials through the caller-provided auth service.
			state.EndSubmit("")
		}})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOAuthButtons() {
	providers := []account.OAuthProvider{{ID: "sso", Name: "Company SSO"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if id, ok := account.OAuthButtons(c, providers, account.OAuthButtonsOptions{}).Chosen(); ok {
			fmt.Println("start sign-in with", id)
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleProfileEditor() {
	saved := account.Profile{Name: "Sakiko", Bio: "Keyboard."}
	profile := saved
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if account.ProfileEditor(c, &profile, account.ProfileEditorOptions{Saved: saved}).Save() {
			saved = profile
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAccountSwitcher() {
	current := "a"
	accounts := []account.Account{{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if account.AccountSwitcher(c, &current, accounts, account.AccountSwitcherOptions{}).Add() {
			fmt.Println("sign in another account")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWorkspaceSwitcher() {
	current := "ave"
	spaces := []account.Workspace{{ID: "ave", Name: "Ave Mujica"}, {ID: "mygo", Name: "MyGO!!!!!"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.WorkspaceSwitcher(c, &current, spaces, account.WorkspaceSwitcherOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleApiKeyManager() {
	var state account.ApiKeyManagerState
	keys := []account.APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if name, ok := account.ApiKeyManager(c, &state, keys, account.ApiKeyManagerOptions{}).Create(); ok {
			fmt.Println("create", name)
			state.Reveal("secret from your key service")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleUsageQuota() {
	items := []account.QuotaItem{{Label: "API calls", Used: 4200, Limit: 10000}, {Label: "Storage", Used: 9, Limit: 10, Unit: "GB"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.UsageQuota(c, items, account.UsageQuotaOptions{ResetAt: time.Now().Add(72 * time.Hour)})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleOnboardingWizard() {
	step := 0
	steps := []account.WizardStep{{Title: "Welcome"}, {Title: "Pick a theme"}, {Title: "Done"}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if account.OnboardingWizard(c, &step, steps, account.OnboardingWizardOptions{}).Finished() {
			fmt.Println("onboarded")
		}
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleWhatsNewDialog() {
	open, hide := true, false
	releases := []account.Release{{Version: "1.1", Changes: []account.ReleaseChange{{Kind: account.ChangeNew, Text: "500 components."}}}}
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		account.WhatsNewDialog(c, &open, &hide, releases, account.WhatsNewDialogOptions{})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleFeedbackWidget() {
	var state account.FeedbackWidgetState
	view := func(c *ui.Context) {
		core.Use(c, core.Settings{})
		if f, ok := account.FeedbackWidget(c, &state, account.FeedbackWidgetOptions{}).Submitted(); ok {
			fmt.Println("send", f.Kind)
			state.EndSubmit("")
		}
	}
	ui.Render(view, 400, 300, 1)
}
