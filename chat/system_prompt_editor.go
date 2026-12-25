package chat

import (
	"fmt"
	"log/slog"
	"runtime"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SystemPromptEditorOptions configure a SystemPromptEditor.
type SystemPromptEditorOptions struct {
	// Default is what Restore default puts back.
	Default string
	// Saved is the text last saved; differences show as unsaved.
	Saved func() string
	// MaxLength limits characters, blocking Save beyond it; zero is none.
	MaxLength int
	// Saving shows the caller's save in progress and blocks editing.
	Saving func() bool
	// OnSave asks to save the value.
	OnSave func()
	// OnRestore runs after the default is put back.
	OnRestore func()
}

// SystemPromptEditor edits a system prompt with count, restore and save.
func SystemPromptEditor(value *ui.Signal[string], opts SystemPromptEditorOptions) ui.Element {
	if value == nil {
		panic("mujica: SystemPromptEditor needs a value")
	}
	if opts.MaxLength < 0 {
		panic("mujica: SystemPromptEditor MaxLength is negative")
	}
	k := core.Tokens()
	d := core.Density()
	saving := func() bool { return opts.Saving != nil && opts.Saving() }
	saved := func() string {
		if opts.Saved == nil {
			return ""
		}
		return opts.Saved()
	}
	length := func() int { return utf8.RuneCountInString(value.Get()) }
	dirty := func() bool { return value.Get() != saved() }
	over := func() bool { return opts.MaxLength > 0 && length() > opts.MaxLength }
	col := ui.Column().Style(s.Gap(d.Unit() * 2))
	save := func() {
		if ui.Untrack(saving) || !ui.Untrack(dirty) || ui.Untrack(over) {
			return
		}
		slog.Debug("mujica: system_prompt_editor save", "len", len(value.Peek()))
		if opts.OnSave != nil {
			opts.OnSave()
		}
	}
	mods := ui.Ctrl
	if runtime.GOOS == "darwin" {
		mods = ui.Cmd
	}
	off := core.Disabled(col)
	col.OnShortcut(mods, ui.KeyS, func() {
		if !off() {
			save()
		}
	})
	// A focused button only looks off: Disabled drops focus.
	stay := func(b ui.Element, off func() bool, rest s.Color) {
		held := func() bool { return off() && b.Focused() }
		b.Disabled(func() bool { return off() && !b.Focused() }).AccessDisabled(off).
			Style(s.When(held, s.Opacity(0.5), s.Hover(s.Background(rest)), s.Pressed(s.Background(rest))))
	}
	body := func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			ui.Text(core.Msg("system_prompt_editor.title")).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text), s.Grow(1))
			ui.Show(dirty, func() {
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center)).Role(ui.RoleStatus).Children(func() {
					ui.Box().Style(s.Size(8, 8)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.FillPath(internal.Diamond(r.X+4, r.Y+4, 8), k.Warning)
					})
					ui.Text(core.Msg("system_prompt_editor.unsaved")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Warning))
				})
			})
		})
		area := input.TextAreaOptions{Label: core.Msg("system_prompt_editor.title"), MinHeight: 120, MaxHeight: 320}
		if opts.MaxLength > 0 {
			area.MaxLength = func() int { return opts.MaxLength }
		}
		area.ReadOnly = saving
		_, in := input.TextArea(value, area)
		in.OnChange(func() { col.SetChanged() })
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			// With MaxLength the TextArea shows "n / max" itself.
			ui.Text(func() string {
				if opts.MaxLength != 0 {
					return ""
				}
				return fmt.Sprintf(core.Msg("system_prompt_editor.count"), length())
			}).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.Grow(1))
			restore := input.Button(core.Msg("system_prompt_editor.restore"), func() {
				if saving() || value.Peek() == opts.Default {
					return
				}
				value.Set(opts.Default)
				col.SetChanged()
				slog.Debug("mujica: system_prompt_editor restore")
				if opts.OnRestore != nil {
					opts.OnRestore()
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Ghost }, Icon: func() *ui.SVG { return icons.Must("refresh-cw") }})
			stay(restore, func() bool { return value.Get() == opts.Default }, s.Transparent)
			submit := input.Button(core.Msg("system_prompt_editor.save"), save, input.ButtonOptions{Loading: saving})
			stay(submit, func() bool { return !dirty() || over() }, k.Accent)
		})
	}
	// Not Disabled while saving: that would drop the focus.
	return col.Busy(saving).Children(func() {
		ui.Column().Style(s.Gap(d.Unit()*2), s.When(saving, s.Opacity(0.5))).Children(body)
	})
}
