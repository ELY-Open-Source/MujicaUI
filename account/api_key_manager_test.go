package account

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var apiKeys = []APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c", Created: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)}}

func TestApiKeyManagerCreateRevealOnceAndRevoke(t *testing.T) {
	logs := accountLogs(t)
	const secret = "mk_live_9f2c_SECRET_DO_NOT_LOG"
	var s ApiKeyManagerState
	var created, revoked []string
	tt := accountTester(t, 700, 600, func() {
		ApiKeyManager(&s, apiKeys, func(name string) { created = append(created, name) }, func(id string) { revoked = append(revoked, id) })
	})
	if !tt.HasText("mk_live_9f2c••••••••••••") || !tt.HasText("Created 2026-09-01 · last used never") {
		t.Fatalf("masked list: %q", tt.Texts())
	}
	_ = tt.Click("Create key")
	tt.Type("CI")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if len(created) != 1 || created[0] != "CI" {
		t.Fatalf("created %v", created)
	}
	s.Reveal(secret)
	tt.Frame()
	if s.secret.Peek() != secret || !has(tt, "Copy key") {
		t.Fatal("new key not shown")
	}
	if err := tt.Click("Copy key"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != secret {
		t.Fatal("copy did not take the key")
	}
	_ = tt.Click("I've saved it")
	if has(tt, "Copy key") || s.secret.Peek() != "" {
		t.Fatal("key still shown or kept after dismissal")
	}
	if strings.Contains(logs.String(), secret) {
		t.Fatal("the key reached the log")
	}
	_ = tt.Click("Revoke Deploy bot")
	if !tt.Focused("Cancel") {
		t.Fatal("revoke confirmation not focused on Cancel")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(revoked) != 1 || revoked[0] != "k1" {
		t.Fatalf("revoked %v", revoked)
	}
}

func TestApiKeyManagerFailAndDisabled(t *testing.T) {
	var s ApiKeyManagerState
	disabled, made := ui.NewSignal(false), 0
	tt := accountTester(t, 700, 600, func() {
		ApiKeyManager(&s, []APIKey(nil), func(string) { made++ }, func(string) {}).Disabled(disabled.Get)
	})
	if !tt.HasText("No API keys") {
		t.Fatal("no empty state")
	}
	_ = tt.Click("Create key")
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if made != 1 || !s.pending.Peek() {
		t.Fatal("escape left a pending create")
	}
	s.Fail("Key limit reached.")
	tt.Frame()
	if !tt.HasText("Key limit reached.") {
		t.Fatalf("failure: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Create key")
	if tt.HasText("New API key") {
		t.Fatal("disabled manager opened the dialog")
	}
}

func TestApiKeyManagerSnapshot(t *testing.T) {
	snapshot(t, "api_key_manager", 560, 220, func() {
		st := &ApiKeyManagerState{}
		padded(func() { ApiKeyManager(st, apiKeys, func(string) {}, func(string) {}) })
	})
}

func TestApiKeyManagerDisablingClosesEveryDialog(t *testing.T) {
	for _, phase := range []string{"name", "pending", "secret", "revoke"} {
		t.Run(phase, func(t *testing.T) {
			var s ApiKeyManagerState
			disabled := ui.NewSignal(false)
			tt := accountTester(t, 700, 600, func() {
				ui.Column().Disabled(disabled.Get).Children(func() { ApiKeyManager(&s, apiKeys, func(string) {}, func(string) {}) })
			})
			if phase == "revoke" {
				if err := tt.Click("Revoke Deploy bot"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := tt.Click("Create key"); err != nil {
					t.Fatal(err)
				}
				if phase != "name" {
					tt.Type("CI")
					tt.Key(0, ui.KeyEnter)
				}
				if phase == "secret" {
					s.Reveal("one-time-test-secret")
					tt.Frame()
				}
			}
			disabled.Set(true)
			tt.Frame()
			if tt.HasText("New API key") || tt.HasText("Copy your new key") || tt.HasText("Revoke Deploy bot?") || s.secret.Peek() != "" {
				t.Fatal("disabled manager retains an active dialog or secret")
			}
		})
	}
}

func TestApiKeyManagerRemovedKeyCancelsConfirmation(t *testing.T) {
	var s ApiKeyManagerState
	keys := ui.NewSignalFunc(apiKeys, nil)
	tt := accountTester(t, 700, 600, func() { ApiKeyManager(&s, keys, func(string) {}, func(string) {}) })
	if err := tt.Click("Revoke Deploy bot"); err != nil {
		t.Fatal(err)
	}
	keys.Set(nil)
	tt.Frame()
	if s.revoking.Peek() != "" || tt.HasText("Apps using this key stop working at once.") {
		t.Fatal("removed key keeps confirmation open")
	}
}

func TestApiKeyManagerLargeDataBuildsVisibleRows(t *testing.T) {
	items := make([]APIKey, 100000)
	for i := range items {
		items[i] = APIKey{ID: fmt.Sprint(i), Name: fmt.Sprintf("Key %d", i), Prefix: "public"}
	}
	var s ApiKeyManagerState
	tt := accountTester(t, 600, 500, func() { ApiKeyManager(&s, items, func(string) {}, func(string) {}) })
	if n := len(tt.Texts()); n > 100 {
		t.Fatalf("built %d text elements for a bounded viewport", n)
	}
}

func TestApiKeyManagerFailureSurvivesDisabledRequest(t *testing.T) {
	for _, whileDisabled := range []bool{false, true} {
		t.Run(fmt.Sprint(whileDisabled), func(t *testing.T) {
			var s ApiKeyManagerState
			disabled, requests := ui.NewSignal(false), 0
			tt := accountTester(t, 700, 600, func() {
				ApiKeyManager(&s, []APIKey(nil), func(string) { requests++ }, func(string) {}).Disabled(disabled.Get)
			})
			if err := tt.Click("Create key"); err != nil {
				t.Fatal(err)
			}
			tt.Type("CI")
			tt.Key(0, ui.KeyEnter)
			disabled.Set(true)
			tt.Frame()
			if whileDisabled {
				s.Fail("Create failed")
				tt.Frame()
			}
			disabled.Set(false)
			if !whileDisabled {
				s.Fail("Create failed")
			}
			tt.Frame()
			// The dialog returns a frame after the manager turns on, and takes the focus in that frame.
			tt.Frame()
			if !tt.HasText("Create failed") || s.name.Peek() != "CI" || s.pending.Peek() {
				t.Fatal("disabled request lost its failure or draft")
			}
			tt.Key(0, ui.KeyEnter)
			if requests != 2 || !s.pending.Peek() {
				t.Fatal("failed request cannot be retried")
			}
		})
	}
}
