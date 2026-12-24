package chat

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// MessageEditorOptions configure a MessageEditor.
type MessageEditorOptions struct {
	// Original is the sent text; saving it unchanged is not allowed.
	Original string
	// OnSave runs on a save; the caller makes a new branch from the draft.
	OnSave func()
	// OnCancel runs on Cancel or Escape.
	OnCancel func()
}

// MessageEditor edits a sent message in draft; Cmd+Enter saves, Escape cancels.
func MessageEditor(draft *ui.Signal[string], opts MessageEditorOptions) ui.Element {
	if draft == nil {
		panic("mujica: MessageEditor needs a draft")
	}
	u := core.Density().Unit()
	root := ui.Column().Style(s.Gap(u*2), s.MinWidth(0))
	ok := func() bool { t := draft.Get(); return strings.TrimSpace(t) != "" && t != opts.Original }
	save := func() {
		if !ui.Untrack(ok) {
			return
		}
		slog.Debug("mujica: message_editor save", "chars", len(draft.Peek()))
		if opts.OnSave != nil {
			opts.OnSave()
		}
	}
	cancel := func() {
		slog.Debug("mujica: message_editor cancel")
		if opts.OnCancel != nil {
			opts.OnCancel()
		}
	}
	return root.Children(func() {
		_, in := input.TextArea(draft, input.TextAreaOptions{Label: core.Msg("message_editor.label"), MaxHeight: 240, OnSubmit: save})
		in.OnChange(func() { root.SetChanged() }).OnShortcut(0, ui.KeyEscape, cancel)
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() {
			input.Button(core.Msg("message_editor.cancel"), cancel, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			input.Button(core.Msg("message_editor.save"), save, input.ButtonOptions{}).Disabled(func() bool { return !ok() })
		})
	})
}
