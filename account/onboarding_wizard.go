package account

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// WizardStep is one page of an OnboardingWizard.
type WizardStep struct {
	ID                 string
	Title, Description string
	Content            func()
	// Ready, when set, follows and must be true before Next is allowed.
	Ready func() bool
}

// OnboardingWizardOptions configure an OnboardingWizard.
type OnboardingWizardOptions struct {
	// NoSkip hides the Skip action.
	NoSkip bool
	// OnFinish runs on Finish at the last step.
	OnFinish func()
	// OnSkip runs as the user skips the rest.
	OnSkip func()
}

// OnboardingWizard provides progress and step navigation.
func OnboardingWizard(step *ui.Signal[int], steps []WizardStep, opts OnboardingWizardOptions) ui.Element {
	if step == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "OnboardingWizard", "step signal"))
	}
	check := func(i int) int {
		if i < 0 || i >= len(steps) {
			panic(fmt.Sprintf("mujica: OnboardingWizard step %d outside %d steps", i, len(steps)))
		}
		return i
	}
	check(step.Peek())
	head := make([]navigation.Step, len(steps))
	for i, st := range steps {
		if st.Title == "" {
			panic("mujica: WizardStep needs a Title")
		}
		head[i] = navigation.Step{ID: st.ID, Title: st.Title}
	}
	core.Unique(steps, func(st WizardStep) string { return st.ID }, "mujica: OnboardingWizard")
	at := ui.NewMemo(func() int { return check(step.Get()) })
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*5), s.Width(520), s.Padding(d.Unit()*6), s.Radius(theme.CardRadius), s.Align(s.Stretch),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	turn := func(to int) {
		step.Set(to)
		root.SetChanged()
		slog.Debug("mujica: onboarding_wizard step", "step", to)
	}
	last := func() bool { return at.Get() == len(steps)-1 }
	ready := func() bool {
		r := steps[at.Get()].Ready
		return r == nil || r()
	}
	count, next, finish := core.Msg("onboarding_wizard.count"), core.Msg("onboarding_wizard.next"), core.Msg("onboarding_wizard.finish")
	return root.Children(func() {
		shown := ui.NewSignal(ui.Untrack(at.Get))
		ui.Watch(at.Get, func(i, _ int) { shown.Set(i) })
		navigation.Steps(shown, head, navigation.StepsOptions{Label: core.Msg("onboarding_wizard.progress")})
		ui.DynamicOn(at.Get, func(i int) {
			cur := steps[i]
			ui.Column().Style(s.Gap(d.Unit()*3), s.Align(s.Stretch)).Children(func() {
				ui.Text(fmt.Sprintf(count, i+1, len(steps))).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
				ui.Text(cur.Title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.FontWeight(600))
				if cur.Description != "" {
					ui.Text(cur.Description).Style(s.TextColor(k.TextMuted))
				}
				if cur.Content != nil {
					cur.Content()
				}
			})
		})
		ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return !opts.NoSkip && !last() }, func() {
				input.Button(core.Msg("onboarding_wizard.skip"), func() {
					slog.Debug("mujica: onboarding_wizard step", "step", step.Peek(), "skipped", true)
					if opts.OnSkip != nil {
						opts.OnSkip()
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }})
			})
			ui.Box().Style(s.Grow(1))
			ui.Show(func() bool { return at.Get() > 0 }, func() {
				input.Button(core.Msg("onboarding_wizard.back"), func() { turn(step.Peek() - 1) },
					input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			})
			input.Button(func() string {
				if last() {
					return finish
				}
				return next
			}, func() {
				if !ready() {
					return
				}
				if !last() {
					turn(step.Peek() + 1)
					return
				}
				slog.Debug("mujica: onboarding_wizard step", "step", step.Peek(), "finished", true)
				if opts.OnFinish != nil {
					opts.OnFinish()
				}
			}, input.ButtonOptions{}).Disabled(func() bool { return !ready() }).AutoFocus()
		})
	})
}
