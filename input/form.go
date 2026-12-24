package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"reflect"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// FormState is a form's check and submit state, ready to use at zero; what reads it in a view follows it. Use it on the UI thread only and never copy it.
type FormState struct {
	// tick changes with everything below, which it stands for as a signal.
	tick       ui.Signal[uint64]
	generation ui.Signal[int]
	fields     map[string]*formField
	items      []*formItem
	seq        uint64
	tried      bool
	submitting bool
	awaiting   bool
	requested  bool
	formError  string
}

// formField is what a FormState knows of one field; it outlives the field's view.
type formField struct {
	snapshot string
	version  uint64
	touched  bool
	err      string
	asyncFor uint64
	asyncErr string
	pending  bool
	owed     bool // blurred valid; the check starts once no form button is held
}

// formItem is a field in the view.
type formItem struct {
	*formField
	name       string
	ctrl       ui.Element
	hasAsync   bool
	check      func() string
	refresh    func()
	startAsync func()
	reset      func()
}

func (s *FormState) changed() { s.tick.Set(s.tick.Peek() + 1) }

// Version returns the version of name's value, which changes whenever the value does.
func (s *FormState) Version(name string) uint64 {
	s.tick.Get()
	if f := s.fields[name]; f != nil {
		return f.version
	}
	return 0
}

// Resolve delivers name's async result for version, "" if valid; stale versions return false.
func (s *FormState) Resolve(name string, version uint64, err string) bool {
	f := s.fields[name]
	if f == nil || f.version != version {
		slog.Debug("mujica: form async result dropped", "field", name, "version", version)
		return false
	}
	f.pending, f.asyncFor, f.asyncErr = false, version, err
	slog.Debug("mujica: form async result", "field", name, "valid", err == "")
	s.changed()
	return true
}

// Submit asks the form to submit, as the submit button does.
func (s *FormState) Submit() {
	s.requested = true
	s.changed()
}

// Submitting reports whether a submit is in progress.
func (s *FormState) Submitting() bool {
	s.tick.Get()
	return s.submitting
}

// EndSubmit finishes a submit; formError, if any, shows above the buttons and keeps all values.
func (s *FormState) EndSubmit(formError string) {
	if !s.submitting {
		panic("mujica: FormState.EndSubmit without a submit in progress")
	}
	s.submitting, s.formError = false, formError
	slog.Debug("mujica: form submit ended", "failed", formError != "")
	s.changed()
}

// Error returns the error name shows now, "" when valid, untouched or pending.
func (s *FormState) Error(name string) string {
	s.tick.Get()
	f := s.fields[name]
	if f == nil || !(f.touched || s.tried) {
		return ""
	}
	if f.err != "" {
		return f.err
	}
	if f.asyncFor == f.version {
		return f.asyncErr
	}
	return ""
}

// FormOptions configure a Form.
type FormOptions struct {
	// Horizontal puts labels in a column beside the controls.
	Horizontal bool
	// SubmitLabel follows and replaces the built-in "Submit".
	SubmitLabel func() string
	// ResetLabel replaces the built-in "Reset".
	ResetLabel string
	// OnReset runs after the user restored the initial values.
	OnReset func()
}

// FormScope registers a Form's fields with FormItem.
type FormScope struct {
	st         *FormState
	horizontal bool
	// held is whether the pointer holds one of the form's buttons.
	held bool
}

// FormItemOptions configure one field of a Form.
type FormItemOptions[T any] struct {
	Label    string
	Required bool
	// Description follows.
	Description func() string
	// Initial is the value Reset restores.
	Initial T
	// Validate returns an error message for v, or ""; cross-field rules read other values here.
	Validate func(v T) string
	// Async starts a check of v off the UI thread, finished with FormState.Resolve(name, version, msg).
	Async func(v T, version uint64)
}

// Form lays out and checks its fields and shows submit and reset buttons; onSubmit runs once every check passed, and EndSubmit finishes what it starts.
func Form(st *FormState, onSubmit func(), opts FormOptions, fields func(f *FormScope)) ui.Element {
	if st == nil {
		panic("mujica: Form requires non-nil state")
	}
	if onSubmit == nil {
		panic("mujica: Form requires non-nil onSubmit")
	}
	if fields == nil {
		panic("mujica: Form requires non-nil fields")
	}
	if st.fields == nil {
		st.fields = map[string]*formField{}
	}
	c, k, u := ui.Current(), core.Tokens(), core.Density().Unit()
	submit, reset, failed := core.Msg("form.submit"), core.Msg("form.reset"), core.Msg("form.failed")
	scope := &FormScope{st: st, horizontal: opts.Horizontal}
	// A "Checking…" line would move the buttons under the pointer before the release.
	hold := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			scope.held = true
		case ui.PointerRelease, ui.PointerCancel:
			scope.held = false
			// After the click, which may submit or reset.
			c.Post(st.startOwed)
		}
	}
	return ui.Column().Style(s.Gap(u * 5)).Children(func() {
		// Made anew after Reset, which drops the controls' drafts and errors.
		ui.DynamicOn(st.generation.Get, func(int) {
			if opts.Horizontal {
				formFieldGrid(func() { fields(scope) })
			} else {
				ui.Column().Style(s.Gap(u * 4)).Children(func() { fields(scope) })
			}
		})
		problem := func() string {
			st.tick.Get()
			return st.formError
		}
		ui.Show(func() bool { return problem() != "" }, func() {
			ui.Text(problem).Role(ui.RoleStatus).Style(s.TextColor(k.Danger))
		})
		ui.Row().Style(s.Gap(u * 3)).Children(func() {
			Button(func() string { return cmp.Or(optional(opts.SubmitLabel)(), submit) }, st.Submit, ButtonOptions{Loading: func() bool {
				return st.Submitting() || st.awaiting
			}}).OnPointer(hold)
			Button(cmp.Or(opts.ResetLabel, reset), func() {
				if st.submitting {
					return
				}
				st.reset()
				if opts.OnReset != nil {
					opts.OnReset()
				}
			}, ButtonOptions{Variant: func() ButtonVariant { return Secondary }}).OnPointer(hold).
				// It looks and reads as disabled, which would drop the focus.
				AccessDisabled(st.Submitting).Style(s.When(st.Submitting, s.Of(s.Opacity(0.5), s.Hover(s.Background(k.Surface)), s.Pressed(s.Background(k.Surface)))))
		})
		ui.Watch(st.tick.Get, func(uint64, uint64) {
			if st.requested {
				st.requested = false
				if !st.submitting && !st.awaiting {
					st.startSubmit()
				}
			}
			if st.awaiting && st.settle(func() { c.Announce(failed) }) {
				onSubmit()
			}
		})
	})
}

// startOwed starts the async checks of fields blurred while a form button was held.
func (s *FormState) startOwed() {
	for _, f := range s.items {
		if f.owed {
			f.owed = false
			f.startAsync()
		}
	}
}

// startSubmit validates every field and starts the async checks still owed.
func (s *FormState) startSubmit() {
	s.tried, s.awaiting, s.formError = true, true, ""
	for _, f := range s.items {
		f.err, f.owed = f.check(), false
		if f.err == "" {
			f.startAsync()
		}
	}
	slog.Debug("mujica: form submit requested", "fields", len(s.items))
	s.changed()
}

// settle finishes a waiting submit once no check is pending; it reports success, and calls failed on an error.
func (s *FormState) settle(failed func()) bool {
	// Current values only: later edits and cross-field rules count.
	for _, f := range s.items {
		f.refresh()
		if err := f.check(); err != f.err {
			f.err = err
			s.changed()
		}
	}
	var first *formItem
	pending := false
	for _, f := range s.items {
		if s.Error(f.name) != "" && (first == nil || f.above(first)) {
			first = f
		}
		// A value edited since its check owes a new one.
		if f.hasAsync && f.err == "" && f.asyncFor != f.version {
			f.startAsync()
			pending = true
		}
	}
	switch {
	case first != nil:
		s.awaiting = false
		s.changed()
		failed()
		first.ctrl.Focus()
		first.ctrl.ScrollIntoView(ui.ScrollIntoViewOptions{})
		slog.Debug("mujica: form submit failed", "first", first.name)
	case pending:
	default:
		s.awaiting, s.submitting = false, true
		s.changed()
		slog.Debug("mujica: form submitted")
		return true
	}
	return false
}

// above reports whether f stands above g; a field that a Show or For made late may.
func (f *formItem) above(g *formItem) bool {
	a, b := f.ctrl.LayoutBounds(), g.ctrl.LayoutBounds()
	return a.Y < b.Y && a.Y+a.H <= b.Y
}

// reset restores the initial values and forgets every check.
func (s *FormState) reset() {
	for _, f := range s.items {
		f.reset()
	}
	s.fields = map[string]*formField{}
	s.tried, s.awaiting, s.requested, s.formError = false, false, false, ""
	s.generation.Set(s.generation.Peek() + 1)
	slog.Debug("mujica: form reset")
	s.changed()
}

// FormItem registers field name around the focusable element control returns; OnFocusLeave of the element it returns is taken.
func FormItem[T any](f *FormScope, name string, value *ui.Signal[T], opts FormItemOptions[T], control func() ui.Element) ui.Element {
	c, st := ui.Current(), f.st
	if name == "" || opts.Label == "" {
		panic("mujica: FormItem needs a name and a Label")
	}
	if value == nil {
		panic(titled("FormItem", opts.Label) + " requires non-nil value signal")
	}
	dump := func(v T) string { return fmt.Sprintf("%#v", v) }
	fs := st.fields[name]
	if fs == nil {
		st.seq++
		fs = &formField{snapshot: dump(value.Peek()), version: st.seq}
		st.fields[name] = fs
	}
	it := &formItem{formField: fs, name: name, hasAsync: opts.Async != nil}
	st.items = append(st.items, it)
	ui.OnCleanup(func() { st.items = slices.DeleteFunc(st.items, func(o *formItem) bool { return o == it }) })
	// A view made anew stands beside the one it replaces until then.
	c.Post(func() {
		if slices.ContainsFunc(st.items, func(o *formItem) bool { return o != it && o.name == name }) {
			panic("mujica: FormItem " + name + " registered twice")
		}
	})
	required, checking := core.Msg("form.required"), core.Msg("form.checking")
	it.check = func() string {
		if opts.Required && formEmpty(value.Peek()) {
			return required
		}
		if opts.Validate != nil {
			return opts.Validate(value.Peek())
		}
		return ""
	}
	it.startAsync = func() {
		if opts.Async != nil && fs.asyncFor != fs.version && !fs.pending {
			fs.pending = true
			slog.Debug("mujica: form async check started", "field", name, "version", fs.version)
			st.changed()
			opts.Async(value.Peek(), fs.version)
		}
	}
	// refresh gives an edited value a new version.
	it.refresh = func() {
		snap := dump(value.Peek())
		if snap == fs.snapshot {
			return
		}
		st.seq++
		fs.snapshot, fs.version, fs.pending, fs.asyncErr = snap, st.seq, false, ""
		if fs.touched || st.tried {
			fs.err = it.check()
		}
		st.changed()
	}
	it.reset = func() { value.Set(opts.Initial) }
	help := optional(opts.Description)
	field, ctrl := formFieldBuild(opts.Label, FormFieldOptions{Required: opts.Required, Error: func() string { return st.Error(name) }, Description: func() string {
		st.tick.Get()
		if fs.pending {
			return checking
		}
		return help()
	}}, f.horizontal, control)
	it.ctrl = ctrl
	ui.Watch(func() string { return dump(value.Get()) }, func(string, string) { it.refresh() })
	focused := false
	left := func() {
		if !focused {
			return
		}
		focused = false
		fs.touched = true
		fs.err = it.check()
		fs.owed = fs.err == ""
		slog.Debug("mujica: form field blurred", "field", name, "valid", fs.err == "")
		st.changed()
		// The focus moves before a button hears the press that takes it.
		c.Post(func() {
			if !f.held {
				st.startOwed()
			}
		})
	}
	ui.Watch(ctrl.FocusWithin, func(now, _ bool) {
		if now {
			focused = true
		} else if field.FocusWithin() {
			left() // for a button beside the control
		}
	})
	// A popup of the control, as the list of a Select, counts as inside it.
	field.OnFocusLeave(func() {
		if !ctrl.FocusWithin() { // else the window lost the keyboard, not the field
			left()
		}
	})
	return field
}

// formEmpty reports whether a required value is missing: zero, or an empty string, slice or map.
func formEmpty(v any) bool {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Invalid:
		return true
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return r.Len() == 0
	}
	return r.IsZero()
}
