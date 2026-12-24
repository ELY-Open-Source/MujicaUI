package chat

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// PromptComposerOptions configure a PromptComposer.
type PromptComposerOptions struct {
	Placeholder string
	// Label names the field; empty uses the built-in "Message".
	Label string
	// CmdEnterSends sends with Cmd+Enter (Ctrl+Enter) and makes Enter a newline.
	CmdEnterSends bool
	// Composing follows and blocks submission while the caller's input method composes.
	Composing func() bool
	// MaxHeight caps input height; zero means 200 DIPs.
	MaxHeight float32
	// Attachments builds the row above the field, as AttachmentChips.
	Attachments func()
	// Tools and Actions build opposite ends of the toolbar.
	Tools, Actions func()
}

// chatName is a panic's component name with the caller's label, if any.
func chatName(component, label string) string {
	if label == "" {
		return "mujica: " + component
	}
	return fmt.Sprintf("mujica: %s %q", component, label)
}

// promptHooks holds the menu handlers of each built composer, by its root.
var promptHooks = map[ui.Element]*promptHookList{}

type promptHookList struct{ list []*func(ui.TextKey) bool }

// PromptComposer edits prompts with configurable send shortcuts; onSubmit never runs for blank text. in is the field inside root.
func PromptComposer(value *ui.Signal[string], onSubmit func(), opts PromptComposerOptions) (root, in ui.Element) {
	if value == nil {
		panic("mujica: PromptComposer needs a value")
	}
	if onSubmit == nil {
		panic(chatName("PromptComposer", opts.Label) + " requires non-nil onSubmit")
	}
	if opts.MaxHeight < 0 {
		panic("mujica: PromptComposer MaxHeight must not be negative")
	}
	u := core.Density().Unit()
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 200
	}
	label := opts.Label
	if label == "" {
		label = core.Msg("prompt_composer.label")
	}
	composing := func() bool { return opts.Composing != nil && opts.Composing() }
	root = ui.Column().Style(s.Gap(u*2), s.MinWidth(0))
	hooks := &promptHookList{}
	promptHooks[root] = hooks
	ui.OnCleanup(func() { delete(promptHooks, root) })
	root.Children(func() {
		if opts.Attachments != nil {
			ui.Row().Style(s.Gap(u*2), s.Wrap(true)).Children(opts.Attachments)
		}
		ta := input.TextAreaOptions{Label: label, Placeholder: opts.Placeholder, MaxHeight: maxH,
			Keys: func(ev ui.TextKey) bool {
				if ui.Untrack(composing) {
					return ev.Key == ui.KeyEnter
				}
				for _, f := range slices.Clone(hooks.list) {
					if (*f)(ev) {
						return true
					}
				}
				return false
			},
			OnSubmit: func() {
				if ui.Untrack(composing) || strings.TrimSpace(value.Peek()) == "" {
					return
				}
				slog.Debug("mujica: prompt_composer submit", "chars", len(value.Peek()))
				onSubmit()
			}}
		if !opts.CmdEnterSends {
			ta.SubmitKey = ui.KeyEnter
		}
		_, in = input.TextArea(value, ta)
		in.OnChange(func() { root.SetChanged() })
		if opts.Tools != nil || opts.Actions != nil {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(u), s.Align(s.Center), s.Grow(1)).Children(func() {
					if opts.Tools != nil {
						opts.Tools()
					}
				})
				if opts.Actions != nil {
					opts.Actions()
				}
			})
		}
	})
	return root, in
}

// promptComposerHook registers a handler before editor input until the caller's scope ends.
func promptComposerHook(composer ui.Element, f func(ui.TextKey) bool) {
	hooks, ok := promptHooks[composer]
	if !composer.Valid() || !ok {
		panic("mujica: menus need a built PromptComposer")
	}
	p := &f
	hooks.list = append(hooks.list, p)
	ui.OnCleanup(func() {
		hooks.list = slices.DeleteFunc(hooks.list, func(q *func(ui.TextKey) bool) bool { return q == p })
	})
}
