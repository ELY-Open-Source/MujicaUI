package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/account"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

func accountSwitcherDemo(log func(string)) {
	current, disabled := ui.NewSignal("a"), ui.NewSignal(false)
	accounts := ui.NewSignalFunc([]account.Account{
		{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis", Email: "ob@mask"}}, nil)
	accountToggles(log, []string{"Disabled"}, disabled)
	account.AccountSwitcher(current, accounts, account.AccountSwitcherOptions{OnAdd: func() {
		n := len(accounts.Peek()) + 1
		accounts.Set(append(slices.Clone(accounts.Peek()), account.Account{ID: fmt.Sprint(n), Name: fmt.Sprintf("Guest %d", n)}))
		log("add account")
	}}).Disabled(disabled).OnChange(func() { log("switched to " + current.Peek()) })
}

var accountSpaces = []account.Workspace{
	{ID: "ave", Name: "Ave Mujica", Detail: "5 members"}, {ID: "mygo", Name: "MyGO!!!!!", Detail: "5 members"},
	{ID: "crychic", Name: "CRYCHIC", Detail: "Archived"}, {ID: "sumimi", Name: "sumimi", Detail: "2 members"},
}

func accountWorkspaceDemo(log func(string)) {
	space, disabled := ui.NewSignal("ave"), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled"}, disabled)
	account.WorkspaceSwitcher(space, accountSpaces).Disabled(disabled).OnChange(func() { log("workspace " + space.Peek()) })
}

func accountUserMenuDemo(log func(string)) {
	var online account.UserStatus
	status, disabled := ui.NewSignal(online), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled"}, disabled)
	account.UserMenu(status, account.UserMenuOptions{Name: "Sakiko Togawa", Email: "sakiko@court",
		OnSettings: func() { log("open settings") },
		OnSignOut:  func() { log("sign out") },
	}).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("status %d", status.Peek())) })
}

func accountSessionsDemo(log func(string)) {
	now := ui.Current().Now()
	sessions := ui.NewSignalFunc([]account.Session{
		{ID: "s1", Device: "MacBook Pro · Safari", Location: "Tokyo", LastActive: now, Current: true},
		{ID: "s2", Device: "iPhone · App", Location: "Osaka", LastActive: now.Add(-26 * time.Hour)},
		{ID: "s3", Device: "Windows · Edge", Location: "Kyoto"},
	}, nil)
	disabled := ui.NewSignal(false)
	accountToggles(log, []string{"Disabled"}, disabled)
	account.SessionList(sessions, func(id string) {
		sessions.Set(slices.DeleteFunc(slices.Clone(sessions.Peek()), func(v account.Session) bool { return v.ID == id }))
		log("signed out " + id)
	}, func() {
		sessions.Set(slices.Clone(sessions.Peek()[:1]))
		log("signed out every other session")
	}).Disabled(disabled)
}

func accountKeysDemo(log func(string)) {
	c := ui.Current()
	state := new(account.ApiKeyManagerState)
	keys := ui.NewSignalFunc([]account.APIKey{{ID: "k1", Name: "Deploy bot", Prefix: "mk_live_9f2c", Created: c.Now().AddDate(0, -1, 0)}}, nil)
	disabled, reject := ui.NewSignal(false), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled", "Create fails"}, disabled, reject)
	account.ApiKeyManager(state, keys, func(name string) {
		if reject.Peek() {
			state.Fail("Key limit reached.")
			log("create failed")
			return
		}
		// The caller supplies the generated key.
		n := len(keys.Peek()) + 1
		prefix := fmt.Sprintf("mk_live_%04x", n*7919)
		keys.Set(append(slices.Clone(keys.Peek()), account.APIKey{ID: fmt.Sprint("k", n), Name: name, Prefix: prefix, Created: c.Now()}))
		state.Reveal(fmt.Sprintf("%s_%x", prefix, c.Now().UnixNano()))
		log("created key " + name)
	}, func(id string) {
		keys.Set(slices.DeleteFunc(slices.Clone(keys.Peek()), func(k account.APIKey) bool { return k.ID == id }))
		log("revoked " + id)
	}).Disabled(disabled)
}

func accountQuotaDemo(log func(string)) {
	calls := ui.NewSignal(4200.0)
	reset := ui.Current().Now().Add(52 * time.Hour)
	input.Slider(calls, input.SliderOptions{Min: 0, Max: 12000, Step: 100, Label: "API calls used", ShowValue: true}).
		OnChange(func() { log(fmt.Sprintf("calls %.0f", calls.Peek())) })
	ui.Box().Style(s.Width(440)).Children(func() {
		account.UsageQuota(func() []account.QuotaItem {
			return []account.QuotaItem{{ID: "api", Label: "API calls", Used: calls.Get(), Limit: 10000}, {ID: "disk", Label: "Storage", Used: 9, Limit: 10, Unit: "GB"}}
		}, account.UsageQuotaOptions{ResetAt: func() time.Time { return reset }})
	})
}

func accountWizardDemo(log func(string)) {
	step, theme := ui.NewSignal(0), ui.NewSignal(core.System)
	name, noSkip := ui.NewSignal(""), ui.NewSignal(false)
	accountToggles(log, []string{"Hide Skip"}, noSkip)
	steps := []account.WizardStep{
		{ID: "welcome", Title: "Welcome", Description: "Three short steps to set up your court."},
		{ID: "name", Title: "Your name", Ready: func() bool { return name.Get() != "" }, Content: func() {
			field, _ := input.TextInput(name, input.TextInputOptions{Label: "Name", Placeholder: "Name"})
			field.OnChange(func() { log("name changed") })
		}},
		{ID: "theme", Title: "Pick a theme", Content: func() {
			account.ThemeSelector(theme).OnChange(func() { log("theme " + theme.Peek().String()) })
		}},
	}
	end := func(finished bool) {
		log(fmt.Sprintf("finished %v skipped %v", finished, !finished))
		step.Set(0)
	}
	ui.DynamicOn(noSkip.Get, func(hide bool) {
		account.OnboardingWizard(step, steps, account.OnboardingWizardOptions{NoSkip: hide,
			OnFinish: func() { end(true) },
			OnSkip:   func() { end(false) },
		}).OnChange(func() { log(fmt.Sprintf("step %d", step.Peek()+1)) })
	})
}

func accountCoachDemo(log func(string)) {
	open, step, disabled := ui.NewSignal(false), ui.NewSignal(0), ui.NewSignal(false)
	accountToggles(log, []string{"Disabled anchor"}, disabled)
	last := 0
	accountAction("Start tour", func() {
		last = 0
		step.Set(0)
		open.Set(true)
		log("tour started")
	})
	var compose, archive ui.Element
	ui.Row().Style(s.Gap(48), s.Padding(8)).Children(func() {
		compose = input.Button("Compose", func() { log("compose") }, input.ButtonOptions{}).Disabled(disabled)
		archive = input.Button("Archive", func() { log("archive") },
			input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	})
	ui.Watch(step.Get, func(v, _ int) {
		if v != last {
			last = v
			log(fmt.Sprintf("tip %d", v+1))
		}
	})
	account.Coachmark(open, step, []account.CoachmarkStep{
		{Anchor: compose, Title: "Write here", Body: "Start a new letter."},
		{Anchor: archive, Title: "Keep it tidy", Body: "Archive threads you have finished."},
	}, account.CoachmarkOptions{
		OnAction: func(string) { log("tour finished") },
		OnClose:  func() { log("tour dismissed") },
	})
}

func accountWhatsNewDemo(log func(string)) {
	open, hide := ui.NewSignal(false), ui.NewSignal(false)
	accountAction("Show what's new", func() {
		open.Set(true)
		log("open")
	})
	releases := []account.Release{
		{ID: "1.1", Version: "1.1", Date: "2026-10-05", Changes: []account.ReleaseChange{{ID: "components", Kind: account.ChangeNew, Text: "400 new components."}, {ID: "drift", Kind: account.ChangeFixed, Text: "Snapshots no longer drift."}}},
		{ID: "1.0", Version: "1.0", Date: "2026-09-01", Changes: []account.ReleaseChange{{ID: "theme", Kind: account.ChangeImproved, Text: "Court-gothic theme."}}},
	}
	account.WhatsNewDialog(open, hide, releases, account.WhatsNewDialogOptions{
		OnAction: func(string) { log(fmt.Sprintf("don't show again %v", hide.Peek())) },
		OnClose:  func() { log("closed") },
	})
}

func accountFeedbackDemo(log func(string)) {
	state := new(account.FeedbackWidgetState)
	disabled := ui.NewSignal(false)
	later := accountLater()
	accountToggles(log, []string{"Disabled"}, disabled)
	kind, text := state.Draft.Kind.Peek(), state.Draft.Text.Peek()
	account.FeedbackWidget(state, func(f account.Feedback) {
		log(fmt.Sprintf("send kind %d, %d characters", f.Kind, len([]rune(f.Text))))
		later(600*time.Millisecond, func() {
			state.EndSubmit("")
			kind, text = state.Draft.Kind.Peek(), state.Draft.Text.Peek()
			log("feedback sent")
		})
	}, account.FeedbackWidgetOptions{Attachments: func() {
		accountAction("Attach screenshot", func() { log("attach screenshot") })
	}}).Disabled(disabled).OnChange(func() {
		if k := state.Draft.Kind.Peek(); k != kind {
			kind = k
			log("type changed")
		}
		if t := state.Draft.Text.Peek(); t != text {
			text = t
			log("message changed")
		}
	})
}
