package account

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var switcherAccounts = []Account{{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis", Email: "ob@mask"}}

func TestAccountSwitcherSwitchesAndAdds(t *testing.T) {
	cur, n, adds := ui.NewSignal("a"), 0, 0
	disabled := ui.NewSignal(false)
	tt := accountTester(t, 500, 400, func() {
		AccountSwitcher(cur, switcherAccounts, AccountSwitcherOptions{OnAdd: func() { adds++ }}).
			Disabled(disabled.Get).OnChange(func() { n++ })
	})
	if err := tt.Click("Sakiko Togawa"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Oblivionis · ob@mask"); err != nil {
		t.Fatal(err)
	}
	if cur.Peek() != "b" || n != 1 {
		t.Fatalf("switch: %q %d", cur.Peek(), n)
	}
	tt.Key(0, ui.KeyDown)
	if err := tt.Click("Add account…"); err != nil {
		t.Fatal(err)
	}
	if adds != 1 || cur.Peek() != "b" {
		t.Fatal("add not reported")
	}
	cur.Set("a")
	tt.Frame()
	if _, ok := tt.Find("Sakiko Togawa"); !ok || n != 1 {
		t.Fatalf("outside set: %d %q", n, tt.Texts())
	}
	cur.Set("b")
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Oblivionis")
	if tt.HasText("Add account…") {
		t.Fatal("disabled switcher opened")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unknown current accepted")
		}
	}()
	bad := ui.NewSignal("z")
	accountTester(t, 100, 100, func() { AccountSwitcher(bad, switcherAccounts, AccountSwitcherOptions{}) })
}

func TestAccountSwitcherSnapshot(t *testing.T) {
	snapshot(t, "account_switcher", 300, 90, func() {
		cur := ui.NewSignal("a")
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() { AccountSwitcher(cur, switcherAccounts, AccountSwitcherOptions{}) })
	})
}

func TestAccountSwitcherLargeDataBuildsVisibleRows(t *testing.T) {
	items := make([]Account, 100000)
	for i := range items {
		items[i] = Account{ID: fmt.Sprint(i), Name: fmt.Sprintf("Account %d", i)}
	}
	cur := ui.NewSignal("0")
	tt := accountTester(t, 500, 500, func() { AccountSwitcher(cur, items, AccountSwitcherOptions{}) })
	if err := tt.Click("Account 0"); err != nil {
		t.Fatal(err)
	}
	if n := len(tt.Texts()); n > 100 {
		t.Fatalf("built %d text elements for a bounded viewport", n)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "99999" {
		t.Fatalf("large-list keyboard choice %q", cur.Peek())
	}
}

func TestAccountSwitcherTabChoosesFocusedLargeRow(t *testing.T) {
	items := make([]Account, 9)
	for i := range items {
		items[i] = Account{ID: fmt.Sprint(i), Name: fmt.Sprintf("Account %d", i)}
	}
	cur := ui.NewSignal("0")
	tt := accountTester(t, 500, 500, func() { AccountSwitcher(cur, items, AccountSwitcherOptions{}) })
	if err := tt.Click("Account 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Account 1") {
		t.Fatal("Tab did not reach the second account")
	}
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "1" {
		t.Fatal("Enter did not choose the focused account")
	}
}

func TestAccountSwitcherFocusFollowsReorderedID(t *testing.T) {
	items := ui.NewSignalFunc([]Account{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}}, nil)
	cur := ui.NewSignal("a")
	tt := accountTester(t, 500, 500, func() { AccountSwitcher(cur, items, AccountSwitcherOptions{}) })
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("B") {
		t.Fatal("Down did not reach B")
	}
	items.Set([]Account{{ID: "a", Name: "A"}, {ID: "c", Name: "C"}, {ID: "b", Name: "B"}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "b" {
		t.Fatalf("reordered focus chose %q", cur.Peek())
	}
}

func TestAccountSwitcherArrowsContinueFromTabFocus(t *testing.T) {
	items := make([]Account, 9)
	for i := range items {
		items[i] = Account{ID: fmt.Sprint(i), Name: fmt.Sprintf("Account %d", i)}
	}
	cur := ui.NewSignal("0")
	tt := accountTester(t, 500, 500, func() { AccountSwitcher(cur, items, AccountSwitcherOptions{}) })
	if err := tt.Click("Account 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "2" {
		t.Fatalf("arrow choice after Tab: %q", cur.Peek())
	}
}

func TestAccountSwitcherOpenMenuFollowsCurrent(t *testing.T) {
	cur, n := ui.NewSignal("a"), 0
	tt := accountTester(t, 500, 400, func() {
		AccountSwitcher(cur, switcherAccounts, AccountSwitcherOptions{}).OnChange(func() { n++ })
	})
	if err := tt.Click("Sakiko Togawa"); err != nil {
		t.Fatal(err)
	}
	const first, second = "Sakiko Togawa · sakiko@court", "Oblivionis · ob@mask"
	if !tt.Checked(first) || tt.Checked(second) {
		t.Fatal("current account is not the checked one")
	}
	cur.Set("b")
	tt.Frame()
	if tt.Checked(first) || !tt.Checked(second) || n != 0 {
		t.Fatalf("open menu did not follow: %v %v changes %d", tt.Checked(first), tt.Checked(second), n)
	}
}
