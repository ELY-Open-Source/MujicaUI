package input

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type formProbe struct {
	c               *ui.Context
	st              FormState
	name, email     *ui.Signal[string]
	tags            *ui.Signal[[]string]
	asyncCalls      []uint64
	asyncValues     []string
	submits, resets int
	horizontal      bool
	useAsync        bool
}

func newFormProbe(name, email string, tags ...string) *formProbe {
	return &formProbe{name: ui.NewSignal(name), email: ui.NewSignal(email), tags: tagsOf(tags...)}
}

func (p *formProbe) view() {
	p.c = ui.Current()
	bad := func(name string) InputGroupOptions {
		return InputGroupOptions{Invalid: func() bool { return p.st.Error(name) != "" }}
	}
	Form(&p.st, func() { p.submits++ }, FormOptions{Horizontal: p.horizontal, OnReset: func() { p.resets++ }}, func(f *FormScope) {
		FormItem(f, "name", p.name, FormItemOptions[string]{Label: "Name", Required: true, Initial: "Sakiko"}, groupIn(p.name, bad("name")))
		opts := FormItemOptions[string]{Label: "Email", Validate: func(v string) string {
			if v != "" && !strings.Contains(v, "@") {
				return "Enter an email address."
			}
			return ""
		}}
		if p.useAsync {
			opts.Async = func(v string, version uint64) {
				p.asyncCalls = append(p.asyncCalls, version)
				p.asyncValues = append(p.asyncValues, v)
			}
		}
		FormItem(f, "email", p.email, opts, groupIn(p.email, bad("email")))
		FormItem(f, "tags", p.tags, FormItemOptions[[]string]{Label: "Tags", Required: true, Initial: []string{"rose"}}, tagsIn(p.tags, TagsInputOptions{}))
	})
}

func (p *formProbe) open(t *testing.T) *ui.Tester {
	t.Helper()
	return open(t, 600, 500, p.view)
}

// formAccess is what assistive technology reads of a field.
func formAccess(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("no field %q in %q", name, tt.Texts())
	}
	return info
}

func TestFormBlurValidationAndUntouchedFields(t *testing.T) {
	p := newFormProbe("Sakiko", "", "rose")
	tt := p.open(t)
	must(t, tt.Click("Email"))
	tt.Type("mutsumi")
	if tt.HasText("Enter an email address.") {
		t.Fatal("error before blur")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.HasText("Enter an email address.") || !formAccess(t, tt, "Email").Invalid {
		t.Fatal("no error after blur")
	}
	if tt.HasText("Required") {
		t.Fatal("untouched field shows an error")
	}
	must(t, tt.Click("Email"))
	tt.Type("@court")
	if tt.HasText("Enter an email address.") || p.email.Peek() != "mutsumi@court" {
		t.Fatalf("touched field did not revalidate: %q", p.email.Peek())
	}
}

func TestFormSubmitFailureFocusesFirstErrorAndKeepsValues(t *testing.T) {
	p := newFormProbe("", "bad")
	tt := p.open(t)
	must(t, tt.Click("Submit"))
	if p.submits != 0 || !tt.HasText("Required") || !tt.HasText("Enter an email address.") {
		t.Fatalf("submits %d texts %q", p.submits, tt.Texts())
	}
	if !tt.Focused("Name") || p.email.Peek() != "bad" {
		t.Fatal("first error not focused or value lost")
	}
	// MyGo reads out the errors that appear after it.
	if got := tt.Announcements(); len(got) == 0 || got[0] != "Some fields need attention" || slices.Contains(got[1:], got[0]) {
		t.Fatalf("announcements %q", got)
	}
}

func TestFormSubmitOnceAndEndSubmit(t *testing.T) {
	p := newFormProbe("Uika", "", "x")
	tt := p.open(t)
	must(t, tt.Click("Submit"))
	if p.submits != 1 || !p.st.Submitting() {
		t.Fatalf("submits %d", p.submits)
	}
	must(t, tt.Click("Submit"))
	p.st.Submit()
	tt.Frame()
	if p.submits != 1 {
		t.Fatalf("re-entered: %d", p.submits)
	}
	p.st.EndSubmit("The server is away.")
	tt.Frame()
	if !tt.HasText("The server is away.") || p.name.Peek() != "Uika" || p.submits != 1 {
		t.Fatalf("form error not shown, submits %d", p.submits)
	}
	must(t, tt.Click("Submit"))
	if p.submits != 2 || tt.HasText("The server is away.") {
		t.Fatalf("second submit: %d", p.submits)
	}
}

func TestFormAsyncStaleResultsAndPendingSubmit(t *testing.T) {
	p := newFormProbe("Uika", "", "x")
	p.useAsync = true
	tt := p.open(t)
	must(t, tt.Click("Email"))
	tt.Type("a@b")
	tt.Key(0, ui.KeyTab)
	if len(p.asyncCalls) != 1 || p.asyncValues[0] != "a@b" || !tt.HasText("Checking…") {
		t.Fatalf("async calls %v", p.asyncCalls)
	}
	old := p.asyncCalls[0]
	must(t, tt.Click("Email"))
	tt.Type("c")
	if p.st.Resolve("email", old, "Taken") {
		t.Fatal("stale result accepted")
	}
	tt.Frame()
	if tt.HasText("Taken") {
		t.Fatal("stale result shown")
	}
	must(t, tt.Click("Submit"))
	if len(p.asyncCalls) != 2 || p.asyncValues[1] != "a@bc" || p.submits != 0 {
		t.Fatalf("submit did not wait for the new check: %v %d", p.asyncValues, p.submits)
	}
	if !p.st.Resolve("email", p.st.Version("email"), "") {
		t.Fatal("current result refused")
	}
	tt.Frame()
	if p.submits != 1 {
		t.Fatalf("submit did not finish after the check: %d", p.submits)
	}
}

func TestFormAsyncErrorBlocksSubmit(t *testing.T) {
	p := newFormProbe("Uika", "a@b", "x")
	p.useAsync = true
	tt := p.open(t)
	must(t, tt.Click("Submit"))
	p.st.Resolve("email", p.st.Version("email"), "Already registered")
	tt.Frame()
	if p.submits != 0 || !tt.HasText("Already registered") || !tt.Focused("Email") {
		t.Fatalf("submits %d texts %q", p.submits, tt.Texts())
	}
}

func TestFormResetRestoresInitialValues(t *testing.T) {
	p := newFormProbe("", "bad")
	tt := p.open(t)
	must(t, tt.Click("Submit"))
	must(t, tt.Click("Reset"))
	if p.name.Peek() != "Sakiko" || p.email.Peek() != "" || !slices.Equal(p.tags.Peek(), []string{"rose"}) || p.resets != 1 {
		t.Fatalf("reset values %q %q %q", p.name.Peek(), p.email.Peek(), p.tags.Peek())
	}
	if tt.HasText("Required") || p.st.Error("email") != "" || p.submits != 0 {
		t.Fatal("errors survive reset")
	}
	if got := formAccess(t, tt, "Name").Value; got != "Sakiko" {
		t.Fatalf("the field shows %q", got)
	}
	must(t, tt.Click("Submit"))
	if p.submits != 1 {
		t.Fatalf("submit after a reset: %d", p.submits)
	}
}

func TestFormHorizontalLayout(t *testing.T) {
	p := newFormProbe("", "")
	p.horizontal = true
	tt := p.open(t)
	star, _ := tt.Find("*")
	email, _ := tt.Find("Email")
	input, _ := tt.Find("Name")
	if star.X+star.W != email.X+email.W || input.X >= email.X {
		t.Fatalf("labels not right-aligned: %v %v", star, email)
	}
}

// An edit during a pending check must be checked again before the submit goes out.
func TestFormEditWhilePendingRechecks(t *testing.T) {
	p := newFormProbe("Uika", "a@b", "x")
	p.useAsync = true
	tt := p.open(t)
	must(t, tt.Click("Submit"))
	if len(p.asyncCalls) != 1 {
		t.Fatalf("calls %v", p.asyncCalls)
	}
	must(t, tt.Click("Email"))
	tt.Command("selectAll")
	tt.Type("taken@b")
	if p.submits != 0 || len(p.asyncCalls) != 2 || p.asyncValues[1] != "taken@b" {
		t.Fatalf("submits %d values %q", p.submits, p.asyncValues)
	}
	if p.st.Resolve("email", p.asyncCalls[0], "") {
		t.Fatal("stale result accepted")
	}
	p.st.Resolve("email", p.asyncCalls[1], "Taken")
	tt.Frame()
	if p.submits != 0 || !tt.HasText("Taken") {
		t.Fatalf("submitted unchecked value: %d", p.submits)
	}
}

// Reset also drops drafts and errors kept inside the controls.
func TestFormResetClearsControlState(t *testing.T) {
	var st FormState
	tags, seen := tagsOf(), ""
	tt := open(t, 600, 400, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			FormItem(f, "tags", tags, FormItemOptions[[]string]{Label: "Tags"}, tagsIn(tags, TagsInputOptions{Validate: func(s string) string {
				seen = s
				return "Invalid tag"
			}}))
		})
	})
	must(t, tt.Click("Tags"))
	tt.Type("bad tag")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Invalid tag") {
		t.Fatal("no tag error")
	}
	must(t, tt.Click("Reset"))
	if tt.HasText("Invalid tag") {
		t.Fatal("tag error survived reset")
	}
	seen = ""
	must(t, tt.Click("Tags"))
	tt.Type("x")
	tt.Key(0, ui.KeyEnter)
	if seen != "x" {
		t.Fatalf("draft survived reset: %q", seen)
	}
}

func TestFormSnapshot(t *testing.T) {
	p := newFormProbe("Sakiko Togawa", "oblivionis", "Ave Mujica")
	snapshotAfter(t, "form", 560, 420, func() {
		ui.Column().Style(s.Padding(24)).Children(p.view)
	}, func(tt *ui.Tester) {
		if !p.st.tried {
			p.st.Submit()
			tt.Frame()
		}
	})
}

// An edit made as the check passes gets its own check before submitting.
func TestFormInputAfterAsyncPassIsRechecked(t *testing.T) {
	p := newFormProbe("Uika", "good@x", "x")
	p.useAsync = true
	tt := p.open(t)
	must(t, tt.Click("Email"))
	p.st.Submit()
	tt.Frame()
	if len(p.asyncCalls) != 1 {
		t.Fatalf("calls %v", p.asyncCalls)
	}
	p.c.Post(func() {
		p.st.Resolve("email", p.asyncCalls[0], "")
		p.email.Set("good@xbad")
	})
	tt.Frame()
	if p.submits != 0 || len(p.asyncValues) != 2 || p.asyncValues[1] != "good@xbad" {
		t.Fatalf("submits %d checked %q", p.submits, p.asyncValues)
	}
}

// A cross-field rule sees the other field's latest value when the submit settles.
func TestFormCrossFieldRuleAtSettle(t *testing.T) {
	var st FormState
	user, pw, confirm := ui.NewSignal("uika"), ui.NewSignal("a"), ui.NewSignal("a")
	var version uint64
	submits := 0
	tt := open(t, 600, 500, func() {
		Form(&st, func() { submits++ }, FormOptions{}, func(f *FormScope) {
			FormItem(f, "user", user, FormItemOptions[string]{Label: "User", Async: func(_ string, v uint64) { version = v }}, groupIn(user, InputGroupOptions{}))
			FormItem(f, "pw", pw, FormItemOptions[string]{Label: "Password"}, groupIn(pw, InputGroupOptions{}))
			FormItem(f, "confirm", confirm, FormItemOptions[string]{Label: "Confirm", Validate: func(v string) string {
				if v != pw.Peek() {
					return "Passwords differ."
				}
				return ""
			}}, groupIn(confirm, InputGroupOptions{}))
		})
	})
	must(t, tt.Click("Submit"))
	pw.Set("b")
	tt.Frame()
	st.Resolve("user", version, "")
	tt.Frame()
	if submits != 0 || !tt.HasText("Passwords differ.") {
		t.Fatalf("mismatched pair submitted: %d", submits)
	}
}

// The check of a field left for a button waits for the release, as its line would move the button.
// Choosing in the popup of a control, or leaving the window, does not leave the field.
// The input is left for a button beside it too, but a button never leaves it; the control keeps its own OnFocusLeave.
// As in v0.8.3, a field that turns off under the focus counts as left.
// Reset keeps its focus while a submit runs, looks and reads as disabled, and does nothing.
func TestFormResetWhileSubmitting(t *testing.T) {
	p := newFormProbe("Uika", "", "x")
	tt := p.open(t)
	must(t, tt.Focus("Reset"))
	plain := picture(t, tt)
	p.st.Submit()
	tt.Frame()
	if !access(t, tt, "Reset").Disabled || !tt.Focused("Reset") || bytes.Equal(plain, picture(t, tt)) {
		t.Fatal("Reset looks or reads as it did, or lost the focus")
	}
	must(t, tt.Click("Reset"))
	if p.resets != 0 || p.name.Peek() != "Uika" {
		t.Fatalf("reset %d times while submitting", p.resets)
	}
	p.st.EndSubmit("")
	must(t, tt.Click("Reset"))
	if access(t, tt, "Reset").Disabled || p.resets != 1 || p.name.Peek() != "Sakiko" {
		t.Fatalf("after the submit: %d resets", p.resets)
	}
}

func TestFormLabelsFollow(t *testing.T) {
	var st FormState
	send := ui.NewSignal("Buy")
	tt := open(t, 400, 200, func() {
		Form(&st, func() {}, FormOptions{SubmitLabel: send.Get, ResetLabel: "Clear"}, func(*FormScope) {})
	})
	if !tt.HasExactText("Buy") || !tt.HasExactText("Clear") {
		t.Fatalf("texts %q", tt.Texts())
	}
	send.Set("Sell")
	tt.Frame()
	if !tt.HasExactText("Sell") || tt.HasExactText("Buy") {
		t.Fatalf("after a change %q", tt.Texts())
	}
}

// A field made later counts by where it stands, and one that went counts no more.
func TestFormFieldsComeAndGo(t *testing.T) {
	var st FormState
	first, last, more, submits := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(false), 0
	item := func(f *FormScope, name string, v *ui.Signal[string]) {
		FormItem(f, name, v, FormItemOptions[string]{Label: name, Required: true}, groupIn(v, InputGroupOptions{}))
	}
	tt := open(t, 400, 400, func() {
		Form(&st, func() { submits++ }, FormOptions{}, func(f *FormScope) {
			ui.Show(more, func() { item(f, "First", first) })
			item(f, "Last", last)
		})
	})
	more.Set(true)
	tt.Frame()
	must(t, tt.Click("Submit"))
	if !tt.Focused("First") || submits != 0 {
		t.Fatalf("the first error is not focused, submits %d", submits)
	}
	more.Set(false)
	last.Set("x")
	tt.Frame()
	must(t, tt.Click("Submit"))
	if submits != 1 {
		t.Fatalf("a field that went blocks the submit: %d", submits)
	}
	st.EndSubmit("")
	more.Set(true)
	tt.Frame()
	if !tt.HasText("Required") {
		t.Fatal("a field that came back lost its state")
	}
}

// FormState outlives the view: a form made anew shows the errors and the running submit.
func TestFormMadeAnewKeepsItsState(t *testing.T) {
	p, wide := newFormProbe("", "a@b", "x"), ui.NewSignal(false)
	p.useAsync = true
	tt := open(t, 600, 500, func() {
		ui.DynamicOn(wide.Get, func(on bool) {
			p.horizontal = on
			p.view()
		})
	})
	must(t, tt.Click("Submit"))
	wide.Set(true)
	tt.Frame()
	if !tt.HasText("Required") || p.submits != 0 {
		t.Fatalf("texts %q", tt.Texts())
	}
	p.name.Set("Uika")
	must(t, tt.Click("Submit"))
	wide.Set(false)
	tt.Frame()
	p.st.Resolve("email", p.st.Version("email"), "")
	tt.Frame()
	if p.submits != 1 || len(p.asyncCalls) != 1 {
		t.Fatalf("submits %d, checks %d", p.submits, len(p.asyncCalls))
	}
}

// A view that replaces another may hold the same field; made anew in its place it keeps the focus, which is no blur.
func TestFormFieldMadeAnew(t *testing.T) {
	var st FormState
	v, kind, other := ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(false)
	tt := open(t, 400, 300, func() {
		Form(&st, func() {}, FormOptions{}, func(f *FormScope) {
			item := func() {
				FormItem(f, "name", v, FormItemOptions[string]{Label: "Name", Required: true}, groupIn(v, InputGroupOptions{}))
			}
			ui.DynamicOn(kind.Get, func(int) { ui.Show(other, item, item) })
		})
	})
	must(t, tt.Click("Name"))
	kind.Set(1)
	tt.Frame()
	if len(st.items) != 1 || !tt.Focused("Name") || tt.HasText("Required") {
		t.Fatalf("made anew: %d items, texts %q", len(st.items), tt.Texts())
	}
	other.Set(true)
	tt.Frame()
	if len(st.items) != 1 {
		t.Fatalf("the other branch: %d items", len(st.items))
	}
	must(t, tt.Click("Submit"))
	if !tt.HasText("Required") || !tt.Focused("Name") {
		t.Fatal("the field is not checked")
	}
}

func TestFormPanics(t *testing.T) {
	v, run, none := ui.NewSignal(""), func() {}, func(*FormScope) {}
	in := groupIn(v, InputGroupOptions{})
	form := func(fields func(f *FormScope)) func() {
		return func() { Form(&FormState{}, run, FormOptions{}, fields) }
	}
	panics(t, "mujica: Form requires non-nil state", func() { Form(nil, run, FormOptions{}, none) })
	panics(t, "mujica: Form requires non-nil onSubmit", func() { Form(&FormState{}, nil, FormOptions{}, none) })
	panics(t, "mujica: Form requires non-nil fields", form(nil))
	const unnamed = "mujica: FormItem needs a name and a Label"
	panics(t, unnamed, form(func(f *FormScope) { FormItem(f, "", v, FormItemOptions[string]{Label: "Name"}, in) }))
	panics(t, unnamed, form(func(f *FormScope) { FormItem(f, "name", v, FormItemOptions[string]{}, in) }))
	panics(t, `mujica: FormItem "Name" requires non-nil value signal`, form(func(f *FormScope) {
		FormItem(f, "name", nil, FormItemOptions[string]{Label: "Name"}, in)
	}))
	panics(t, "mujica: FormItem name registered twice", form(func(f *FormScope) {
		FormItem(f, "name", v, FormItemOptions[string]{Label: "Name"}, in)
		FormItem(f, "name", v, FormItemOptions[string]{Label: "Name"}, in)
	}))
	defer func() {
		if got := recover(); got != "mujica: FormState.EndSubmit without a submit in progress" {
			t.Fatalf("panic %v", got)
		}
	}()
	new(FormState).EndSubmit("")
}
