package account_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
)

func ExampleLoginForm() {
	var state account.LoginFormState
	render(func() {
		account.LoginForm(&state, func(account, password string, remember bool) {
			// Submit credentials through the caller-provided auth service.
			state.EndSubmit("")
		}, account.LoginFormOptions{})
	})
}

func ExampleOAuthButtons() {
	providers := []account.OAuthProvider{{ID: "sso", Name: "Company SSO"}}
	render(func() {
		account.OAuthButtons(providers, func(id string) { fmt.Println("start sign-in with", id) }, account.OAuthButtonsOptions{})
	})
}

func ExampleProfileEditor() {
	saved := ui.NewSignal(account.Profile{Name: "Sakiko", Bio: "Keyboard."})
	profile := ui.NewSignal(saved.Peek())
	render(func() {
		account.ProfileEditor(profile, account.ProfileEditorOptions{Saved: saved.Get, OnSave: func() { saved.Set(profile.Peek()) }})
	})
}

func ExampleAccountSwitcher() {
	current := ui.NewSignal("a")
	accounts := []account.Account{{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis"}}
	render(func() {
		account.AccountSwitcher(current, accounts, account.AccountSwitcherOptions{OnAdd: func() { fmt.Println("sign in another account") }})
	})
}

func ExampleWorkspaceSwitcher() {
	current := ui.NewSignal("ave")
	spaces := []account.Workspace{{ID: "ave", Name: "Ave Mujica"}, {ID: "mygo", Name: "MyGO!!!!!"}}
	render(func() { account.WorkspaceSwitcher(current, spaces) })
}

func ExampleApiKeyManager() {
	var state account.ApiKeyManagerState
	keys := []account.APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c"}}
	render(func() {
		account.ApiKeyManager(&state, keys, func(name string) {
			fmt.Println("create", name)
			state.Reveal("secret from your key service")
		}, func(id string) { fmt.Println("revoke", id) })
	})
}

func ExampleUsageQuota() {
	items := []account.QuotaItem{{ID: "api", Label: "API calls", Used: 4200, Limit: 10000}, {ID: "disk", Label: "Storage", Used: 9, Limit: 10, Unit: "GB"}}
	var reset time.Time
	render(func() {
		if reset.IsZero() {
			reset = ui.Current().Now().Add(72 * time.Hour)
		}
		account.UsageQuota(items, account.UsageQuotaOptions{ResetAt: func() time.Time { return reset }})
	})
}

func ExampleOnboardingWizard() {
	step := ui.NewSignal(0)
	steps := []account.WizardStep{{ID: "welcome", Title: "Welcome"}, {ID: "theme", Title: "Pick a theme"}, {ID: "done", Title: "Done"}}
	render(func() {
		account.OnboardingWizard(step, steps, account.OnboardingWizardOptions{OnFinish: func() { fmt.Println("onboarded") }})
	})
}

func ExampleWhatsNewDialog() {
	open, hide := ui.NewSignal(true), ui.NewSignal(false)
	releases := []account.Release{{ID: "1.1", Version: "1.1", Changes: []account.ReleaseChange{{ID: "c", Kind: account.ChangeNew, Text: "500 components."}}}}
	render(func() {
		account.WhatsNewDialog(open, hide, releases, account.WhatsNewDialogOptions{})
	})
}

func ExampleFeedbackWidget() {
	var state account.FeedbackWidgetState
	render(func() {
		account.FeedbackWidget(&state, func(f account.Feedback) {
			fmt.Println("send", f.Kind)
			state.EndSubmit("")
		}, account.FeedbackWidgetOptions{})
	})
}
