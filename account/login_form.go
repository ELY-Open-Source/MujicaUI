package account

import (
	"fmt"
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// LoginFormState holds the form; only onSubmit sees the password.
type LoginFormState struct {
	Account           ui.Signal[string]
	Remember          ui.Signal[bool]
	password, err     ui.Signal[string]
	tried, submitting ui.Signal[bool]
}

// EndSubmit finishes a sign-in, shows err and wipes the password.
func (st *LoginFormState) EndSubmit(err string) {
	if !st.submitting.Peek() {
		panic("mujica: LoginFormState.EndSubmit without a submit in progress")
	}
	st.submitting.Set(false)
	st.err.Set(err)
	st.password.Set("")
	slog.Debug("mujica: login_form submit ended", "failed", err != "")
}

// LoginFormOptions configure a LoginForm.
type LoginFormOptions struct {
	// AccountLabel replaces the built-in "Email or username".
	AccountLabel string
}

// LoginForm collects credentials for onSubmit, then call EndSubmit; it never checks or stores them.
func LoginForm(st *LoginFormState, onSubmit func(account, password string, remember bool), opts LoginFormOptions) ui.Element {
	if st == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "LoginForm", "state"))
	}
	if onSubmit == nil {
		panic("mujica: LoginForm needs OnSubmit")
	}
	k, d := core.Tokens(), core.Density()
	accountLabel := opts.AccountLabel
	if accountLabel == "" {
		accountLabel = core.Msg("login_form.account")
	}
	required := core.Msg("form.required")
	missing := func(v *ui.Signal[string]) func() string {
		return func() string {
			if st.tried.Get() && strings.TrimSpace(v.Get()) == "" {
				return required
			}
			return ""
		}
	}
	root := ui.Column().Style(s.Gap(d.Unit()*4), s.Width(340), s.Align(s.Stretch))
	var acc, pw ui.Element
	submit := func() {
		if st.submitting.Peek() {
			return
		}
		st.tried.Set(true)
		switch {
		case strings.TrimSpace(st.Account.Peek()) == "":
			acc.Focus()
		case st.password.Peek() == "":
			pw.Focus()
		default:
			st.submitting.Set(true)
			st.err.Set("")
			slog.Debug("mujica: login_form submitted")
			onSubmit(strings.TrimSpace(st.Account.Peek()), st.password.Peek(), st.Remember.Peek())
		}
	}
	edited := func() {
		st.err.Set("")
		root.SetChanged()
	}
	return root.Children(func() {
		input.FormField(accountLabel, input.FormFieldOptions{Required: true}, func() ui.Element {
			_, acc = input.TextInput(&st.Account, input.TextInputOptions{ReadOnly: st.submitting.Get, Error: missing(&st.Account), OnSubmit: submit})
			acc.OnChange(edited)
			return acc
		})
		input.FormField(core.Msg("login_form.password"), input.FormFieldOptions{Required: true}, func() ui.Element {
			_, pw = input.PasswordInput(&st.password, input.PasswordInputOptions{Error: missing(&st.password), OnSubmit: submit})
			sent := ""
			ui.Watch(st.submitting.Get, func(on, _ bool) {
				sent = ""
				if on {
					sent = st.password.Peek()
				}
			})
			pw.OnChange(func() {
				// The password field has no read-only form: undo edits during a submit.
				if st.submitting.Peek() {
					st.password.Set(sent)
					return
				}
				edited()
			})
			return pw
		})
		remember := input.Checkbox(&st.Remember, core.Msg("login_form.remember"), input.CheckboxOptions{})
		remember.OnChange(func() {
			if st.submitting.Peek() {
				st.Remember.Set(!st.Remember.Peek())
				return
			}
			root.SetChanged()
		})
		ui.Show(func() bool { return st.err.Get() != "" }, func() {
			ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Start), s.TextColor(k.Danger)).Role(ui.RoleStatus).Children(func() {
				ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16), s.NoShrink(true), s.AlignSelf(s.Start))
				ui.Text(st.err.Get).Style(s.Grow(1), s.Shrink(1))
			})
		})
		input.Button(core.Msg("login_form.submit"), submit, input.ButtonOptions{Loading: st.submitting.Get})
	})
}
