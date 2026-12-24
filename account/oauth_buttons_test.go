package account

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var oauthProviders = []OAuthProvider{{ID: "gh", Name: "GitHub"}, {ID: "sso", Name: "Company SSO"}}

func TestOAuthButtonsChooseAndPending(t *testing.T) {
	var chosen []string
	pending, disabled := ui.NewSignal(""), ui.NewSignal(false)
	tt := accountTester(t, 420, 200, func() {
		OAuthButtons(oauthProviders, func(id string) { chosen = append(chosen, id) }, OAuthButtonsOptions{Pending: pending.Get}).
			Disabled(disabled.Get)
	})
	if err := tt.Click("Continue with Company SSO"); err != nil {
		t.Fatal(err)
	}
	pending.Set("sso")
	tt.Frame()
	_ = tt.Click("Continue with GitHub")
	_ = tt.Click("Continue with Company SSO")
	if len(chosen) != 1 || chosen[0] != "sso" {
		t.Fatalf("chosen %v", chosen)
	}
	pending.Set("")
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Continue with GitHub")
	if len(chosen) != 1 {
		t.Fatal("disabled buttons chose")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("nameless provider accepted")
		}
	}()
	accountTester(t, 100, 100, func() { OAuthButtons([]OAuthProvider{{ID: "x"}}, func(string) {}, OAuthButtonsOptions{}) })
}

func TestOAuthButtonsSnapshot(t *testing.T) {
	snapshot(t, "oauth_buttons", 380, 130, func() {
		padded(func() {
			OAuthButtons(oauthProviders, func(string) {}, OAuthButtonsOptions{Pending: func() string { return "gh" }})
		})
	})
}

func TestOAuthButtonsKeyboard(t *testing.T) {
	chosen := ""
	tt := accountTester(t, 600, 300, func() {
		OAuthButtons(oauthProviders, func(id string) { chosen = id }, OAuthButtonsOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if chosen != "sso" {
		t.Fatalf("keyboard provider %q", chosen)
	}
}
