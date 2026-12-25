package account

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUserMenuStatusSettingsSignOut(t *testing.T) {
	status := ui.NewSignal(UserStatusOnline)
	var changes, settings, leaves int
	tt := accountTester(t, 500, 400, func() {
		UserMenu(status, UserMenuOptions{Name: "Sakiko Togawa", Email: "sakiko@court",
			OnSettings: func() { settings++ }, OnSignOut: func() { leaves++ }}).OnChange(func() { changes++ })
	})
	if err := tt.Click("Sakiko Togawa, Online"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Sakiko Togawa · sakiko@court") {
		t.Fatalf("header: %q", tt.Texts())
	}
	_ = tt.Click("Do not disturb")
	if status.Peek() != UserStatusBusy || changes != 1 {
		t.Fatalf("status %v", status.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	_ = tt.Click("Settings")
	_ = tt.Click("Sakiko Togawa, Do not disturb")
	_ = tt.Click("Sign out")
	if settings != 1 || leaves != 1 {
		t.Fatalf("settings %d sign out %d", settings, leaves)
	}
	status.Set(UserStatusAway)
	tt.Frame()
	if _, ok := tt.Find("Sakiko Togawa, Away"); !ok || changes != 1 {
		t.Fatalf("outside set: %d %q", changes, tt.Texts())
	}
}

func TestUserMenuSnapshot(t *testing.T) {
	snapshot(t, "user_menu", 220, 90, func() {
		ui.Row().Style(s.Padding(20), s.Gap(16)).Children(func() {
			for v := UserStatusOnline; v <= UserStatusInvisible; v++ {
				UserMenu(ui.NewSignal(v), UserMenuOptions{Name: "Sakiko Togawa"})
			}
		})
	})
}

func TestUserMenuDisabledAndInvalidStatus(t *testing.T) {
	status, disabled, actions := ui.NewSignal(UserStatusOnline), ui.NewSignal(false), 0
	act := func() { actions++ }
	tt := accountTester(t, 600, 500, func() {
		ui.Column().Disabled(disabled.Get).Children(func() {
			UserMenu(status, UserMenuOptions{Name: "User", OnSettings: act, OnSignOut: act}).OnChange(act)
		})
	})
	if err := tt.Click("User, Online"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if status.Peek() != UserStatusOnline || actions != 0 || tt.HasText("Sign out") {
		t.Fatal("disabled user menu acts")
	}
	bad := ui.NewSignal(UserStatus(99))
	accountPanics(t, func() { UserMenu(bad, UserMenuOptions{Name: "User"}) })
}

func TestUserMenuOpenMenuFollowsStatus(t *testing.T) {
	status, n := ui.NewSignal(UserStatusOnline), 0
	tt := accountTester(t, 500, 400, func() {
		UserMenu(status, UserMenuOptions{Name: "Uika"}).OnChange(func() { n++ })
	})
	if err := tt.Click("Uika, Online"); err != nil {
		t.Fatal(err)
	}
	if !tt.Checked("Online") || tt.Checked("Away") {
		t.Fatal("current status is not the checked one")
	}
	status.Set(UserStatusAway)
	tt.Frame()
	if tt.Checked("Online") || !tt.Checked("Away") || n != 0 {
		t.Fatalf("open menu did not follow: %v %v changes %d", tt.Checked("Online"), tt.Checked("Away"), n)
	}
}
